package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// bahasaSaya mengembalikan pilihan bahasa user; nil berarti mengikuti bahasa perusahaan.
func bahasaSaya(t *testing.T, u userUji) *string {
	t.Helper()
	w := panggil(t, tokenUntuk(t, u), http.MethodGet, "/api/v1/me", nil)
	harapKode(t, w, http.StatusOK, "baca profil")
	var isi struct {
		Data map[string]*json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	mentah, ada := isi.Data["language"]
	if !ada {
		t.Fatal("profil tidak memuat language")
	}
	if mentah == nil {
		return nil
	}
	var bahasa string
	if err := json.Unmarshal(*mentah, &bahasa); err != nil {
		t.Fatal(err)
	}
	return &bahasa
}

func pilihBahasa(t *testing.T, u userUji, body map[string]any, harap int, label string) {
	t.Helper()
	harapKode(t, panggil(t, tokenUntuk(t, u), http.MethodPut, "/api/v1/me/language", body), harap, label)
}

func TestUserMemilihBahasaSendiri(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET language = NULL") })
	if b := bahasaSaya(t, uji.User); b != nil {
		t.Fatalf("bahasa awal = %q, harap mengikuti perusahaan", *b)
	}
	pilihBahasa(t, uji.User, map[string]any{"language": "en"}, http.StatusOK, "pilih Inggris")
	if b := bahasaSaya(t, uji.User); b == nil || *b != "en" {
		t.Fatalf("bahasa sesudah memilih = %v, harap en", b)
	}
	if b := bahasaSaya(t, uji.Admin); b != nil {
		t.Fatalf("bahasa user lain ikut berubah menjadi %q", *b)
	}

	pilihBahasa(t, uji.User, map[string]any{"language": "fr"}, http.StatusBadRequest, "bahasa yang tidak tersedia")
	pilihBahasa(t, uji.User, map[string]any{}, http.StatusBadRequest, "tanpa language")
	if b := bahasaSaya(t, uji.User); b == nil || *b != "en" {
		t.Fatalf("bahasa berubah walaupun ditolak: %v", b)
	}

	pilihBahasa(t, uji.User, map[string]any{"language": ""}, http.StatusOK, "kembali mengikuti perusahaan")
	if b := bahasaSaya(t, uji.User); b != nil {
		t.Fatalf("bahasa sesudah dikosongkan = %q, harap mengikuti perusahaan", *b)
	}
}

func TestAdminMemilihBahasaPerusahaan(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE app_settings SET language = 'id'") })
	ubahPengaturan(t, "language", "en", http.StatusOK, "ganti bahasa perusahaan")
	if b := bacaBranding(t); b.Language != "en" || b.Locale != "id-ID" {
		t.Fatalf("bahasa = %q, format = %q; harap en dan id-ID", b.Language, b.Locale)
	}
	ubahPengaturan(t, "language", "fr", http.StatusBadRequest, "bahasa yang tidak tersedia")
	ubahPengaturan(t, "language", "", http.StatusBadRequest, "bahasa kosong")
	if b := bacaBranding(t); b.Language != "en" {
		t.Fatalf("bahasa berubah walaupun ditolak: %q", b.Language)
	}
}
