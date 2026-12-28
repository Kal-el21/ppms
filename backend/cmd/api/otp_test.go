package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/auth/jwt"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	"github.com/Kal-el21/backend/internal/shared/cookie"
	"golang.org/x/crypto/bcrypt"
)

const kodeOTPUji = "123456"

// mulaiLogin2FA menjalankan langkah 1 login 2FA, lalu mengganti hash OTP yang
// dikirim ke email dengan kode yang diketahui tes.
func mulaiLogin2FA(t *testing.T, u userentity.User) string {
	t.Helper()
	w := panggil(t, "", http.MethodPost, "/api/v1/auth/login", map[string]string{"email": u.Email, "password": passwordUji})
	harapKode(t, w, http.StatusOK, "login langkah 1")
	var isi struct {
		Data struct {
			TwoFARequired   bool   `json:"two_fa_required"`
			OTPSessionToken string `json:"otp_session_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil || !isi.Data.TwoFARequired || isi.Data.OTPSessionToken == "" {
		t.Fatalf("login langkah 1 harus meminta OTP, dapat: %s", w.Body.String())
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(kodeOTPUji), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := dbTes.Exec("UPDATE otp_tokens SET token_hash = ? WHERE user_id = ? AND used_at IS NULL", string(hash), u.ID).Error; err != nil {
		t.Fatal(err)
	}
	return isi.Data.OTPSessionToken
}

func TestLogin2FADitolakKalauSemuaPerangkatDikeluarkanDiTengahJalan(t *testing.T) {
	u, uu := userBaru(t, "otp-tengah", userentity.RoleUser)
	if err := dbTes.Exec("UPDATE users SET two_fa_enabled = true, token_version = 1 WHERE id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}

	// Kontrol: login 2FA biasa tetap berhasil dan token yang didapat berlaku.
	sesi := mulaiLogin2FA(t, u)
	w := panggil(t, "", http.MethodPost, "/api/v1/auth/verify-otp", map[string]string{"otp_session_token": sesi, "otp_code": kodeOTPUji})
	harapKode(t, w, http.StatusOK, "verify OTP tanpa gangguan")
	var akses string
	for _, c := range w.Result().Cookies() {
		if c.Name == cookie.AccessTokenCookie {
			akses = c.Value
		}
	}
	harapKode(t, panggil(t, akses, http.MethodGet, "/api/v1/me", nil), http.StatusOK, "token dari login 2FA")

	// Langkah 1 selesai, lalu pemilik akun mengeluarkan semua perangkat.
	sesi = mulaiLogin2FA(t, u)
	token, err := jwt.GenerateAccessToken(uu.ID, string(uu.Peran), nil, 1, cfgTes.JWTAccessSecret, 15)
	if err != nil {
		t.Fatal(err)
	}
	harapKode(t, panggil(t, token, http.MethodPost, "/api/v1/auth/revoke-sessions", nil), http.StatusOK, "keluarkan semua perangkat")

	w = panggil(t, "", http.MethodPost, "/api/v1/auth/verify-otp", map[string]string{"otp_session_token": sesi, "otp_code": kodeOTPUji})
	harapKode(t, w, http.StatusUnauthorized, "verify OTP setelah semua perangkat dikeluarkan")
}
