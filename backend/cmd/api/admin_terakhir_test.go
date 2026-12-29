package main

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

// hanyaAdmin menonaktifkan semua admin selain yang disebut selama tes berjalan.
func hanyaAdmin(t *testing.T, id ...uint64) {
	t.Helper()
	var lain []uint64
	dbTes.Raw("SELECT id FROM users WHERE system_role = 'ADMIN' AND is_active AND id NOT IN ?", id).Scan(&lain)
	if len(lain) == 0 {
		return
	}
	if err := dbTes.Exec("UPDATE users SET is_active = false WHERE id IN ?", lain).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET is_active = true WHERE id IN ?", lain) })
}

func jumlahAdminAktif() (n int64) {
	dbTes.Table("users").Where("system_role = 'ADMIN' AND is_active AND deleted_at IS NULL").Count(&n)
	return n
}

func TestAdminTerakhirTidakBisaDicabut(t *testing.T) {
	_, satu := userBaru(t, "admin-satu", userentity.RoleAdmin)
	_, dua := userBaru(t, "admin-dua", userentity.RoleAdmin)
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET is_active = false WHERE id IN ?", []uint64{satu.ID, dua.ID}) })
	hanyaAdmin(t, satu.ID, dua.ID)

	token := tokenUntuk(t, satu)
	peran := func(id uint64, p string) int {
		return panggil(t, token, http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", id), map[string]string{"system_role": p}).Code
	}
	nonaktif := func(id uint64) int {
		return panggil(t, token, http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", id), nil).Code
	}
	harap := func(label string, dapat, harap int) {
		t.Helper()
		if dapat != harap {
			t.Errorf("%s: status %d, harap %d", label, dapat, harap)
		}
	}

	harap("menonaktifkan admin lain", nonaktif(dua.ID), http.StatusOK)
	// Admin nonaktif tidak dihitung, jadi "satu" sekarang admin terakhir.
	harap("menurunkan admin terakhir", peran(satu.ID, "USER"), http.StatusConflict)
	harap("menonaktifkan admin terakhir", nonaktif(satu.ID), http.StatusConflict)
	harap("menyimpan peran ADMIN yang sama", peran(satu.ID, "ADMIN"), http.StatusOK)
	harap("menurunkan admin nonaktif", peran(dua.ID, "USER"), http.StatusOK)
	if n := jumlahAdminAktif(); n != 1 {
		t.Fatalf("admin aktif = %d, harap 1", n)
	}

	dbTes.Exec("UPDATE users SET system_role = 'ADMIN', is_active = true WHERE id = ?", dua.ID)
	harap("menurunkan diri sendiri saat ada admin lain", peran(satu.ID, "USER"), http.StatusOK)
}

// Dua admin yang saling mencabut bersamaan tetap menyisakan satu admin.
func TestDuaAdminSalingMencabutMenyisakanSatu(t *testing.T) {
	_, satu := userBaru(t, "saling-satu", userentity.RoleAdmin)
	_, dua := userBaru(t, "saling-dua", userentity.RoleAdmin)
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET is_active = false WHERE id IN ?", []uint64{satu.ID, dua.ID}) })
	hanyaAdmin(t, satu.ID, dua.ID)

	kunci := dbTes.Begin()
	defer kunci.Rollback()
	if err := kunci.Exec("SELECT id FROM users WHERE id IN ? FOR UPDATE", []uint64{satu.ID, dua.ID}).Error; err != nil {
		t.Fatal(err)
	}
	tokenSatu, tokenDua := tokenUntuk(t, satu), tokenUntuk(t, dua)
	var kode [2]int
	var wg sync.WaitGroup
	wg.Go(func() {
		kode[0] = panggil(t, tokenSatu, http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", dua.ID), map[string]string{"system_role": "USER"}).Code
	})
	wg.Go(func() {
		kode[1] = panggil(t, tokenDua, http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", satu.ID), nil).Code
	})
	menunggu := tungguTertahan(2)
	kunci.Rollback()
	wg.Wait()
	if menunggu < 2 {
		t.Fatalf("hanya %d dari 2 permintaan yang sempat bertabrakan", menunggu)
	}
	if kode[0]+kode[1] != http.StatusOK+http.StatusConflict {
		t.Errorf("status %v, harap satu 200 dan satu 409", kode)
	}
	if n := jumlahAdminAktif(); n != 1 {
		t.Errorf("admin aktif = %d, harap 1", n)
	}
}
