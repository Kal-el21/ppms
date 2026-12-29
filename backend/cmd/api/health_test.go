package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
	projectrepository "github.com/Kal-el21/backend/internal/domain/project/repository"
	projectservice "github.com/Kal-el21/backend/internal/domain/project/service"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
)

func projectHealthUji(t *testing.T, status projectentity.ProjectStatus, selesai *time.Time) uint64 {
	t.Helper()
	p := projectentity.Project{ProjectCode: fmt.Sprintf("UJI-H-%d", time.Now().UnixNano()), Name: "Health " + t.Name(),
		Status: status, EndDate: selesai, CreatedBy: uji.Admin.ID}
	if err := dbTes.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	dbTes.Exec("UPDATE projects SET health = 'GREEN' WHERE id = ?", p.ID)
	t.Cleanup(func() { dbTes.Exec("UPDATE projects SET deleted_at = now() WHERE id = ?", p.ID) })
	return p.ID
}

func taskHealthUji(t *testing.T, projectID, milestoneID uint64, status taskentity.TaskStatus, progress int) uint64 {
	t.Helper()
	k := taskentity.Task{ProjectID: projectID, MilestoneID: &milestoneID, Title: "Task " + t.Name(), Priority: taskentity.PriorityLow,
		Status: status, Progress: progress, CreatedBy: uji.Admin.ID}
	if err := dbTes.Create(&k).Error; err != nil {
		t.Fatal(err)
	}
	return k.ID
}

func healthProject(id uint64) (health string) {
	dbTes.Table("projects").Select("health").Where("id = ?", id).Scan(&health)
	return health
}

func TestTaskSelesaiMengisiProgressDanTanggal(t *testing.T) {
	token := tokenUntuk(t, uji.Admin)
	id := taskHealthUji(t, uji.A.ID, milestoneUji(t, uji.A.ID, 95), taskentity.StatusInProgress, 40)
	t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", id) })
	url := fmt.Sprintf("/api/v1/projects/%d/tasks/%d", uji.A.ID, id)

	harapKode(t, panggil(t, token, http.MethodPatch, url+"/status", map[string]any{"status": "DONE", "version": 1}), http.StatusOK, "selesaikan task")
	harapKode(t, panggil(t, token, http.MethodPatch, url+"/progress", map[string]any{"progress": 40, "version": 2}), http.StatusBadRequest, "turunkan progress task selesai")

	var task taskentity.Task
	dbTes.First(&task, id)
	if task.Progress != 100 || task.CompletedAt == nil {
		t.Errorf("progress %d, tanggal selesai %v; harap 100 dan terisi", task.Progress, task.CompletedAt)
	}
}

// Setiap langkah menggeser progress project melewati batas 30%, jadi health harus ikut berubah.
func TestHealthDihitungUlangSaatTaskAtauMilestoneBerubah(t *testing.T) {
	token := tokenUntuk(t, uji.Admin)
	p := projectHealthUji(t, projectentity.ProjectActive, nil)
	m := milestoneUji(t, p, 0)
	url := fmt.Sprintf("/api/v1/projects/%d", p)

	langkah := func(nama, method, path string, isi any, kode int, harap string) {
		t.Helper()
		harapKode(t, panggil(t, token, method, url+path, isi), kode, nama)
		// Langsung dicek tanpa menunggu: halaman project memuat ulang health begitu respons tiba.
		if h := healthProject(p); h != harap {
			t.Errorf("%s: health %s, harap %s", nama, h, harap)
			dbTes.Exec("UPDATE projects SET health = ? WHERE id = ?", harap, p) // langkah berikutnya tetap teruji
		}
	}
	aktif := func() uint64 { return taskHealthUji(t, p, m, taskentity.StatusInProgress, 0) }

	satu := aktif()
	langkah("buat task", http.MethodPost, "/tasks", map[string]any{"title": "Task baru", "priority": "LOW", "milestone_id": m}, http.StatusCreated, "YELLOW")
	langkah("task selesai", http.MethodPatch, fmt.Sprintf("/tasks/%d/status", satu), map[string]any{"status": "DONE", "version": 1}, http.StatusOK, "GREEN") // 100/2

	aktif()
	batal := aktif()
	langkah("ubah nama task", http.MethodPut, fmt.Sprintf("/tasks/%d", batal), map[string]any{"title": "Task ganti nama", "priority": "LOW", "milestone_id": m, "version": 1}, http.StatusOK, "YELLOW") // 100/4
	langkah("task dibatalkan", http.MethodPatch, fmt.Sprintf("/tasks/%d/status", batal), map[string]any{"status": "CANCELLED", "version": 2}, http.StatusOK, "GREEN")                                   // 100/3

	hapus := aktif()
	dbTes.Exec("UPDATE projects SET health = 'YELLOW' WHERE id = ?", p) // 100/4
	langkah("task dihapus", http.MethodDelete, fmt.Sprintf("/tasks/%d", hapus), nil, http.StatusOK, "GREEN")

	langkah("buat milestone", http.MethodPost, "/milestones", map[string]any{"name": "Milestone kosong"}, http.StatusCreated, "YELLOW") // (33+0)/2
	var kosong uint64
	dbTes.Table("milestones").Select("max(id)").Where("project_id = ?", p).Scan(&kosong)
	langkah("milestone dihapus", http.MethodDelete, fmt.Sprintf("/milestones/%d", kosong), nil, http.StatusOK, "GREEN")
}

// Lewat tenggat terjadi tanpa ada yang mengubah data, jadi health dihitung ulang berkala.
func TestHealthBerkalaMenandaiProjectLewatTenggat(t *testing.T) {
	kemarin := time.Now().AddDate(0, 0, -2)
	aktif := projectHealthUji(t, projectentity.ProjectActive, &kemarin)
	selesai := projectHealthUji(t, projectentity.ProjectCompleted, &kemarin)
	var sebelum, sesudah time.Time
	waktu := func(v *time.Time) { dbTes.Table("projects").Select("updated_at").Where("id = ?", selesai).Scan(v) }
	waktu(&sebelum)

	svc := projectservice.NewProjectService(projectrepository.NewProjectRepository(dbTes), tanpaProgress{}, nil)
	if err := svc.RecalculateRunningHealth(); err != nil {
		t.Fatal(err)
	}
	if h := healthProject(aktif); h != "RED" {
		t.Errorf("project lewat tenggat: health %s, harap RED", h)
	}
	waktu(&sesudah)
	if h := healthProject(selesai); h != "GREEN" || !sebelum.Equal(sesudah) {
		t.Errorf("project selesai ikut berubah: health %s, updated_at %v -> %v", h, sebelum, sesudah)
	}
}

type tanpaProgress struct{}

func (tanpaProgress) GetAverageProgressByProject(uint64) (float64, error) { return 0, nil }

// progressBerubah meniru perubahan lain yang tersimpan tepat setelah progress pertama dibaca.
type progressBerubah struct{ dibaca int }

func (p *progressBerubah) GetAverageProgressByProject(uint64) (float64, error) {
	p.dibaca++
	if p.dibaca == 1 {
		return 0, nil
	}
	return 100, nil
}

func TestHealthTidakTertimpaHitunganLama(t *testing.T) {
	id := projectHealthUji(t, projectentity.ProjectActive, nil)
	svc := projectservice.NewProjectService(projectrepository.NewProjectRepository(dbTes), &progressBerubah{}, nil)
	if err := svc.RecalculateHealth(id); err != nil {
		t.Fatal(err)
	}
	if h := healthProject(id); h != "GREEN" {
		t.Errorf("health %s, harap GREEN", h)
	}
}
