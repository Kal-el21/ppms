package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	milestoneentity "github.com/Kal-el21/backend/internal/domain/milestone/entity"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
)

func milestoneUji(t *testing.T, projectID uint64, urutan int) uint64 {
	t.Helper()
	m := milestoneentity.Milestone{ProjectID: projectID, Name: "Milestone " + t.Name(), OrderIndex: urutan, Status: milestoneentity.MilestonePlanned}
	if err := dbTes.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE milestones SET deleted_at = now() WHERE id = ?", m.ID) })
	return m.ID
}

// Task hanya boleh masuk ke milestone aktif milik project yang sama.
func TestTaskDitolakKalauMilestoneBukanMilikProject(t *testing.T) {
	a, token := uji.A, tokenUntuk(t, uji.A.PM)
	url := fmt.Sprintf("/api/v1/projects/%d/tasks", a.ID)
	isi := func(milestoneID uint64, versi int) map[string]any {
		return map[string]any{"title": "Task " + t.Name(), "priority": "LOW", "milestone_id": milestoneID, "version": versi}
	}
	hapus := func(id uint64) { dbTes.Exec("UPDATE milestones SET deleted_at = now() WHERE id = ?", id) }

	terhapus := milestoneUji(t, a.ID, 90)
	hapus(terhapus)
	harapKode(t, panggil(t, token, http.MethodPost, url, isi(uji.B.MilestoneID, 0)), http.StatusBadRequest, "buat dengan milestone project lain")
	harapKode(t, panggil(t, token, http.MethodPost, url, isi(terhapus, 0)), http.StatusBadRequest, "buat dengan milestone terhapus")

	milik := milestoneUji(t, a.ID, 91)
	w := panggil(t, token, http.MethodPost, url, isi(milik, 0))
	harapKode(t, w, http.StatusCreated, "buat dengan milestone sendiri")
	var baru struct {
		Data taskentity.Task `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &baru); err != nil || baru.Data.ID == 0 {
		t.Fatalf("respons task: %v %s", err, w.Body.String())
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", baru.Data.ID) })
	urlTask := fmt.Sprintf("%s/%d", url, baru.Data.ID)
	harapKode(t, panggil(t, token, http.MethodPut, urlTask, isi(uji.B.MilestoneID, 1)), http.StatusBadRequest, "pindah ke milestone project lain")

	// Task yang milestone-nya sudah dihapus tetap bisa diubah.
	hapus(milik)
	harapKode(t, panggil(t, token, http.MethodPut, urlTask, isi(milik, 1)), http.StatusOK, "ubah task dengan milestone lama yang terhapus")
}

// Mengubah urutan hanya berlaku di project itu, dan batal semua kalau ada milestone yang bukan miliknya.
func TestUrutanMilestoneHanyaDiProjectSendiri(t *testing.T) {
	a, token := uji.A, tokenUntuk(t, uji.A.PM)
	url := fmt.Sprintf("/api/v1/projects/%d/milestones/reorder", a.ID)
	satu, dua, asing := milestoneUji(t, a.ID, 70), milestoneUji(t, a.ID, 71), milestoneUji(t, uji.B.ID, 72)
	harapUrutan := func(label string, id uint64, harap int) {
		t.Helper()
		var urutan int
		dbTes.Table("milestones").Select("order_index").Where("id = ?", id).Scan(&urutan)
		if urutan != harap {
			t.Errorf("%s: urutan %d, harap %d", label, urutan, harap)
		}
	}

	harapKode(t, panggil(t, token, http.MethodPatch, url, map[string]any{"ordered_ids": []uint64{dua, asing, satu}}), http.StatusNotFound, "urutan memuat milestone project lain")
	harapUrutan("milestone project lain", asing, 72)
	harapUrutan("milestone sendiri saat ditolak", dua, 71)

	harapKode(t, panggil(t, token, http.MethodPatch, url, map[string]any{"ordered_ids": []uint64{dua, satu}}), http.StatusOK, "urutan milestone sendiri")
	harapUrutan("dua", dua, 0)
	harapUrutan("satu", satu, 1)
}
