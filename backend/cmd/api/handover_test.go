package main

import (
	"fmt"
	"net/http"
	"testing"

	handoverentity "github.com/Kal-el21/backend/internal/domain/handover/entity"
)

// handoverBaru membuat serah terima PENDING di project A dari PM ke penerima.
func handoverBaru(t *testing.T, penerima *uint64) uint64 {
	t.Helper()
	ho := handoverentity.Handover{ProjectID: uji.A.ID, SenderID: uji.A.PM.ID, ReceiverID: penerima, Description: "uji konfirmasi"}
	if err := dbTes.Create(&ho).Error; err != nil {
		t.Fatal(err)
	}
	return ho.ID
}

// TestKonfirmasiHandoverHanyaOlehPenerima: serah terima yang punya penerima
// hanya boleh dikonfirmasi penerimanya, dan penerimanya tidak boleh tertimpa.
func TestKonfirmasiHandoverHanyaOlehPenerima(t *testing.T) {
	path := func(id uint64) string {
		return fmt.Sprintf("/api/v1/projects/%d/handovers/%d/received", uji.A.ID, id)
	}
	versi := map[string]any{"version": 1}

	t.Run("bukan penerima ditolak", func(t *testing.T) {
		id := handoverBaru(t, &uji.A.Member.ID)
		sebelum := fotoBaris(t, "handovers", id)
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPatch, path(id), versi), http.StatusForbidden, "PM konfirmasi serah terima untuk MEMBER")
		if fotoBaris(t, "handovers", id) != sebelum {
			t.Errorf("serah terima berubah padahal ditolak")
		}
	})

	t.Run("penerima berhasil", func(t *testing.T) {
		id := handoverBaru(t, &uji.A.Member.ID)
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.Member), http.MethodPatch, path(id), versi), http.StatusOK, "MEMBER konfirmasi serah terimanya")
	})

	t.Run("tanpa penerima, anggota menjadi penerima", func(t *testing.T) {
		id := handoverBaru(t, nil)
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.Member), http.MethodPatch, path(id), versi), http.StatusOK, "konfirmasi serah terima tanpa penerima")
		var penerima *uint64
		dbTes.Table("handovers").Select("receiver_id").Where("id = ?", id).Scan(&penerima)
		if penerima == nil || *penerima != uji.A.Member.ID {
			t.Errorf("penerima %v, harap %d", penerima, uji.A.Member.ID)
		}
	})
}

// TestPenerimaHandoverHarusAnggota: serah terima tidak boleh dikirim ke user
// di luar project.
func TestPenerimaHandoverHarusAnggota(t *testing.T) {
	path := fmt.Sprintf("/api/v1/projects/%d/handovers", uji.A.ID)
	sebelum := hitungBaris(t, "handovers", "project_id", uji.A.ID)
	for _, k := range []struct {
		nama     string
		penerima uint64
	}{
		{"user bukan anggota", uji.User.ID},
		{"anggota project B", uji.B.Member.ID},
	} {
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, path, map[string]any{"receiver_id": k.penerima, "description": "salah alamat"}), http.StatusBadRequest, k.nama)
	}
	if sesudah := hitungBaris(t, "handovers", "project_id", uji.A.ID); sesudah != sebelum {
		t.Errorf("serah terima tetap tersimpan: %s menjadi %s", sebelum, sesudah)
	}
}
