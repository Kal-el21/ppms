package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
)

// Tenggat project hanya tampil untuk anggota aktifnya dan ADMIN.
func TestDeadlineHanyaProjectYangDiikuti(t *testing.T) {
	for _, p := range []projectUji{uji.A, uji.B} {
		var lama *time.Time
		dbTes.Raw("SELECT end_date FROM projects WHERE id = ?", p.ID).Scan(&lama)
		if err := dbTes.Exec("UPDATE projects SET end_date = ? WHERE id = ?", time.Now().AddDate(0, 0, 10), p.ID).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { dbTes.Exec("UPDATE projects SET end_date = ? WHERE id = ?", lama, p.ID) })
	}

	// Mantan anggota project B tidak lagi melihat tenggatnya.
	if err := dbTes.Exec(`INSERT INTO project_members (project_id, user_id, project_role, status) VALUES (?, ?, 'MEMBER', 'REMOVED')`,
		uji.B.ID, uji.A.Member.ID).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		dbTes.Exec("DELETE FROM project_members WHERE project_id = ? AND user_id = ?", uji.B.ID, uji.A.Member.ID)
	})

	for _, k := range []struct {
		nama   string
		user   userUji
		lihatA bool
		lihatB bool
	}{
		{"ADMIN", uji.Admin, true, true},
		{"PM A", uji.A.PM, true, false},
		{"mantan anggota B", uji.A.Member, true, false},
		{"bukan anggota", uji.User, false, false},
	} {
		w := panggil(t, tokenUntuk(t, k.user), http.MethodGet, "/api/v1/projects/deadline?window=90", nil)
		harapKode(t, w, http.StatusOK, k.nama)
		var isi struct {
			Data []struct {
				ID uint64 `json:"id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
			t.Fatal(err)
		}
		terlihat := map[uint64]bool{}
		for _, p := range isi.Data {
			terlihat[p.ID] = true
		}
		if terlihat[uji.A.ID] != k.lihatA || terlihat[uji.B.ID] != k.lihatB {
			t.Errorf("%s: melihat A=%v B=%v, harap A=%v B=%v", k.nama, terlihat[uji.A.ID], terlihat[uji.B.ID], k.lihatA, k.lihatB)
		}
	}
}

// Riwayat request mengikuti aturan detailnya: hanya pemilik dan ADMIN.
func TestRiwayatRequestHanyaUntukPemilik(t *testing.T) {
	id := requestUji(t, requestentity.StatusUnderReview)
	for _, jenis := range []string{"revisions", "approvals"} {
		path := fmt.Sprintf("/api/v1/project-requests/%d/%s", id, jenis)
		harapKode(t, panggil(t, tokenUntuk(t, uji.User), http.MethodGet, path, nil), http.StatusOK, jenis+" oleh pemilik")
		harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, path, nil), http.StatusOK, jenis+" oleh ADMIN")
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodGet, path, nil), http.StatusForbidden, jenis+" oleh user lain")
		harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/project-requests/999999/"+jenis, nil), http.StatusNotFound, jenis+" request tidak ada")
	}
}
