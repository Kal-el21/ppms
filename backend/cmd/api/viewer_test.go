package main

import (
	"fmt"
	"net/http"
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
