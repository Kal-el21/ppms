package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	handoverentity "github.com/Kal-el21/backend/internal/domain/handover/entity"
	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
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

	t.Run("OBSERVER tidak bisa mengambil serah terima tanpa penerima", func(t *testing.T) {
		pengamat := projectentity.ProjectMember{ProjectID: uji.A.ID, UserID: uji.User.ID, ProjectRole: projectentity.RoleObserver, Status: projectentity.MemberActive}
		if err := dbTes.Create(&pengamat).Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { dbTes.Delete(&pengamat) })

		id := handoverBaru(t, nil)
		harapKode(t, panggil(t, tokenUntuk(t, uji.User), http.MethodPatch, path(id), versi), http.StatusForbidden, "OBSERVER ambil serah terima tanpa penerima")

		ditujukan := handoverBaru(t, &uji.User.ID)
		harapKode(t, panggil(t, tokenUntuk(t, uji.User), http.MethodPatch, path(ditujukan), versi), http.StatusOK, "OBSERVER konfirmasi serah terima untuknya")
	})

	t.Run("pengirim dan ADMIN bukan anggota tidak bisa mengambil serah terima tanpa penerima", func(t *testing.T) {
		id := handoverBaru(t, nil)
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPatch, path(id), versi), http.StatusForbidden, "pengirim konfirmasi sendiri")
		harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodPatch, path(handoverBaru(t, nil)), versi), http.StatusForbidden, "ADMIN bukan anggota mengambil")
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

// TestHandoverKeDiriSendiri: pengirim tidak boleh menjadi penerima, baik
// saat membuat maupun saat mengonfirmasi.
func TestHandoverKeDiriSendiri(t *testing.T) {
	buat := fmt.Sprintf("/api/v1/projects/%d/handovers", uji.A.ID)
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, buat, map[string]any{"receiver_id": uji.A.PM.ID, "description": "ke diri sendiri"}), http.StatusBadRequest, "buat serah terima ke diri sendiri")

	// Data lama yang terlanjur pengirim = penerima tetap tidak bisa dikonfirmasi.
	id := handoverBaru(t, &uji.A.PM.ID)
	konfirmasi := fmt.Sprintf("/api/v1/projects/%d/handovers/%d/received", uji.A.ID, id)
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPatch, konfirmasi, map[string]any{"version": 1}), http.StatusForbidden, "konfirmasi serah terima ke diri sendiri")
}

// Divisi pengirim diambil dari data pengirim, bukan dari isi request.
func TestDivisiPengirimHandoverDariDataPengirim(t *testing.T) {
	a := uji.A
	var divPengirim, divLain uint64
	dbTes.Raw("INSERT INTO divisions (name) VALUES ('divisi pengirim uji') RETURNING id").Scan(&divPengirim)
	dbTes.Raw("INSERT INTO divisions (name) VALUES ('divisi lain uji') RETURNING id").Scan(&divLain)
	if divPengirim == 0 || divLain == 0 {
		t.Fatal("gagal membuat divisi uji")
	}
	dbTes.Exec("UPDATE users SET division_id = ? WHERE id = ?", divPengirim, a.PM.ID)
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET division_id = NULL WHERE id = ?", a.PM.ID) })

	w := panggil(t, tokenUntuk(t, a.PM), http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/handovers", a.ID),
		map[string]any{"receiver_id": a.Member.ID, "description": "uji divisi pengirim", "sender_division_id": divLain})
	harapKode(t, w, http.StatusCreated, "membuat handover")

	var tersimpan *uint64
	dbTes.Raw("SELECT sender_division_id FROM handovers WHERE project_id = ? AND description = 'uji divisi pengirim'", a.ID).Scan(&tersimpan)
	if tersimpan == nil || *tersimpan != divPengirim {
		t.Fatalf("divisi pengirim salah, harap %d (divisi pengirim, bukan dari request)", divPengirim)
	}
}

// Serah terima tidak punya halaman sendiri, jadi notifikasinya membuka halaman project.
func TestNotifikasiHandoverMembukaProject(t *testing.T) {
	w := panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/handovers", uji.A.ID),
		map[string]any{"receiver_id": uji.A.Member.ID, "description": "Serah terima untuk notifikasi"})
	harapKode(t, w, http.StatusCreated, "buat serah terima")
	var isi struct {
		Data struct {
			ID uint64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.Member), http.MethodPatch, fmt.Sprintf("/api/v1/projects/%d/handovers/%d/received", uji.A.ID, isi.Data.ID), map[string]any{"version": 1}), http.StatusOK, "terima")

	var tautan []string
	for range 60 { // notifikasi dibuat di belakang layar
		tautan = nil
		dbTes.Table("notifications").Where("entity_type = 'HANDOVER' AND entity_id = ?", isi.Data.ID).Pluck("action_url", &tautan)
		if len(tautan) == 4 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	harap := fmt.Sprintf("/projects/%d", uji.A.ID)
	if len(tautan) != 4 {
		t.Errorf("%d notifikasi, harap 4", len(tautan))
	}
	for _, url := range tautan {
		if url != harap {
			t.Errorf("tautan %q, harap %q", url, harap)
		}
	}
}
