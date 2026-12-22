package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	budgetentity "github.com/Kal-el21/backend/internal/domain/budget/entity"
	handoverentity "github.com/Kal-el21/backend/internal/domain/handover/entity"
	milestoneentity "github.com/Kal-el21/backend/internal/domain/milestone/entity"
	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
)

// projectSekaliPakai membuat project dengan PM A sebagai PM, khusus untuk tes
// yang menghapusnya, supaya project A dan B tetap utuh.
func projectSekaliPakai(t *testing.T, kode string) uint64 {
	t.Helper()
	proj := projectentity.Project{ProjectCode: "HAPUS-" + kode, Name: "Hapus " + kode, Status: projectentity.ProjectActive, CreatedBy: uji.Admin.ID}
	if err := dbTes.Create(&proj).Error; err != nil {
		t.Fatal(err)
	}
	pm := projectentity.ProjectMember{ProjectID: proj.ID, UserID: uji.A.PM.ID, ProjectRole: projectentity.RoleProjectManager, Status: projectentity.MemberActive}
	if err := dbTes.Create(&pm).Error; err != nil {
		t.Fatal(err)
	}
	return proj.ID
}

// TestHapusProject: hanya ADMIN yang boleh menghapus project, penghapusannya
// soft delete, dan project yang sudah dihapus tidak bisa dibuka lagi.
func TestHapusProject(t *testing.T) {
	t.Run("PM ditolak", func(t *testing.T) {
		id := projectSekaliPakai(t, "PM")
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodDelete, fmt.Sprintf("/api/v1/projects/%d", id), nil), http.StatusForbidden, "PM hapus project")
		if n := hitungBaris(t, "projects", "id", id); n != "1" {
			t.Fatalf("project hilang setelah ditolak")
		}
		var terhapus int64
		dbTes.Table("projects").Where("id = ? AND deleted_at IS NOT NULL", id).Count(&terhapus)
		if terhapus != 0 {
			t.Errorf("project ter-soft-delete padahal PM ditolak")
		}
	})

	t.Run("ADMIN berhasil, lalu project tidak bisa dibuka", func(t *testing.T) {
		id := projectSekaliPakai(t, "ADMIN")
		path := fmt.Sprintf("/api/v1/projects/%d", id)
		harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodDelete, path, nil), http.StatusOK, "ADMIN hapus project")

		var deletedBy *uint64
		if err := dbTes.Table("projects").Select("deleted_by").Where("id = ? AND deleted_at IS NOT NULL", id).Scan(&deletedBy).Error; err != nil || deletedBy == nil || *deletedBy != uji.Admin.ID {
			t.Fatalf("project tidak ter-soft-delete oleh admin (deleted_by=%v, err=%v)", deletedBy, err)
		}
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodGet, path, nil), http.StatusNotFound, "PM buka project terhapus")
		harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodGet, path+"/members", nil), http.StatusNotFound, "PM buka anggota project terhapus")
		harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodDelete, path, nil), http.StatusNotFound, "hapus ulang")
	})
}

// TestIsiProjectTerhapusTidakTerjangkau: task di project yang sudah dihapus
// tidak boleh muncul lewat jalur di luar /projects/:id (lampiran, pencarian).
func TestIsiProjectTerhapusTidakTerjangkau(t *testing.T) {
	id := projectSekaliPakai(t, "ISI")
	tk := taskentity.Task{ProjectID: id, Title: "Zebrapelangi terhapus", CreatedBy: uji.A.PM.ID}
	if err := dbTes.Create(&tk).Error; err != nil {
		t.Fatal(err)
	}
	if err := dbTes.Exec("UPDATE projects SET deleted_at = now() WHERE id = ?", id).Error; err != nil {
		t.Fatal(err)
	}

	lampiran := fmt.Sprintf("/api/v1/attachments?entity_type=TASK&entity_id=%d", tk.ID)
	for _, aktor := range []userUji{uji.A.PM, uji.Admin} {
		harapKode(t, panggil(t, tokenUntuk(t, aktor), http.MethodGet, lampiran, nil), http.StatusNotFound, "lampiran task di project terhapus")
	}

	w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/search?q=Zebrapelangi", nil)
	harapKode(t, w, http.StatusOK, "cari task")
	if strings.Contains(w.Body.String(), "Zebrapelangi") {
		t.Errorf("task di project terhapus muncul di pencarian: %s", w.Body.String())
	}
}

// TestHapusProjectIkutMenghapusIsinya: milestone, task, budget, dan handover
// ikut di-soft-delete, jadi dashboard tidak lagi menghitungnya.
func TestHapusProjectIkutMenghapusIsinya(t *testing.T) {
	id := projectSekaliPakai(t, "ISI2")
	isi := []any{
		&milestoneentity.Milestone{ProjectID: id, Name: "M isi"},
		&taskentity.Task{ProjectID: id, Title: "T isi", CreatedBy: uji.A.PM.ID},
		&budgetentity.Budget{ProjectID: id, BudgetName: "B isi", AllocatedBudget: 1000, CreatedBy: uji.A.PM.ID},
		&handoverentity.Handover{ProjectID: id, SenderID: uji.A.PM.ID, Description: "H isi"},
	}
	for _, o := range isi {
		if err := dbTes.Create(o).Error; err != nil {
			t.Fatal(err)
		}
	}

	totalTask := func() float64 {
		w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/dashboard", nil)
		harapKode(t, w, http.StatusOK, "dashboard")
		var r struct {
			Data struct {
				TotalTasks float64 `json:"total_tasks"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		return r.Data.TotalTasks
	}
	sebelum := totalTask()

	harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodDelete, fmt.Sprintf("/api/v1/projects/%d", id), nil), http.StatusOK, "hapus project")

	for _, tabel := range []string{"milestones", "tasks", "budgets", "handovers"} {
		var aktif int64
		dbTes.Table(tabel).Where("project_id = ? AND (deleted_at IS NULL OR deleted_by IS DISTINCT FROM ?)", id, uji.Admin.ID).Count(&aktif)
		if aktif != 0 {
			t.Errorf("%s: %d baris tidak ikut terhapus oleh admin", tabel, aktif)
		}
	}
	if sesudah := totalTask(); sesudah != sebelum-1 {
		t.Errorf("total task dashboard %v, harap %v", sesudah, sebelum-1)
	}
}
