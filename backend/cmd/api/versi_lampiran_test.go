package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// Tanda awal berkas Office lama (.doc, .xls, .ppt, .msi semuanya sama).
const officeLama = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1isi uji"

func TestBerkasOfficeLama(t *testing.T) {
	for _, k := range []struct {
		nama, isi, jenis string
		kode             int
	}{
		{"surat.doc", officeLama, "application/msword", http.StatusCreated},
		{"ANGGARAN.XLS", officeLama, "application/vnd.ms-excel", http.StatusCreated},
		{"pemasang.msi", officeLama, "", http.StatusBadRequest},
		{"tanpa-ekstensi", officeLama, "", http.StatusBadRequest},
		{"program.doc", "MZ\x90\x00\x03\x00\x00\x00", "", http.StatusBadRequest},
	} {
		w := unggahBerkas(t, uji.A.Member, "PROJECT", uji.A.ID, k.nama, k.isi)
		harapKode(t, w, k.kode, k.nama)
		if k.jenis != "" {
			harapIsi(t, w, k.kode, `"mime_type":"`+k.jenis+`"`, k.nama)
		}
	}
}

// Versi yang dihapus tidak tampil di riwayat, tapi nomornya tidak dipakai ulang.
func TestVersiTerhapusTidakTampil(t *testing.T) {
	token := tokenUntuk(t, uji.A.Member)
	unggahVersi := func() (id uint64, versi int) {
		w := unggahBerkas(t, uji.A.Member, "PROJECT", uji.A.ID, "versi.pdf", "%PDF-1.4\nuji")
		harapKode(t, w, http.StatusCreated, "unggah")
		var h struct {
			Data struct {
				ID      uint64 `json:"id"`
				Version int    `json:"version"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &h); err != nil {
			t.Fatal(err)
		}
		return h.Data.ID, h.Data.Version
	}

	unggahVersi()
	idDua, _ := unggahVersi()
	harapKode(t, panggil(t, token, http.MethodDelete, fmt.Sprintf("/api/v1/attachments/%d", idDua), nil), http.StatusOK, "hapus versi 2")
	idTiga, versi := unggahVersi()
	if versi != 3 {
		t.Errorf("nomor versi baru %d, harap 3", versi)
	}

	w := panggil(t, token, http.MethodGet, fmt.Sprintf("/api/v1/attachments/%d/versions", idTiga), nil)
	harapKode(t, w, http.StatusOK, "riwayat")
	var h struct {
		Data []struct {
			Version int `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Data) != 2 || h.Data[0].Version != 3 || h.Data[1].Version != 1 {
		t.Errorf("riwayat versi %+v, harap 3 dan 1", h.Data)
	}
}
