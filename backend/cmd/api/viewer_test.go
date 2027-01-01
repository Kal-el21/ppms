package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

// viewerDiProject membuat akun VIEWER yang tercatat dengan role tertentu di project A,
// seperti akun yang perannya diturunkan setelah menjadi anggota.
func viewerDiProject(t *testing.T, role string) userUji {
	t.Helper()
	_, v := userBaru(t, strings.ToLower(t.Name()+"-"+role), userentity.RoleViewer)
	if err := dbTes.Exec(`INSERT INTO project_members (project_id, user_id, project_role, status) VALUES (?, ?, ?, 'ACTIVE')`,
		uji.A.ID, v.ID, role).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("DELETE FROM project_members WHERE user_id = ?", v.ID) })
	return v
}

// VIEWER hanya membaca, apa pun role-nya di project. Semua route ubah diperiksa,
// jadi route baru ikut terjaga.
func TestViewerHanyaMembacaProject(t *testing.T) {
	var namaA, namaB string
	dbTes.Raw("SELECT name FROM projects WHERE id = ?", uji.A.ID).Scan(&namaA)
	dbTes.Raw("SELECT name FROM projects WHERE id = ?", uji.B.ID).Scan(&namaB)
	if namaA == "" || namaB == "" || namaA == namaB {
		t.Fatalf("nama project uji tidak bisa dibedakan: %q, %q", namaA, namaB)
	}
	for _, role := range []string{"PROJECT_MANAGER", "MEMBER", "OBSERVER"} {
		v := viewerDiProject(t, role)
		token := tokenUntuk(t, v)

		for _, path := range []string{"/api/v1/projects", "/api/v1/projects/deadline", fmt.Sprintf("/api/v1/projects/%d", uji.A.ID)} {
			harapKode(t, panggil(t, token, http.MethodGet, path, nil), http.StatusOK, role+" membuka "+path)
		}
		daftar := panggil(t, token, http.MethodGet, "/api/v1/projects?limit=100", nil).Body.String()
		if !strings.Contains(daftar, namaA) || strings.Contains(daftar, namaB) {
			t.Errorf("%s: daftar harus berisi project A saja: %s", role, daftar)
		}

		for _, r := range routeBerpengaman() {
			// Konfirmasi serah terima diuji terpisah di bawah.
			if r.Method == http.MethodGet || !strings.HasPrefix(r.Path, "/api/v1/projects/:id") || strings.HasSuffix(r.Path, "/received") {
				continue
			}
			harapKode(t, panggil(t, token, r.Method, isiPath(r.Path), nil), http.StatusForbidden, role+" "+r.String())
		}

		harapKode(t, unggah(t, v, "PROJECT", uji.A.ID), http.StatusForbidden, role+" mengunggah lampiran")
		milik := lampiranUji(t, "PROJECT", uji.A.ID, v.ID)
		harapKode(t, hapusLampiran(t, v, milik), http.StatusForbidden, role+" menghapus lampirannya")
		harapKode(t, panggil(t, token, http.MethodGet, milik+"/versions", nil), http.StatusOK, role+" melihat lampiran")
	}
}

// Sama seperti OBSERVER: VIEWER hanya bisa mengonfirmasi serah terima yang ditujukan kepadanya.
func TestViewerMengonfirmasiSerahTerima(t *testing.T) {
	v := viewerDiProject(t, "MEMBER")
	konfirmasi := func(id uint64) string {
		return fmt.Sprintf("/api/v1/projects/%d/handovers/%d/received", uji.A.ID, id)
	}
	isi := map[string]any{"version": 1}
	harapKode(t, panggil(t, tokenUntuk(t, v), http.MethodPatch, konfirmasi(handoverBaru(t, nil)), isi), http.StatusForbidden, "tanpa penerima")
	harapKode(t, panggil(t, tokenUntuk(t, v), http.MethodPatch, konfirmasi(handoverBaru(t, &v.ID)), isi), http.StatusOK, "ditujukan kepadanya")
}

func TestViewerTidakMengubahLampiranRequest(t *testing.T) {
	_, v := userBaru(t, "viewer-pemilik-request", userentity.RoleViewer)
	id := requestUji(t, requestentity.StatusUnderReview)
	if err := dbTes.Exec("UPDATE project_requests SET requester_id = ? WHERE id = ?", v.ID, id).Error; err != nil {
		t.Fatal(err)
	}
	harapKode(t, unggah(t, v, "PROJECT_REQUEST", id), http.StatusForbidden, "mengunggah")
	harapKode(t, hapusLampiran(t, v, lampiranUji(t, "PROJECT_REQUEST", id, v.ID)), http.StatusForbidden, "menghapus")
}

// VIEWER hanya bisa dijadikan OBSERVER, baik saat ditambahkan maupun saat role-nya diubah.
func TestViewerHanyaBisaMenjadiObserver(t *testing.T) {
	_, v := userBaru(t, "viewer-calon-anggota", userentity.RoleViewer)
	t.Cleanup(func() { dbTes.Exec("DELETE FROM project_members WHERE user_id = ?", v.ID) })
	for _, role := range []string{"PROJECT_MANAGER", "MEMBER"} {
		if kode, isi := tambahAnggota(t, uji.Admin, uji.A.ID, v.ID, role); kode != http.StatusBadRequest || !strings.Contains(isi, "viewer_role") {
			t.Errorf("tambah VIEWER sebagai %s = %d, harap 400 viewer_role; body: %s", role, kode, isi)
		}
	}
	if kode, isi := tambahAnggota(t, uji.A.PM, uji.A.ID, v.ID, "OBSERVER"); kode != http.StatusCreated {
		t.Fatalf("tambah VIEWER sebagai OBSERVER = %d; body: %s", kode, isi)
	}
	for _, role := range []string{"PROJECT_MANAGER", "MEMBER"} {
		harapIsi(t, ubahRole(t, uji.Admin, uji.A.ID, v.ID, role), http.StatusBadRequest, "viewer_role", "ubah VIEWER menjadi "+role)
	}
}

func ubahRole(t *testing.T, aktor userUji, projectID, userID uint64, role string) *httptest.ResponseRecorder {
	t.Helper()
	var id uint64
	dbTes.Raw("SELECT id FROM project_members WHERE project_id = ? AND user_id = ?", projectID, userID).Scan(&id)
	return panggil(t, tokenUntuk(t, aktor), http.MethodPatch, fmt.Sprintf("/api/v1/projects/%d/members/%d/role", projectID, id),
		map[string]string{"project_role": role})
}

// PM yang akunnya menjadi VIEWER tidak lagi bisa mengelola project, jadi tidak
// dihitung sebagai PM dan tampil sebagai OBSERVER.
func TestPMYangMenjadiViewerTidakDihitung(t *testing.T) {
	v := viewerDiProject(t, "PROJECT_MANAGER")

	harapIsi(t, ubahRole(t, uji.Admin, uji.A.ID, uji.A.PM.ID, "MEMBER"), http.StatusConflict, "LAST_PM_PROTECTION", "menurunkan satu-satunya PM yang efektif")

	daftar := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/members", uji.A.ID), nil)
	var isi struct {
		Data []struct {
			UserID      uint64 `json:"user_id"`
			ProjectRole string `json:"project_role"`
		} `json:"data"`
	}
	if err := json.Unmarshal(daftar.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	ada := false
	for _, m := range isi.Data {
		if m.UserID == v.ID {
			ada = true
			if m.ProjectRole != "OBSERVER" {
				t.Errorf("VIEWER tampil sebagai %s, harap OBSERVER", m.ProjectRole)
			}
		}
	}
	if !ada {
		t.Errorf("VIEWER tidak ada di daftar anggota: %s", daftar.Body.String())
	}

	// PM efektif masih ada, jadi PM yang sudah VIEWER boleh diturunkan.
	harapKode(t, ubahRole(t, uji.Admin, uji.A.ID, v.ID, "OBSERVER"), http.StatusOK, "menurunkan PM yang sudah VIEWER")
}

func TestViewerTidakBisaDitugaskan(t *testing.T) {
	v := viewerDiProject(t, "MEMBER")
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/tasks/%d/assignees", uji.A.ID, uji.A.TaskID),
		map[string]any{"user_ids": []uint64{v.ID}}), http.StatusBadRequest, "menugaskan VIEWER")
}

func TestImportViewerMenjadiObserver(t *testing.T) {
	_, v := userBaru(t, "viewer-impor", userentity.RoleViewer)
	// Pengimpor sudah ada di berkas sebagai MEMBER, lalu menjadi PM karena tidak ada PM lain.
	berkas := fmt.Sprintf(`{"projects":[{"name":"Impor viewer","members":[{"user_id":%d,"project_role":"PROJECT_MANAGER","status":"ACTIVE"},
		{"user_id":%d,"project_role":"MEMBER","status":"REMOVED"}]}]}`, v.ID, uji.Admin.ID)
	harapKode(t, kirimBerkas(t, uji.Admin, "/api/v1/admin/import", nil, "data.json", berkas), http.StatusOK, "import")

	var roles []string
	dbTes.Raw(`SELECT m.user_id || ' ' || m.project_role FROM project_members m JOIN projects p ON p.id = m.project_id
		WHERE p.name = 'Impor viewer' AND m.status = 'ACTIVE' ORDER BY 1`).Scan(&roles)
	harap := []string{fmt.Sprintf("%d OBSERVER", v.ID), fmt.Sprintf("%d PROJECT_MANAGER", uji.Admin.ID)}
	slices.Sort(harap)
	if !slices.Equal(roles, harap) {
		t.Errorf("anggota hasil import = %v, harap %v", roles, harap)
	}
}

// PM yang sudah VIEWER tampil sebagai OBSERVER, jadi bisa dikeluarkan seperti
// OBSERVER lain: oleh PM, dan walaupun project sudah tidak punya PM.
func TestPMYangMenjadiViewerBisaDikeluarkan(t *testing.T) {
	keluarkan := func(aktor userUji, projectID, userID uint64) *httptest.ResponseRecorder {
		var id uint64
		dbTes.Raw("SELECT id FROM project_members WHERE project_id = ? AND user_id = ?", projectID, userID).Scan(&id)
		return panggil(t, tokenUntuk(t, aktor), http.MethodDelete, fmt.Sprintf("/api/v1/projects/%d/members/%d", projectID, id), nil)
	}
	harapKode(t, keluarkan(uji.A.PM, uji.A.ID, viewerDiProject(t, "PROJECT_MANAGER").ID), http.StatusOK, "dikeluarkan oleh PM")

	var tanpaPM uint64
	if err := dbTes.Raw(`INSERT INTO projects (project_code, name, created_by) VALUES ('UJI-TANPA-PM', 'Uji tanpa PM', ?) RETURNING id`, uji.Admin.ID).Scan(&tanpaPM).Error; err != nil {
		t.Fatal(err)
	}
	_, v := userBaru(t, "viewer-pm-tunggal", userentity.RoleViewer)
	if err := dbTes.Exec(`INSERT INTO project_members (project_id, user_id, project_role, status) VALUES (?, ?, 'PROJECT_MANAGER', 'ACTIVE')`, tanpaPM, v.ID).Error; err != nil {
		t.Fatal(err)
	}
	harapKode(t, keluarkan(uji.Admin, tanpaPM, v.ID), http.StatusOK, "dikeluarkan dari project tanpa PM")
}
