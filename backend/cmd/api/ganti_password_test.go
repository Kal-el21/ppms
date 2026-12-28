package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/auth/jwt"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	"golang.org/x/crypto/bcrypt"
)

func wajibGanti(t *testing.T, kolom string, nilai any) bool {
	t.Helper()
	var wajib bool
	if err := dbTes.Raw("SELECT must_change_password FROM users WHERE "+kolom+" = ?", nilai).Scan(&wajib).Error; err != nil {
		t.Fatalf("membaca must_change_password: %v", err)
	}
	return wajib
}

func TestAdminBawaanWajibGantiPassword(t *testing.T) {
	if !wajibGanti(t, "email", "admin@ppms.local") {
		t.Fatal("admin bawaan dari migrasi seharusnya wajib ganti password")
	}
}

func TestWajibGantiPasswordMemblokirSampaiDiganti(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwordUji), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	u := userentity.User{FullName: "wajib-ganti", Email: "wajib-ganti@uji.local", PasswordHash: string(hash), SystemRole: userentity.RoleAdmin, IsActive: true}
	if err := dbTes.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	if err := dbTes.Exec("UPDATE users SET must_change_password = true WHERE id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}
	token := tokenUntuk(t, userUji{ID: u.ID, Peran: userentity.RoleAdmin})

	w := panggil(t, token, http.MethodGet, "/api/v1/projects", nil)
	harapKode(t, w, http.StatusForbidden, "endpoint biasa sebelum ganti password")
	if !strings.Contains(w.Body.String(), "PASSWORD_CHANGE_REQUIRED") {
		t.Fatalf("harap kode PASSWORD_CHANGE_REQUIRED, dapat: %s", w.Body.String())
	}

	w = panggil(t, token, http.MethodGet, "/api/v1/me", nil)
	harapKode(t, w, http.StatusOK, "profil sendiri tetap bisa dibuka")
	if !strings.Contains(w.Body.String(), `"must_change_password":true`) {
		t.Fatalf("profil harus memberi tahu wajib ganti password, dapat: %s", w.Body.String())
	}

	harapKode(t, panggil(t, token, http.MethodPut, "/api/v1/me", map[string]string{"full_name": "ubah"}),
		http.StatusForbidden, "ubah profil sebelum ganti password")

	for nama, baru := range map[string]string{"sama dengan password lama": passwordUji, "kurang dari 8 karakter": "Ab#1"} {
		w = panggil(t, token, http.MethodPost, "/api/v1/auth/change-password",
			map[string]string{"old_password": passwordUji, "new_password": baru})
		harapKode(t, w, http.StatusBadRequest, "password baru "+nama)
		if !wajibGanti(t, "id", u.ID) {
			t.Fatalf("tanda wajib ganti tidak boleh mati karena password baru %s", nama)
		}
	}

	w = panggil(t, token, http.MethodPost, "/api/v1/auth/change-password",
		map[string]string{"old_password": passwordUji, "new_password": "PasswordBaru#2026"})
	harapKode(t, w, http.StatusOK, "ganti password")

	if wajibGanti(t, "id", u.ID) {
		t.Fatal("tanda wajib ganti password harus mati setelah password diganti")
	}
	// Token lama ditolak karena versi token naik; token baru (versi 1) dipakai sesudahnya.
	harapKode(t, panggil(t, token, http.MethodGet, "/api/v1/projects", nil), http.StatusUnauthorized, "token lama setelah ganti password")
	baru, err := jwt.GenerateAccessToken(u.ID, string(userentity.RoleAdmin), nil, 1, cfgTes.JWTAccessSecret, 15)
	if err != nil {
		t.Fatal(err)
	}
	harapKode(t, panggil(t, baru, http.MethodGet, "/api/v1/projects", nil), http.StatusOK, "endpoint biasa setelah ganti password")
}
