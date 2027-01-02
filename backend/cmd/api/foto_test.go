package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/Kal-el21/backend/internal/shared/cookie"
)

const pngUji = "\x89PNG\r\n\x1a\nisi foto uji "

func unggahFoto(t *testing.T, u userUji, jenis, isi string) *httptest.ResponseRecorder {
	t.Helper()
	return unggahGambar(t, u, "/api/v1/me/photo", "photo", jenis, isi)
}

func unggahGambar(t *testing.T, u userUji, url, kolom, jenis, isi string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	f, err := form.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {fmt.Sprintf(`form-data; name=%q; filename="gambar.png"`, kolom)},
		"Content-Type":        {jenis},
	})
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(f, isi)
	form.Close()

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tokenUntuk(t, u))
	req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
	req.Header.Set("X-CSRF-Token", csrfUji)
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	return w
}

func alamatFoto(t *testing.T, u userUji) string {
	t.Helper()
	w := panggil(t, tokenUntuk(t, u), http.MethodGet, "/api/v1/me", nil)
	harapKode(t, w, http.StatusOK, "profil")
	var hasil struct {
		Data struct {
			Foto string `json:"profile_photo_url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &hasil); err != nil {
		t.Fatal(err)
	}
	return hasil.Data.Foto
}

func jumlahFotoTersimpan() (n int) {
	berkasS3.Range(func(k, _ any) bool {
		if strings.Contains(k.(string), "/profile-photos/") {
			n++
		}
		return true
	})
	return n
}

// Foto disajikan backend, alamatnya berganti saat foto diganti, dan foto lama terhapus.
func TestFotoProfil(t *testing.T) {
	u := uji.B.Member
	sebelum := jumlahFotoTersimpan()
	harapKode(t, panggil(t, tokenUntuk(t, u), http.MethodGet, "/api/v1/me/photo", nil), http.StatusNotFound, "belum punya foto")

	var alamatLama string
	for _, isi := range []string{pngUji + "satu", pngUji + "dua"} {
		harapKode(t, unggahFoto(t, u, "image/png", isi), http.StatusOK, "unggah foto")

		alamat := alamatFoto(t, u)
		if !strings.HasPrefix(alamat, "/me/photo?v=") || alamat == alamatLama {
			t.Fatalf("alamat foto %q, sebelumnya %q", alamat, alamatLama)
		}
		alamatLama = alamat

		w := panggil(t, tokenUntuk(t, u), http.MethodGet, "/api/v1"+alamat, nil)
		harapKode(t, w, http.StatusOK, "lihat foto")
		if w.Body.String() != isi || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("foto tidak sama dengan yang diunggah: %q %v", w.Body.String(), w.Header())
		}
	}
	if n := jumlahFotoTersimpan() - sebelum; n != 1 {
		t.Errorf("%d foto tersimpan, harap 1", n)
	}
}

// Jenis foto ditentukan dari isinya, bukan dari pengakuan browser.
func TestFotoProfilYangBukanGambarDitolak(t *testing.T) {
	u := uji.B.PM
	sebelum := jumlahFotoTersimpan()
	harapIsi(t, unggahFoto(t, u, "image/png", "<html><script>alert(1)</script>"), http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "HTML mengaku PNG")
	if jumlahFotoTersimpan() != sebelum || alamatFoto(t, u) != "" {
		t.Error("berkas yang ditolak tetap tersimpan")
	}
}
