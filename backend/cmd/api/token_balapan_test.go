package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
	"github.com/Kal-el21/backend/internal/shared/cookie"
)

// Salinan user yang dibaca sebelum ganti password tidak boleh mengembalikan
// password dan versi token lama saat disimpan (mis. admin mengubah peran bersamaan).
func TestUpdateUserTidakMenimpaPasswordDanVersiToken(t *testing.T) {
	u, uu := userBaru(t, "salinan-lama", userentity.RoleUser)
	repo := userrepo.NewUserRepository(dbTes)
	lama, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatal(err)
	}

	token := tokenUntuk(t, uu)
	harapKode(t, panggil(t, token, http.MethodPost, "/api/v1/auth/change-password",
		map[string]string{"old_password": passwordUji, "new_password": "PasswordBaru#2026"}), http.StatusOK, "ganti password")

	lama.FullName = "nama dari salinan lama"
	if err := repo.Update(lama); err != nil {
		t.Fatal(err)
	}

	var sekarang userentity.User
	dbTes.First(&sekarang, u.ID)
	if sekarang.PasswordHash == u.PasswordHash {
		t.Fatal("password lama kembali setelah salinan lama disimpan")
	}
	if sekarang.TokenVersion != 1 {
		t.Fatalf("versi token harus tetap 1, dapat %d", sekarang.TokenVersion)
	}
}

// Sesi yang dibuat dengan versi token lama (refresh yang berbalapan dengan
// pencabutan sesi) tidak boleh bisa dipakai refresh lagi.
func TestRefreshDitolakKalauVersiTokenBerubah(t *testing.T) {
	u, _ := userBaru(t, "refresh-balapan", userentity.RoleUser)
	w := panggil(t, "", http.MethodPost, "/api/v1/auth/login", map[string]string{"email": u.Email, "password": passwordUji})
	harapKode(t, w, http.StatusOK, "login")
	var refresh string
	for _, c := range w.Result().Cookies() {
		if c.Name == cookie.RefreshTokenCookie {
			refresh = c.Value
		}
	}
	if refresh == "" {
		t.Fatal("login tidak mengirim refresh token")
	}

	if err := dbTes.Exec("UPDATE users SET token_version = token_version + 1 WHERE id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: cookie.RefreshTokenCookie, Value: refresh})
	req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
	req.Header.Set("X-CSRF-Token", csrfUji)
	r := httptest.NewRecorder()
	routerTes.ServeHTTP(r, req)
	harapKode(t, r, http.StatusUnauthorized, "refresh dengan sesi dari versi token lama")
}

// Ganti password hanya berlaku kalau password di database masih yang tadi
// diverifikasi; dua ganti password yang berbalapan tidak saling menimpa.
func TestGantiPasswordGagalKalauPasswordSudahBerubah(t *testing.T) {
	u, _ := userBaru(t, "ganti-balapan", userentity.RoleUser)
	repo := userrepo.NewUserRepository(dbTes)
	berhasil, err := repo.GantiPassword(u.ID, "hash-yang-sudah-tidak-berlaku", "hash-baru")
	if err != nil {
		t.Fatal(err)
	}
	if berhasil {
		t.Fatal("ganti password harus gagal kalau hash lama sudah tidak cocok")
	}
	var sekarang userentity.User
	dbTes.First(&sekarang, u.ID)
	if sekarang.PasswordHash != u.PasswordHash || sekarang.TokenVersion != 0 {
		t.Fatal("data user tidak boleh berubah saat ganti password gagal")
	}
}
