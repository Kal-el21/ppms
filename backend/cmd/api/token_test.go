package main

import (
	"net/http"
	"testing"

	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	"github.com/Kal-el21/backend/internal/shared/cookie"
	"golang.org/x/crypto/bcrypt"
)

func userBaru(t *testing.T, nama string, peran userentity.SystemRole) (userentity.User, userUji) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(passwordUji), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	u := userentity.User{FullName: nama, Email: nama + "@uji.local", PasswordHash: string(hash), SystemRole: peran, IsActive: true}
	if err := dbTes.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u, userUji{ID: u.ID, Peran: peran}
}

// loginToken login lewat endpoint sungguhan dan mengembalikan access token dari cookie.
func loginToken(t *testing.T, email, password string) string {
	t.Helper()
	w := panggil(t, "", http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password})
	harapKode(t, w, http.StatusOK, "login "+email)
	for _, c := range w.Result().Cookies() {
		if c.Name == cookie.AccessTokenCookie {
			return c.Value
		}
	}
	t.Fatalf("login %s tidak mengirim cookie access token", email)
	return ""
}

func TestTokenLamaDitolakSetelahGantiPassword(t *testing.T) {
	u, _ := userBaru(t, "token-ganti", userentity.RoleUser)
	lama := loginToken(t, u.Email, passwordUji)
	harapKode(t, panggil(t, lama, http.MethodGet, "/api/v1/me", nil), http.StatusOK, "token sebelum ganti password")

	harapKode(t, panggil(t, lama, http.MethodPost, "/api/v1/auth/change-password",
		map[string]string{"old_password": passwordUji, "new_password": "PasswordBaru#2026"}), http.StatusOK, "ganti password")

	harapKode(t, panggil(t, lama, http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "token lama setelah ganti password")
	baru := loginToken(t, u.Email, "PasswordBaru#2026")
	harapKode(t, panggil(t, baru, http.MethodGet, "/api/v1/me", nil), http.StatusOK, "token baru setelah login ulang")
}

func TestTokenLamaDitolakSetelahKeluarkanSemuaPerangkat(t *testing.T) {
	u, _ := userBaru(t, "token-revoke", userentity.RoleUser)
	lama := loginToken(t, u.Email, passwordUji)
	harapKode(t, panggil(t, lama, http.MethodPost, "/api/v1/auth/revoke-sessions", nil), http.StatusOK, "keluarkan semua perangkat")
	harapKode(t, panggil(t, lama, http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "token lama setelah keluarkan semua perangkat")
	baru := loginToken(t, u.Email, passwordUji)
	harapKode(t, panggil(t, baru, http.MethodGet, "/api/v1/me", nil), http.StatusOK, "token baru setelah login ulang")
}
