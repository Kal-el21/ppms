package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
)

func versiRequest(id uint64) (versi int) {
	dbTes.Table("project_requests").Select("version").Where("id = ?", id).Scan(&versi)
	return versi
}

func jumlahRevisi(id uint64) (n int64) {
	dbTes.Table("project_request_revisions").Where("project_request_id = ?", id).Count(&n)
	return n
}

func revisi(t *testing.T, id uint64, versi int, judul, mulai, selesai string) *httptest.ResponseRecorder {
	return panggil(t, tokenUntuk(t, uji.User), http.MethodPost, fmt.Sprintf("/api/v1/project-requests/%d/revise", id),
		map[string]any{"title": judul, "version": versi, "revision_reason": "alasan revisi",
			"proposed_start_date": mulai + "T00:00:00Z", "proposed_end_date": selesai + "T00:00:00Z"})
}

func TestRevisiGagalTidakMasukRiwayat(t *testing.T) {
	id := requestUji(t, requestentity.StatusRevisionRequested)
	harapKode(t, revisi(t, id, versiRequest(id), "Tanggal terbalik", "2027-02-10", "2027-01-10"), 400, "tanggal terbalik")
	if n := jumlahRevisi(id); n != 0 {
		t.Errorf("revisi yang ditolak tercatat %d kali di riwayat", n)
	}
	harapKode(t, revisi(t, id, versiRequest(id), "Tanggal benar", "2027-01-10", "2027-02-10"), 200, "tanggal benar")
	if n := jumlahRevisi(id); n != 1 {
		t.Errorf("riwayat berisi %d revisi, seharusnya 1", n)
	}
}

func TestRevisiDariHalamanLamaDitolak(t *testing.T) {
	id := requestUji(t, requestentity.StatusRevisionRequested)
	lama := versiRequest(id)
	harapKode(t, revisi(t, id, lama, "Revisi pertama", "2027-01-10", "2027-02-10"), 200, "revisi pertama")
	// Admin meminta revisi lagi, sementara form lama masih terbuka di tab lain.
	dbTes.Exec("UPDATE project_requests SET status = 'REVISION_REQUESTED', version = version + 1 WHERE id = ?", id)

	harapKode(t, revisi(t, id, lama, "Isi form lama", "2027-01-10", "2027-02-10"), 409, "form lama")
	harapKode(t, revisi(t, id, 0, "Tanpa versi", "2027-01-10", "2027-02-10"), 400, "tanpa versi")
	var judul string
	dbTes.Table("project_requests").Select("title").Where("id = ?", id).Scan(&judul)
	if judul != "Revisi pertama" || jumlahRevisi(id) != 1 {
		t.Errorf("isi tertimpa form lama: judul=%q, riwayat=%d", judul, jumlahRevisi(id))
	}
}

func TestRevisiBersamaanHanyaSatuYangTersimpan(t *testing.T) {
	for range 5 {
		id := requestUji(t, requestentity.StatusRevisionRequested)
		versi, kode := versiRequest(id), make([]int, 2)
		var wg sync.WaitGroup
		for i := range kode {
			wg.Go(func() {
				kode[i] = revisi(t, id, versi, fmt.Sprintf("Revisi bersamaan %d", i), "2027-01-10", "2027-02-10").Code
			})
		}
		wg.Wait()
		if kode[0]+kode[1] != 200+409 || jumlahRevisi(id) != 1 {
			t.Errorf("kode %v, riwayat %d; seharusnya satu 200, satu 409, dan satu riwayat", kode, jumlahRevisi(id))
		}
	}
}

// Admin yang masih melihat isi lama tidak bisa memutuskan request yang sudah direvisi.
func TestKeputusanDariHalamanLamaDitolak(t *testing.T) {
	id := requestUji(t, requestentity.StatusRevisionRequested)
	lama := versiRequest(id)
	harapKode(t, revisi(t, id, lama, "Isi setelah revisi", "2027-01-10", "2027-02-10"), 200, "revisi")

	putuskan := func(versi int, aksi string) *httptest.ResponseRecorder {
		return panggil(t, tokenUntuk(t, uji.Admin), http.MethodPost, fmt.Sprintf("/api/v1/project-requests/%d/review", id),
			map[string]any{"action": aksi, "version": versi, "project_manager_id": uji.A.PM.ID})
	}
	for _, aksi := range []string{"APPROVED", "REJECTED", "REQUEST_REVISION"} {
		harapKode(t, putuskan(lama, aksi), 409, aksi+" dari halaman lama")
		harapKode(t, putuskan(0, aksi), 400, aksi+" tanpa versi")
	}
	if s := statusRequest(id); s != "REVISED" {
		t.Errorf("status request %s, harap tetap REVISED", s)
	}
	harapKode(t, putuskan(versiRequest(id), "APPROVED"), 200, "setujui isi terbaru")
}
