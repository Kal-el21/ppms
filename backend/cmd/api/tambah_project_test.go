package main

import (
	"net/http"
	"testing"
)

func TestTambahProjectDenganTanggal(t *testing.T) {
	token := tokenUntuk(t, uji.Admin)
	kirim := func(mulai, selesai any) int {
		return panggil(t, token, http.MethodPost, "/api/v1/admin/projects",
			map[string]any{"name": "Project bertanggal", "start_date": mulai, "end_date": selesai}).Code
	}
	for _, k := range []struct {
		nama           string
		mulai, selesai any
		harap          int
	}{
		{"urutan benar", "2026-01-15T00:00:00.000Z", "2026-02-15T00:00:00.000Z", http.StatusCreated},
		{"satu hari", "2026-01-15T00:00:00.000Z", "2026-01-15T00:00:00.000Z", http.StatusCreated},
		{"tanpa tanggal selesai", "2026-01-15T00:00:00.000Z", nil, http.StatusCreated},
		{"selesai sebelum mulai", "2026-02-15T00:00:00.000Z", "2026-01-15T00:00:00.000Z", http.StatusBadRequest},
	} {
		if kode := kirim(k.mulai, k.selesai); kode != k.harap {
			t.Errorf("%s: status %d, harap %d", k.nama, kode, k.harap)
		}
	}
}
