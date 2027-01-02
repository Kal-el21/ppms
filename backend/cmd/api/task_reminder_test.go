package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	notificationrepo "github.com/Kal-el21/backend/internal/domain/notification/repository"
	notificationservice "github.com/Kal-el21/backend/internal/domain/notification/service"
	taskentity "github.com/Kal-el21/backend/internal/domain/task/entity"
	taskrepo "github.com/Kal-el21/backend/internal/domain/task/repository"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
)

type tanpaEmail struct{}

func (tanpaEmail) SendNotification(string, string, string) error { return nil }

func jumlahNotifikasi(tipe string, taskID uint64) (n int64) {
	dbTes.Table("notifications").Where("type = ? AND entity_id = ? AND user_id = ?", tipe, taskID, uji.A.Member.ID).Count(&n)
	return n
}

// Pengingat dikirim sekali sehari per task. Batasnya dibaca dari database, jadi service yang
// baru dibuat (server restart) tidak mengirim ulang.
func TestPengingatTaskSekaliSehari(t *testing.T) {
	buat := func(selisihHari int) uint64 {
		id := taskHealthUji(t, uji.A.ID, milestoneUji(t, uji.A.ID, 96), taskentity.StatusInProgress, 0)
		dbTes.Exec("UPDATE tasks SET due_date = company_today() + ?::int WHERE id = ?", selisihHari, id)
		dbTes.Create(&taskentity.TaskAssignee{TaskID: id, UserID: uji.A.Member.ID, AssignedBy: uji.Admin.ID})
		t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", id) })
		return id
	}
	kemarin, hariIni, besok, lusa := buat(-1), buat(0), buat(1), buat(2)

	jalankan := func() {
		t.Helper()
		notif := notificationservice.NewNotificationService(notificationrepo.NewNotificationRepository(dbTes),
			notificationrepo.NewPreferenceRepository(dbTes), tanpaEmail{}, userrepo.NewUserRepository(dbTes), merekUji{}, "")
		if err := sendTaskReminders(taskrepo.NewTaskRepository(dbTes), taskrepo.NewAssigneeRepository(dbTes), notif); err != nil {
			t.Fatal(err)
		}
	}
	harap := func(label string, id uint64, terlambat, segera int64) {
		t.Helper()
		if a, b := jumlahNotifikasi("TASK_OVERDUE", id), jumlahNotifikasi("TASK_DUE_SOON", id); a != terlambat || b != segera {
			t.Errorf("%s: %d terlambat dan %d segera, harap %d dan %d", label, a, b, terlambat, segera)
		}
	}

	jalankan()
	jalankan()
	harap("tenggat kemarin", kemarin, 1, 0)
	harap("tenggat hari ini", hariIni, 0, 1)
	harap("tenggat besok", besok, 0, 1)
	harap("tenggat lusa", lusa, 0, 0)

	dbTes.Exec("UPDATE notifications SET created_at = created_at - interval '1 day' WHERE entity_id = ? AND type = 'TASK_OVERDUE'", kemarin)
	jalankan()
	harap("tenggat kemarin, hari berikutnya", kemarin, 2, 0)
}

func TestNotifikasiPenugasanMembukaHalamanTask(t *testing.T) {
	id := taskHealthUji(t, uji.A.ID, milestoneUji(t, uji.A.ID, 97), taskentity.StatusTodo, 0)
	t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", id) })
	alamat := fmt.Sprintf("/projects/%d/tasks/%d", uji.A.ID, id)
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, "/api/v1"+alamat+"/assignees",
		map[string]any{"user_ids": []uint64{uji.A.Member.ID}}), http.StatusOK, "tugaskan member")

	var url string
	for range 60 { // notifikasi dibuat di belakang layar
		dbTes.Table("notifications").Select("action_url").Where("type = 'TASK_ASSIGNED' AND entity_id = ?", id).Scan(&url)
		if url != "" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if url != alamat {
		t.Errorf("tautan %q, harap %q", url, alamat)
	}
}
