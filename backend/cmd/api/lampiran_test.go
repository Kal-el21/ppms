package main

import (
	"fmt"
	"net/http"
	"testing"

	milestoneentity "github.com/Kal-el21/backend/internal/domain/milestone/entity"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
)

// TestLampiranObjekTerhapusTidakTerjangkau: objek yang dihapus satu per satu
// di project yang masih aktif tidak boleh dibuka lampirannya.
func TestLampiranObjekTerhapusTidakTerjangkau(t *testing.T) {
	ms := milestoneentity.Milestone{ProjectID: uji.A.ID, Name: "M terhapus"}
	if err := dbTes.Create(&ms).Error; err != nil {
		t.Fatal(err)
	}
	tk := taskentity.Task{ProjectID: uji.A.ID, Title: "T terhapus", CreatedBy: uji.A.PM.ID}
	if err := dbTes.Create(&tk).Error; err != nil {
		t.Fatal(err)
	}
	for _, k := range []struct {
		tipe, tabel string
		id          uint64
	}{{"MILESTONE", "milestones", ms.ID}, {"TASK", "tasks", tk.ID}} {
		if err := dbTes.Exec("UPDATE "+k.tabel+" SET deleted_at = now() WHERE id = ?", k.id).Error; err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("/api/v1/attachments?entity_type=%s&entity_id=%d", k.tipe, k.id)
		for _, aktor := range []userUji{uji.A.PM, uji.Admin} {
			harapKode(t, panggil(t, tokenUntuk(t, aktor), http.MethodGet, path, nil), http.StatusNotFound, "lampiran "+k.tipe+" terhapus")
		}
	}
	// Kontrol: objek yang masih ada tetap bisa dibuka.
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodGet, fmt.Sprintf("/api/v1/attachments?entity_type=TASK&entity_id=%d", uji.A.TaskID), nil), http.StatusOK, "lampiran task aktif")
}
