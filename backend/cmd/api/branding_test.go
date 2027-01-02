package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type brandingUji struct {
	AppName      string `json:"app_name"`
	CompanyName  string `json:"company_name"`
	PrimaryColor string `json:"primary_color"`
	LogoURL      string `json:"logo_url"`
	IconURL      string `json:"icon_url"`
	Currency     string `json:"currency"`
	Locale       string `json:"locale"`
	Timezone     string `json:"timezone"`
	Language     string `json:"language"`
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
	if b := bacaBranding(t); b != (brandingUji{AppName: "PPMS", PrimaryColor: "#2563EB", Currency: "IDR", Locale: "id-ID", Timezone: "Asia/Jakarta", Language: "id"}) {
		t.Fatalf("identitas bawaan: %+v", b)
	}
}

func TestAdminMengubahIdentitas(t *testing.T) {
	awal := bacaBranding(t)
	admin := tokenUntuk(t, uji.Admin)
	t.Cleanup(func() {
		harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", awal), http.StatusOK, "kembalikan identitas")
	})

	jumlahCatatan := func() (n int64) {
		dbTes.Table("audit_logs").Where("action = ? AND user_id = ?", "UPDATE_BRANDING", uji.Admin.ID).Count(&n)
		return n
	}
	catatanAwal := jumlahCatatan()

	baru := map[string]any{"app_name": "  Portofolio Kita ", "company_name": "PT Contoh", "primary_color": "#0f766e"}
	harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", baru), http.StatusOK, "ubah identitas")
	harap := brandingUji{AppName: "Portofolio Kita", CompanyName: "PT Contoh", PrimaryColor: "#0F766E", Currency: "IDR", Locale: "id-ID", Timezone: "Asia/Jakarta", Language: "id"}
	if b := bacaBranding(t); b != harap {
		t.Fatalf("identitas sesudah diubah: %+v", b)
	}
	// Halaman lama yang hanya mengubah warna tidak boleh mengembalikan nama yang sudah diganti admin lain.
	harapKode(t, panggil(t, admin, http.MethodPut, "/api/v1/admin/branding", map[string]any{"primary_color": "#1D4ED8"}), http.StatusOK, "ubah warna saja")
	harap.PrimaryColor = "#1D4ED8"
	if b := bacaBranding(t); b != harap {
		t.Fatalf("identitas sesudah warna saja diubah: %+v", b)
	}
	if catatan := jumlahCatatan() - catatanAwal; catatan != 2 {
		t.Fatalf("catatan audit: %d, harap 2", catatan)
	}

	for nama, ubah := range map[string][2]string{
		"nama kosong":             {"app_name", "   "},
		"nama terlalu panjang":    {"app_name", "Nama aplikasi yang jelas terlalu panjang untuk sidebar"},
		"warna kosong":            {"primary_color", ""},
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

// Logo dan ikon bisa dilihat tanpa login, dan berkas lama terhapus saat diganti atau dihapus.
func TestLogoDanIkon(t *testing.T) {
	admin := tokenUntuk(t, uji.Admin)
	for jenis, alamat := range map[string]func() string{
		"logo": func() string { return bacaBranding(t).LogoURL },
		"icon": func() string { return bacaBranding(t).IconURL },
	} {
		t.Run(jenis, func(t *testing.T) {
			tersimpan := func() (n int) {
				berkasS3.Range(func(k, _ any) bool {
					if strings.Contains(k.(string), "/branding/"+jenis+"/") {
						n++
					}
					return true
				})
				return n
			}
			lihat, ubah := "/api/v1/branding/"+jenis, "/api/v1/admin/branding/"+jenis
			harapKode(t, panggil(t, "", http.MethodGet, lihat, nil), http.StatusNotFound, "belum diunggah")

			harapIsi(t, unggahGambar(t, uji.Admin, ubah, "file", "image/png", "<svg onload=alert(1)>"), http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "SVG mengaku PNG")
			harapIsi(t, unggahGambar(t, uji.Admin, ubah, "file", "image/png", pngUji+strings.Repeat("x", 2<<20)), http.StatusBadRequest, "FILE_TOO_LARGE", "lebih dari 2 MB")
			harapKode(t, unggahGambar(t, uji.A.PM, ubah, "file", "image/png", pngUji), http.StatusForbidden, "unggah sebagai PM")
			if tersimpan() != 0 || alamat() != "" {
				t.Fatal("berkas yang ditolak tetap tersimpan")
			}

			var lama string
			for _, isi := range []string{pngUji + "satu", pngUji + "dua"} {
				harapKode(t, unggahGambar(t, uji.Admin, ubah, "file", "image/png", isi), http.StatusOK, "unggah")
				url := alamat()
				if !strings.HasPrefix(url, "/branding/"+jenis+"?v=") || url == lama {
					t.Fatalf("alamat %q, sebelumnya %q", url, lama)
				}
				lama = url
				w := panggil(t, "", http.MethodGet, "/api/v1"+url, nil)
				harapKode(t, w, http.StatusOK, "lihat tanpa login")
				if w.Body.String() != isi || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
					t.Errorf("isi atau header salah: %v", w.Header())
				}
				if n := tersimpan(); n != 1 {
					t.Errorf("%d berkas tersimpan, harap 1", n)
				}
			}

			harapKode(t, panggil(t, admin, http.MethodDelete, ubah, nil), http.StatusOK, "hapus")
			if tersimpan() != 0 || alamat() != "" {
				t.Error("berkas masih ada setelah dihapus")
			}
		})
	}
}
