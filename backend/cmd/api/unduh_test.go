package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"testing"
)

func unggahUntukDiunduh(t *testing.T, nama, isi string) (path, objek string) {
	t.Helper()
	w := unggahBerkas(t, uji.A.Member, "PROJECT", uji.A.ID, nama, isi)
	harapKode(t, w, http.StatusCreated, "unggah "+nama)
	var hasil struct {
		Data struct {
			ID uint64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &hasil); err != nil {
		t.Fatal(err)
	}
	if err := dbTes.Raw(`SELECT file_path FROM attachments WHERE id = ?`, hasil.Data.ID).Scan(&objek).Error; err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("/api/v1/attachments/%d/download", hasil.Data.ID), objek
}

// Berkas dikirim backend, dengan isi dan nama yang sama seperti saat diunggah.
func TestUnduhLampiranLewatBackend(t *testing.T) {
	// Lebih dari 64 KB supaya terkirim dalam beberapa potongan.
	isi := "%PDF-1.4\n" + strings.Repeat("isi berkas uji\r\n", 9000)
	nama := `Laporan "akhir" – 財務.pdf`
	path, objek := unggahUntukDiunduh(t, nama, isi)

	if strings.Contains(objek, "Laporan") {
		t.Errorf("nama asli berkas ikut tersimpan di nama objek: %s", objek)
	}

	w := panggil(t, tokenUntuk(t, uji.A.Member), http.MethodGet, path, nil)
	harapKode(t, w, http.StatusOK, "anggota mengunduh")
	if w.Body.String() != isi {
		t.Errorf("isi berkas berubah: %d byte, harap %d byte", w.Body.Len(), len(isi))
	}
	jenis, param, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
	if err != nil || jenis != "attachment" || param["filename"] != nama {
		t.Errorf("Content-Disposition %q, harap attachment dengan nama %q", w.Header().Get("Content-Disposition"), nama)
	}
	for kunci, harap := range map[string]string{
		"Content-Type":           "application/pdf",
		"X-Content-Type-Options": "nosniff",
		"Cache-Control":          "private, no-store",
	} {
		if w.Header().Get(kunci) != harap {
			t.Errorf("%s = %q, harap %q", kunci, w.Header().Get(kunci), harap)
		}
	}

	harapKode(t, panggil(t, tokenUntuk(t, uji.User), http.MethodGet, path, nil), http.StatusForbidden, "bukan anggota mengunduh")
}

// Berkas yang hilang dari penyimpanan dibalas error, bukan unduhan kosong.
func TestUnduhLampiranYangBerkasnyaHilang(t *testing.T) {
	path, objek := unggahUntukDiunduh(t, "hilang.pdf", "%PDF-1.4\nuji")
	berkasS3.Range(func(k, _ any) bool {
		if strings.HasSuffix(k.(string), objek) {
			berkasS3.Delete(k)
		}
		return true
	})
	w := panggil(t, tokenUntuk(t, uji.A.Member), http.MethodGet, path, nil)
	harapKode(t, w, http.StatusNotFound, "berkas hilang")
	if w.Header().Get("Content-Disposition") != "" {
		t.Error("error ikut dikirim sebagai unduhan")
	}
}
