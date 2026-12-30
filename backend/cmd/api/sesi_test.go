package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	"github.com/Kal-el21/backend/internal/shared/cookie"
)

// kirimAuth memanggil /auth/* seperti browser: refresh token lewat cookie.
// IP dibedakan tiap tes supaya tidak saling menghabiskan jatah rate limit.
func kirimAuth(t *testing.T, ip, path, refresh string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth"+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = ip + ":1000"
	req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
	req.Header.Set("X-CSRF-Token", csrfUji)
	if refresh != "" {
		req.AddCookie(&http.Cookie{Name: cookie.RefreshTokenCookie, Value: refresh})
	}
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	return w
}

func cookieRefresh(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == cookie.RefreshTokenCookie {
			return c
		}
	}
	return nil
}

func loginUji(t *testing.T, ip, email string) string {
	t.Helper()
	w := kirimAuth(t, ip, "/login", "", map[string]string{"email": email, "password": passwordUji})
	harapKode(t, w, http.StatusOK, "login")
	c := cookieRefresh(w)
	if c == nil || c.Value == "" {
		t.Fatal("login tidak mengirim refresh token")
	}
	return c.Value
}

func TestLogoutMengakhiriSesiLogin(t *testing.T) {
	const ip = "10.20.0.1"
	u, _ := userBaru(t, "sesi-logout", userentity.RoleUser)
	token := loginUji(t, ip, u.Email)
	if n := hitungBaris(t, "user_sessions", "user_id", u.ID); n != "1" {
		t.Errorf("satu login membuat %s sesi, harap 1", n)
	}
	harapKode(t, kirimAuth(t, ip, "/logout", token, nil), http.StatusOK, "logout")
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusUnauthorized, "refresh sesudah logout")

	if a, b := loginUji(t, ip, u.Email), loginUji(t, ip, u.Email); a == b {
		t.Error("dua login mendapat refresh token yang sama")
	}
}

// Dua tab bisa memakai refresh token yang sama hampir bersamaan; yang kalah cepat tidak boleh terlempar ke login.
func TestTokenYangBaruDirotasiMasihDiterimaSebentar(t *testing.T) {
	const ip = "10.20.0.2"
	u, _ := userBaru(t, "sesi-dua-tab", userentity.RoleUser)
	token := loginUji(t, ip, u.Email)
	mundurkan := func(detik int) {
		t.Helper()
		if err := dbTes.Exec("UPDATE user_sessions SET revoked_at = revoked_at - make_interval(secs => ?) WHERE user_id = ? AND revoked_reason = 'rotated'", detik, u.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusOK, "tab pertama")
	mundurkan(20)
	w := kirimAuth(t, ip, "/refresh", token, nil)
	harapKode(t, w, http.StatusOK, "tab kedua, 20 detik kemudian")
	baru := cookieRefresh(w).Value
	mundurkan(11)
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusUnauthorized, "token lama sesudah 31 detik; pemakaian ulang tidak memperpanjang masa tenggang")
	harapKode(t, kirimAuth(t, ip, "/refresh", baru, nil), http.StatusOK, "token baru tetap berlaku")

	token = loginUji(t, ip, u.Email)
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusOK, "rotasi sebelum versi token naik")
	dbTes.Exec("UPDATE users SET token_version = token_version + 1 WHERE id = ?", u.ID)
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusUnauthorized, "masa tenggang tidak berlaku sesudah semua perangkat dikeluarkan")
}

// Gangguan database saat refresh bukan berarti sesi habis: cookie dan sesi lama harus tetap ada.
func TestGangguanServerTidakMenghapusSesi(t *testing.T) {
	const ip = "10.20.0.3"
	u, _ := userBaru(t, "sesi-gangguan", userentity.RoleUser)
	token := loginUji(t, ip, u.Email)
	lepas := func() {
		dbTes.Exec("DROP TRIGGER IF EXISTS tolak_sesi ON user_sessions")
		dbTes.Exec("DROP FUNCTION IF EXISTS tolak_sesi()")
	}
	t.Cleanup(lepas)
	for _, q := range []string{
		fmt.Sprintf(`CREATE FUNCTION tolak_sesi() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.user_id = %d THEN RAISE EXCEPTION 'gangguan uji'; END IF; RETURN NEW; END $$`, u.ID),
		"CREATE TRIGGER tolak_sesi BEFORE INSERT ON user_sessions FOR EACH ROW EXECUTE FUNCTION tolak_sesi()",
	} {
		if err := dbTes.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	w := kirimAuth(t, ip, "/refresh", token, nil)
	harapKode(t, w, http.StatusInternalServerError, "refresh saat database terganggu")
	if c := cookieRefresh(w); c != nil {
		t.Errorf("cookie refresh diubah saat server terganggu: MaxAge=%d", c.MaxAge)
	}
	var aktif int64
	dbTes.Table("user_sessions").Where("user_id = ? AND revoked_at IS NULL", u.ID).Count(&aktif)
	if aktif == 0 {
		t.Error("sesi lama dicabut padahal sesi baru gagal dibuat")
	}
	lepas()
	harapKode(t, kirimAuth(t, ip, "/refresh", token, nil), http.StatusOK, "refresh setelah database pulih")
}
