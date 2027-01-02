package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	dashboardrepo "github.com/Kal-el21/backend/internal/domain/dashboard/repository"
	notificationrepo "github.com/Kal-el21/backend/internal/domain/notification/repository"
	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
	taskrepo "github.com/Kal-el21/backend/internal/domain/task/repository"
)

// Kedua zona ini paling jauh dari UTC, jadi pada jam berapa pun tes berjalan, tanggal di salah
// satunya berbeda dari tanggal UTC.
func TestHariIniMengikutiZonaPerusahaan(t *testing.T) {
	for _, zona := range []string{"Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		t.Run(zona, func(t *testing.T) {
			ubahPengaturan(t, "timezone", zona, http.StatusOK, "ganti zona")
			t.Cleanup(func() { dbTes.Exec("UPDATE app_settings SET timezone = 'Asia/Jakarta'") })
			lokasi, err := time.LoadLocation(zona)
			if err != nil {
				t.Fatal(err)
			}
			y, m, d := time.Now().In(lokasi).Date()
			hariIni := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
			kemarin := hariIni.AddDate(0, 0, -1)

			dashboard := dashboardrepo.NewDashboardRepository(dbTes)
			hitung := func() (task, project int64) {
				task, _ = dashboard.CountOverdueTasks(0, true)
				project, _ = dashboard.CountOverdueProjects(0, true)
				return task, project
			}
			taskAwal, projectAwal := hitung()

			projectKemarin := projectHealthUji(t, projectentity.ProjectActive, &kemarin)
			projectHariIni := projectHealthUji(t, projectentity.ProjectActive, &hariIni)
			milestone := milestoneUji(t, uji.A.ID, 90)
			buatTask := func(tenggat time.Time) uint64 {
				id := taskHealthUji(t, uji.A.ID, milestone, taskentity.StatusInProgress, 0)
				dbTes.Exec("UPDATE tasks SET due_date = ? WHERE id = ?", tenggat, id)
				t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", id) })
				return id
			}
			taskKemarin, taskHariIni := buatTask(kemarin), buatTask(hariIni)

			if task, project := hitung(); task != taskAwal+1 || project != projectAwal+1 {
				t.Errorf("dashboard: task terlambat bertambah %d, project %d; harap masing-masing 1", task-taskAwal, project-projectAwal)
			}

			ids := func(daftar []taskentity.Task, err error) (hasil []uint64) {
				if err != nil {
					t.Fatal(err)
				}
				for _, k := range daftar {
					hasil = append(hasil, k.ID)
				}
				return hasil
			}
			tugas := taskrepo.NewTaskRepository(dbTes)
			if terlambat := ids(tugas.FindOverdue()); !slices.Contains(terlambat, taskKemarin) || slices.Contains(terlambat, taskHariIni) {
				t.Error("pengingat terlambat tidak memakai tanggal perusahaan")
			}
			if segera := ids(tugas.FindDueSoon()); slices.Contains(segera, taskKemarin) || !slices.Contains(segera, taskHariIni) {
				t.Error("pengingat segera jatuh tempo tidak memakai tanggal perusahaan")
			}

			admin := tokenUntuk(t, uji.Admin)
			deadline := func(window string) string {
				w := panggil(t, admin, http.MethodGet, "/api/v1/projects/deadline?window="+window, nil)
				harapKode(t, w, http.StatusOK, "deadline "+window)
				return w.Body.String()
			}
			punya := func(isi string, id uint64) bool { return strings.Contains(isi, fmt.Sprintf(`"id":%d,`, id)) }
			if isi := deadline("overdue"); !punya(isi, projectKemarin) || punya(isi, projectHariIni) {
				t.Error("daftar deadline terlambat tidak memakai tanggal perusahaan")
			}
			if isi := deadline("30"); punya(isi, projectKemarin) || !punya(isi, projectHariIni) || !strings.Contains(isi, `"days_remaining":0`) {
				t.Error("daftar deadline 30 hari tidak memakai tanggal perusahaan")
			}

			for id, tenggat := range map[uint64]time.Time{projectKemarin: kemarin, projectHariIni: hariIni} {
				harapKode(t, panggil(t, admin, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d", id), map[string]any{"name": "Zona", "end_date": tenggat, "version": 1}), http.StatusOK, "ubah project")
				if merah := healthProject(id) == "RED"; merah != (id == projectKemarin) {
					t.Errorf("tenggat %s: health merah = %v", tenggat.Format(time.DateOnly), merah)
				}
			}

			// Notifikasi dari sebelum pergantian hari tidak dihitung sebagai hari ini.
			awalHari := time.Date(y, m, d, 0, 0, 0, 0, lokasi).UTC()
			catat := func(waktu time.Time, tipe string) bool {
				dbTes.Exec("INSERT INTO notifications (user_id, type, title, message, entity_type, entity_id, created_at) VALUES (?, ?, 'uji', 'uji', 'TASK', ?, ?)",
					uji.A.Member.ID, tipe, taskHariIni, waktu)
				ada, err := notificationrepo.NewNotificationRepository(dbTes).SentToday(uji.A.Member.ID, tipe, taskHariIni)
				if err != nil {
					t.Fatal(err)
				}
				return ada
			}
			if catat(awalHari.Add(-time.Minute), "UJI_KEMARIN") || !catat(awalHari.Add(time.Second), "UJI_HARI_INI") {
				t.Error("batas sekali sehari tidak memakai tanggal perusahaan")
			}
		})
	}
}

// Kolom waktu tidak menyimpan zona, jadi proses yang memakai zona lokal akan menyimpan jam yang salah.
func TestWaktuDisimpanDalamUTC(t *testing.T) {
	tx := dbTes.Begin()
	defer tx.Rollback()
	tx.Exec("UPDATE app_settings SET updated_at = ?", time.Now())
	var selisih float64
	if err := tx.Raw("SELECT extract(epoch FROM updated_at - (now() AT TIME ZONE 'UTC'))::float8 FROM app_settings").Scan(&selisih).Error; err != nil {
		t.Fatal(err)
	}
	if selisih < -60 || selisih > 60 {
		t.Fatalf("waktu tersimpan berselisih %.0f detik dari UTC", selisih)
	}
}
