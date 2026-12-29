package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

func tambahAnggota(t *testing.T, aktor userUji, projectID, userID uint64, role string) (int, string) {
	t.Helper()
	w := panggil(t, tokenUntuk(t, aktor), http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/members", projectID),
		map[string]any{"user_id": userID, "project_role": role})
	return w.Code, w.Body.String()
}

// Anggota yang dikeluarkan bisa ditambahkan lagi dengan role baru.
func TestAnggotaLamaBisaDitambahkanLagi(t *testing.T) {
	_, u := userBaru(t, "anggota-kembali", userentity.RoleUser)
	pm := uji.A.PM
	kode, isi := tambahAnggota(t, pm, uji.A.ID, u.ID, "MEMBER")
	if kode != http.StatusCreated {
		t.Fatalf("tambah pertama: %d %s", kode, isi)
	}
	if kode, isi = tambahAnggota(t, pm, uji.A.ID, u.ID, "OBSERVER"); kode != http.StatusConflict {
		t.Errorf("sudah anggota: status %d, harap 409; %s", kode, isi)
	}

	var id uint64
	dbTes.Raw("SELECT id FROM project_members WHERE project_id = ? AND user_id = ?", uji.A.ID, u.ID).Scan(&id)
	harapKode(t, panggil(t, tokenUntuk(t, pm), http.MethodDelete, fmt.Sprintf("/api/v1/projects/%d/members/%d", uji.A.ID, id), nil), http.StatusOK, "keluarkan")

	kode, isi = tambahAnggota(t, pm, uji.A.ID, u.ID, "OBSERVER")
	if kode != http.StatusCreated {
		t.Fatalf("tambah lagi: status %d, harap 201; %s", kode, isi)
	}
	var hasil struct {
		Data struct {
			ID uint64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(isi), &hasil); err != nil || hasil.Data.ID != id {
		t.Errorf("id anggota = %d, harap %d (%v)", hasil.Data.ID, id, err)
	}
	var baris struct {
		ProjectRole string
		Status      string
		Keluar      bool
	}
	dbTes.Raw("SELECT project_role, status, left_at IS NOT NULL AS keluar FROM project_members WHERE id = ?", id).Scan(&baris)
	if baris.ProjectRole != "OBSERVER" || baris.Status != "ACTIVE" || baris.Keluar {
		t.Errorf("anggota = %+v, harap OBSERVER ACTIVE tanpa tanggal keluar", baris)
	}
}

func TestTambahAnggotaHanyaUserAktif(t *testing.T) {
	_, nonaktif := userBaru(t, "anggota-nonaktif", userentity.RoleUser)
	dbTes.Exec("UPDATE users SET is_active = false WHERE id = ?", nonaktif.ID)
	for nama, id := range map[string]uint64{"nonaktif": nonaktif.ID, "tidak ada": 999999} {
		if kode, isi := tambahAnggota(t, uji.A.PM, uji.A.ID, id, "MEMBER"); kode != http.StatusBadRequest {
			t.Errorf("user %s: status %d, harap 400; %s", nama, kode, isi)
		}
	}
}

// Sama seperti ubah role: hanya ADMIN yang mengangkat PM.
func TestHanyaAdminMengangkatPM(t *testing.T) {
	_, u := userBaru(t, "calon-pm", userentity.RoleUser)
	if kode, isi := tambahAnggota(t, uji.A.PM, uji.A.ID, u.ID, "PROJECT_MANAGER"); kode != http.StatusForbidden {
		t.Errorf("oleh PM: status %d, harap 403; %s", kode, isi)
	}
	if kode, isi := tambahAnggota(t, uji.Admin, uji.B.ID, u.ID, "PROJECT_MANAGER"); kode != http.StatusCreated {
		t.Errorf("oleh ADMIN: status %d, harap 201; %s", kode, isi)
	}
}

// Calon anggota: user aktif di luar project, hanya ID dan nama.
func TestCalonAnggota(t *testing.T) {
	_, calon := userBaru(t, "calon-anggota", userentity.RoleUser)
	_, nonaktif := userBaru(t, "calon-nonaktif", userentity.RoleUser)
	dbTes.Exec("UPDATE users SET is_active = false WHERE id = ?", nonaktif.ID)
	_, keluar := userBaru(t, "calon-pernah-keluar", userentity.RoleUser)
	dbTes.Exec("INSERT INTO project_members (project_id, user_id, project_role, status) VALUES (?, ?, 'MEMBER', 'REMOVED')", uji.A.ID, keluar.ID)

	path := fmt.Sprintf("/api/v1/projects/%d/member-candidates", uji.A.ID)
	for _, aktor := range []userUji{uji.A.PM, uji.Admin} {
		w := panggil(t, tokenUntuk(t, aktor), http.MethodGet, path, nil)
		harapKode(t, w, http.StatusOK, "calon anggota")
		var isi struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
			t.Fatal(err)
		}
		ada := map[uint64]bool{}
		for _, u := range isi.Data {
			if len(u) != 2 || u["full_name"] == "" {
				t.Fatalf("isi calon = %v, harap hanya id dan full_name", u)
			}
			ada[uint64(u["id"].(float64))] = true
		}
		for nama, k := range map[string]struct {
			id    uint64
			harap bool
		}{
			"user aktif": {calon.ID, true}, "pernah keluar": {keluar.ID, true},
			"nonaktif": {nonaktif.ID, false}, "sudah anggota": {uji.A.Member.ID, false},
		} {
			if ada[k.id] != k.harap {
				t.Errorf("%s: ada=%v, harap %v", nama, ada[k.id], k.harap)
			}
		}
	}
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.Member), http.MethodGet, path, nil), http.StatusForbidden, "MEMBER")
	harapKode(t, panggil(t, tokenUntuk(t, uji.B.PM), http.MethodGet, path, nil), http.StatusForbidden, "PM project lain")
}

func TestDaftarAnggotaMembawaNama(t *testing.T) {
	w := panggil(t, tokenUntuk(t, uji.A.Member), http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/members", uji.A.ID), nil)
	harapKode(t, w, http.StatusOK, "daftar anggota")
	var isi struct {
		Data []struct {
			UserID   uint64 `json:"user_id"`
			UserName string `json:"user_name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	for _, m := range isi.Data {
		var nama string
		dbTes.Raw("SELECT full_name FROM users WHERE id = ?", m.UserID).Scan(&nama)
		if m.UserName == "" || m.UserName != nama {
			t.Errorf("anggota %d: nama %q, harap %q", m.UserID, m.UserName, nama)
		}
	}
	if len(isi.Data) < 2 {
		t.Errorf("anggota = %d, harap minimal 2", len(isi.Data))
	}
}

// Akun VIEWER hanya untuk membaca, jadi tidak bisa menjadi PM; aturan yang sama berlaku saat approval request.
func TestViewerTidakBisaMenjadiPM(t *testing.T) {
	_, viewer := userBaru(t, "viewer-calon-pm", userentity.RoleViewer)
	if kode, isi := tambahAnggota(t, uji.Admin, uji.A.ID, viewer.ID, "PROJECT_MANAGER"); kode != http.StatusBadRequest {
		t.Fatalf("tambah VIEWER sebagai PM = %d, harap 400; body: %s", kode, isi)
	}
	if kode, isi := tambahAnggota(t, uji.Admin, uji.A.ID, viewer.ID, "OBSERVER"); kode != http.StatusCreated {
		t.Fatalf("tambah VIEWER sebagai observer = %d; body: %s", kode, isi)
	}
	var id uint64
	dbTes.Raw("SELECT id FROM project_members WHERE project_id = ? AND user_id = ?", uji.A.ID, viewer.ID).Scan(&id)
	harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodPatch, fmt.Sprintf("/api/v1/projects/%d/members/%d/role", uji.A.ID, id),
		map[string]string{"project_role": "PROJECT_MANAGER"}), http.StatusBadRequest, "VIEWER diangkat jadi PM")
}
