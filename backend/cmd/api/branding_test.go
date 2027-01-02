package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

type brandingUji struct {
	AppName      string `json:"app_name"`
	CompanyName  string `json:"company_name"`
	PrimaryColor string `json:"primary_color"`
}

// bacaBranding memanggil tanpa login, seperti halaman login.
func bacaBranding(t *testing.T) brandingUji {
	t.Helper()
	w := panggil(t, "", http.MethodGet, "/api/v1/branding", nil)
	harapKode(t, w, http.StatusOK, "baca identitas tanpa login")
	var isi struct {
		Data brandingUji `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	return isi.Data
}

func TestIdentitasBawaanNetral(t *testing.T) {
	if b := bacaBranding(t); b != (brandingUji{"PPMS", "", "#2563EB"}) {
		t.Fatalf("identitas bawaan: %+v", b)
	}
}

func TestAdminMengubahIdentitas(t *testing.T) {
	awal := bacaBranding(t)
	admin := tokenUntuk(t, uji.Admin)
	t.Cleanup(func() {
		harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", awal), http.StatusOK, "kembalikan identitas")
	})

	baru := map[string]any{"app_name": "  Portofolio Kita ", "company_name": "PT Contoh", "primary_color": "#0f766e"}
	harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", baru), http.StatusOK, "ubah identitas")
	harap := brandingUji{"Portofolio Kita", "PT Contoh", "#0F766E"}
	if b := bacaBranding(t); b != harap {
		t.Fatalf("identitas sesudah diubah: %+v", b)
	}
	var catatan int64
	dbTes.Table("audit_logs").Where("action = ? AND user_id = ?", "UPDATE_BRANDING", uji.Admin.ID).Count(&catatan)
	if catatan != 1 {
		t.Fatalf("catatan audit: %d, harap 1", catatan)
	}

	for nama, ubah := range map[string][2]string{
		"nama kosong":             {"app_name", "   "},
		"nama terlalu panjang":    {"app_name", "Nama aplikasi yang jelas terlalu panjang untuk sidebar"},
		"warna bukan hex":         {"primary_color", "biru"},
		"warna dengan transparan": {"primary_color", "#0F766E80"},
		"warna terlalu terang":    {"primary_color", "#FACC15"},
	} {
		t.Run(nama, func(t *testing.T) {
			body := map[string]any{"app_name": "Lain", "company_name": "Lain", "primary_color": "#1D4ED8"}
			body[ubah[0]] = ubah[1]
			harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", body), http.StatusBadRequest, nama)
			if b := bacaBranding(t); b != harap {
				t.Fatalf("identitas berubah walaupun ditolak: %+v", b)
			}
		})
	}
}
