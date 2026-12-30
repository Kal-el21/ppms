package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	ipLuar  = "203.0.113.5" // klien yang langsung menembak backend
	ipProxy = "172.18.0.5"  // nginx di jaringan Docker
)

// kirimLewat mengirim body mentah dari alamat koneksi tertentu dengan X-Forwarded-For tertentu.
func kirimLewat(path, body, alamat, xff string) int {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = alamat + ":1000"
	req.Header.Set("X-Forwarded-For", xff)
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	return w.Code
}

func loginSalah(email string) string {
	return fmt.Sprintf(`{"email":%q,"password":"salah"}`, email)
}

func harapStatus(t *testing.T, kode, harap int, konteks string) {
	t.Helper()
	if kode != harap {
		t.Errorf("%s: status %d, harap %d", konteks, kode, harap)
	}
}

func TestBatasLoginTidakBisaDilewati(t *testing.T) {
	cara := map[string]func(i int) int{
		"X-Forwarded-For palsu": func(i int) int {
			return kirimLewat("/login", loginSalah("palsu@uji.local"), ipLuar, fmt.Sprintf("198.51.100.%d", i))
		},
		"huruf besar dan kecil": func(i int) int {
			return kirimLewat("/login", loginSalah(strings.ToUpper("hurufbesar"[:i])+"hurufbesar"[i:]+"@uji.local"), ipProxy, "198.51.101.1")
		},
		"field email ganda": func(i int) int {
			body := fmt.Sprintf(`{"email":"acak%d@uji.local","EMAIL":"ganda@uji.local","password":"salah"}`, i)
			return kirimLewat("/login", body, ipProxy, "198.51.101.2")
		},
	}
	for nama, kirim := range cara {
		for i := range 5 {
			harapStatus(t, kirim(i), http.StatusUnauthorized, fmt.Sprintf("%s, percobaan %d", nama, i+1))
		}
		harapStatus(t, kirim(5), http.StatusTooManyRequests, nama+", percobaan 6")
	}
}

// Satu kantor biasanya keluar dari satu IP; mereka tidak boleh saling menghabiskan jatah.
func TestSatuKantorTidakSalingMembatasi(t *testing.T) {
	const kantor = "198.51.102.1"
	for i := range 60 {
		harapStatus(t, kirimLewat("/login", loginSalah(fmt.Sprintf("orang%d@uji.local", i)), ipProxy, kantor), http.StatusUnauthorized, fmt.Sprintf("orang ke-%d", i+1))
	}
	harapStatus(t, kirimLewat("/login", loginSalah("orang61@uji.local"), ipProxy, kantor), http.StatusTooManyRequests, "login ke-61 dalam semenit dari satu IP")
	harapStatus(t, kirimLewat("/login", loginSalah("orang1@uji.local"), ipProxy, "198.51.102.2"), http.StatusUnauthorized, "IP lain tidak ikut dibatasi")

	for i := range 300 {
		harapStatus(t, kirimLewat("/refresh", "", ipProxy, kantor), http.StatusUnauthorized, fmt.Sprintf("refresh ke-%d", i+1))
	}
	harapStatus(t, kirimLewat("/refresh", "", ipProxy, kantor), http.StatusTooManyRequests, "refresh ke-301")
}

func TestBatasKirimUlangOTP(t *testing.T) {
	const body = `{"otp_session_token":"tidak-ada"}`
	for i := range 5 {
		harapStatus(t, kirimLewat("/resend-otp", body, ipProxy, "198.51.103.1"), http.StatusUnauthorized, fmt.Sprintf("kirim ulang %d", i+1))
	}
	harapStatus(t, kirimLewat("/resend-otp", body, ipProxy, "198.51.103.1"), http.StatusTooManyRequests, "kirim ulang 6")
}

func TestKirimUlangOTPTetapDibatasiPerIP(t *testing.T) {
	kirim := func(i int) int {
		return kirimLewat("/resend-otp", fmt.Sprintf(`{"otp_session_token":"acak-%d"}`, i), ipProxy, "198.51.104.1")
	}
	for i := range 60 {
		harapStatus(t, kirim(i), http.StatusUnauthorized, fmt.Sprintf("token acak ke-%d", i+1))
	}
	harapStatus(t, kirim(60), http.StatusTooManyRequests, "token acak ke-61")
}

func TestBodyAuthDibatasi(t *testing.T) {
	kode := kirimLewat("/login", loginSalah(strings.Repeat("a", 64<<10)+"@uji.local"), ipProxy, "198.51.105.1")
	harapStatus(t, kode, http.StatusBadRequest, "body 64 KB")
	body := `{"email":"kecil@uji.local","password":"salah","x":"` + strings.Repeat("a", 64<<10) + `"}`
	harapStatus(t, kirimLewat("/login", body, ipProxy, "198.51.105.1"), http.StatusBadRequest, "body 64 KB di field lain")
}
