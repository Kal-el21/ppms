package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	projectentity "github.com/Kal-el21/backend/internal/domain/project/entity"
	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
)

func requestUji(t *testing.T, status requestentity.RequestStatus) uint64 {
	t.Helper()
	r := requestentity.ProjectRequest{RequesterID: uji.User.ID, Title: "Request " + t.Name(), Status: status}
	if err := dbTes.Create(&r).Error; err != nil {
		t.Fatal(err)
	}
	return r.ID
}

func setujui(t *testing.T, token string, id uint64) *httptest.ResponseRecorder {
	return panggil(t, token, http.MethodPost, fmt.Sprintf("/api/v1/project-requests/%d/review", id),
		map[string]any{"action": "APPROVED", "version": versiRequest(id), "project_manager_id": uji.A.PM.ID})
}

func statusRequest(id uint64) (status string) {
	dbTes.Table("project_requests").Select("status").Where("id = ?", id).Scan(&status)
	return status
}

// tungguTertahan menunggu sampai n koneksi tertahan kunci database.
func tungguTertahan(n int) (menunggu int) {
	for range 100 {
		dbTes.Raw("SELECT count(DISTINCT pid) FROM pg_locks WHERE NOT granted").Scan(&menunggu)
		if menunggu >= n {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return menunggu
}

// Kalau project gagal dibuat, persetujuannya ikut batal dan request bisa disetujui lagi.
func TestApprovalBatalKalauProjectGagalDibuat(t *testing.T) {
	id, token := requestUji(t, requestentity.StatusUnderReview), tokenUntuk(t, uji.Admin)

	var tahun int
	dbTes.Raw("SELECT extract(year FROM company_today())::int").Scan(&tahun)
	prefix := fmt.Sprintf("PRJ-%d-", tahun)
	var terakhir int
	dbTes.Raw("SELECT COALESCE(MAX(substring(project_code from 10)::int), 0) FROM projects WHERE project_code LIKE ?", prefix+"%").Scan(&terakhir)

	// Kode berikutnya sudah dipakai transaksi lain yang belum selesai, jadi baru bentrok saat disimpan.
	lain := dbTes.Begin()
	defer lain.Rollback()
	if err := lain.Create(&projectentity.Project{
		ProjectCode: fmt.Sprintf("%s%04d", prefix, terakhir+1), Name: "Penghalang",
		Status: projectentity.ProjectPlanned, CreatedBy: uji.Admin.ID,
	}).Error; err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var w *httptest.ResponseRecorder
	wg.Go(func() { w = setujui(t, token, id) })
	menunggu := tungguTertahan(1)
	lain.Commit()
	wg.Wait()
	if menunggu < 1 {
		t.Fatalf("approval tidak sempat bertabrakan")
	}
	if w.Code < 400 {
		t.Fatalf("approval: status %d, harap gagal", w.Code)
	}

	if s := statusRequest(id); s != "UNDER_REVIEW" {
		t.Errorf("status request %s, harap UNDER_REVIEW", s)
	}
	var riwayat int64
	dbTes.Table("project_request_approvals").Where("project_request_id = ?", id).Count(&riwayat)
	if riwayat != 0 {
		t.Errorf("tersimpan %d riwayat approval, harap 0", riwayat)
	}

	harapKode(t, setujui(t, token, id), http.StatusOK, "setujui ulang")
	var project int64
	dbTes.Table("projects").Where("project_request_id = ?", id).Count(&project)
	if project != 1 {
		t.Errorf("terbentuk %d project, harap 1", project)
	}
}

// Project yang dibuat bersamaan, lewat approval maupun langsung, mendapat kode yang berbeda.
func TestProjectBersamaanMendapatKodeBerbeda(t *testing.T) {
	token := tokenUntuk(t, uji.Admin)
	aksi := []func() *httptest.ResponseRecorder{
		func() *httptest.ResponseRecorder {
			return panggil(t, token, http.MethodPost, "/api/v1/admin/projects", map[string]any{"name": "Project langsung"})
		},
	}
	for range 2 {
		id := requestUji(t, requestentity.StatusUnderReview)
		aksi = append(aksi, func() *httptest.ResponseRecorder { return setujui(t, token, id) })
	}

	// Kunci tabel menahan INSERT tapi tidak SELECT.
	kunci := dbTes.Begin()
	defer kunci.Rollback()
	if err := kunci.Exec("LOCK TABLE projects IN EXCLUSIVE MODE").Error; err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	hasil := make([]*httptest.ResponseRecorder, len(aksi))
	for i, f := range aksi {
		wg.Go(func() { hasil[i] = f() })
	}
	menunggu := tungguTertahan(len(aksi))
	kunci.Rollback()
	wg.Wait()
	if menunggu < len(aksi) { // proses latar tes lain bisa ikut terhitung
		t.Fatalf("hanya %d dari %d permintaan yang sempat bertabrakan", menunggu, len(aksi))
	}
	for i, w := range hasil {
		if w.Code >= 300 {
			t.Errorf("permintaan %d: status %d, harap berhasil: %s", i, w.Code, w.Body.String())
		}
	}
}

// Submit disimpan sekali jalan: kalau gagal, request tetap DRAFT dan bisa dikirim ulang.
func TestSubmitGagalTidakMembuatRequestMacet(t *testing.T) {
	id, token := requestUji(t, requestentity.StatusDraft), tokenUntuk(t, uji.User)
	url := fmt.Sprintf("/api/v1/project-requests/%d/submit", id)

	hapus := func() {
		dbTes.Exec("DROP TRIGGER IF EXISTS tolak_review ON project_requests")
		dbTes.Exec("DROP FUNCTION IF EXISTS tolak_review()")
	}
	t.Cleanup(hapus)
	for _, sql := range []string{
		`CREATE FUNCTION tolak_review() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'gangguan uji'; END $$`,
		`CREATE TRIGGER tolak_review BEFORE UPDATE ON project_requests FOR EACH ROW WHEN (NEW.status = 'UNDER_REVIEW') EXECUTE FUNCTION tolak_review()`,
	} {
		if err := dbTes.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	harapKode(t, panggil(t, token, http.MethodPost, url, nil), http.StatusInternalServerError, "submit saat database menolak")
	if s := statusRequest(id); s != "DRAFT" {
		t.Errorf("status request %s, harap DRAFT", s)
	}

	hapus()
	w := panggil(t, token, http.MethodPost, url, nil)
	harapKode(t, w, http.StatusOK, "submit ulang")
	var isi struct {
		Data struct {
			Status      string     `json:"status"`
			SubmittedAt *time.Time `json:"submitted_at"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &isi)
	if isi.Data.Status != "UNDER_REVIEW" || isi.Data.SubmittedAt == nil {
		t.Errorf("hasil submit %+v, harap UNDER_REVIEW dengan waktu kirim", isi.Data)
	}
}
