package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/auth/jwt"
	"github.com/Kal-el21/backend/internal/shared/cookie"
	"github.com/google/uuid"
)

// bugDiketahui melewati tes untuk bug yang sudah tercatat tapi belum
// diperbaiki. Set TES_BUG=1 untuk tetap menjalankannya. Setelah bug
// diperbaiki, buktikan dengan TES_BUG=1 lalu hapus panggilannya.
func bugDiketahui(t testing.TB, ringkas string) {
	t.Helper()
	if os.Getenv("TES_BUG") == "" {
		t.Skip("BUG DIKETAHUI: " + ringkas)
	}
}

// fotoBaris mengembalikan isi satu baris tabel sebagai JSON, untuk
// memastikan request yang ditolak tidak mengubah data.
func fotoBaris(t testing.TB, tabel string, id uint64) string {
	t.Helper()
	var baris map[string]any
	if err := dbTes.Table(tabel).Where("id = ?", id).Take(&baris).Error; err != nil {
		t.Fatalf("membaca %s id %d: %v", tabel, id, err)
	}
	b, _ := json.Marshal(baris)
	return string(b)
}

func hitungBaris(t testing.TB, tabel, kolom string, nilai uint64) string {
	t.Helper()
	var n int64
	if err := dbTes.Table(tabel).Where(kolom+" = ?", nilai).Count(&n).Error; err != nil {
		t.Fatalf("menghitung %s: %v", tabel, err)
	}
	return fmt.Sprint(n)
}

// TestObjekProjectLainTidakBisaDiakses: anggota project A memanggil route di
// bawah /projects/A tapi dengan ID objek milik project B. Harus 404, dan data
// project B tidak boleh berubah.
func TestObjekProjectLainTidakBisaDiakses(t *testing.T) {
	a, b := uji.A, uji.B
	dasar := fmt.Sprintf("/api/v1/projects/%d", a.ID)

	type kasus struct {
		nama   string
		aktor  userUji
		method string
		path   string
		body   any
		data   func(t testing.TB) string // keadaan data B yang tidak boleh berubah; nil untuk GET
	}
	milestoneB := func(t testing.TB) string { return fotoBaris(t, "milestones", b.MilestoneID) }
	taskB := func(t testing.TB) string { return fotoBaris(t, "tasks", b.TaskID) }
	budgetB := func(t testing.TB) string { return fotoBaris(t, "budgets", b.BudgetID) }
	handoverB := func(t testing.TB) string { return fotoBaris(t, "handovers", b.HandoverID) }
	var anggotaB uint64
	if err := dbTes.Table("project_members").Select("id").Where("project_id = ? AND user_id = ?", b.ID, b.Member.ID).Scan(&anggotaB).Error; err != nil || anggotaB == 0 {
		t.Fatalf("anggota project B tidak ditemukan: %v", err)
	}
	anggotaBData := func(t testing.TB) string { return fotoBaris(t, "project_members", anggotaB) }

	daftar := []kasus{
		// Baca
		{"PM baca task B", a.PM, http.MethodGet,
			fmt.Sprintf("%s/tasks/%d", dasar, b.TaskID), nil, nil},
		{"MEMBER baca komentar task B", a.Member, http.MethodGet,
			fmt.Sprintf("%s/tasks/%d/comments", dasar, b.TaskID), nil, nil},
		{"MEMBER baca transaksi budget B", a.Member, http.MethodGet,
			fmt.Sprintf("%s/budget/%d/transactions", dasar, b.BudgetID), nil, nil},

		// Ubah
		{"PM ubah milestone B", a.PM, http.MethodPut,
			fmt.Sprintf("%s/milestones/%d", dasar, b.MilestoneID),
			map[string]any{"name": "Diubah dari A", "version": 1}, milestoneB},
		{"PM ubah status milestone B", a.PM, http.MethodPatch,
			fmt.Sprintf("%s/milestones/%d/status", dasar, b.MilestoneID),
			map[string]any{"status": "CANCELLED", "version": 1}, milestoneB},
		{"PM ubah task B", a.PM, http.MethodPut,
			fmt.Sprintf("%s/tasks/%d", dasar, b.TaskID),
			map[string]any{"title": "Diubah dari A", "priority": "LOW", "version": 1}, taskB},
		{"MEMBER ubah status task B", a.Member, http.MethodPatch,
			fmt.Sprintf("%s/tasks/%d/status", dasar, b.TaskID),
			map[string]any{"status": "IN_PROGRESS", "version": 1}, taskB},
		{"MEMBER ubah progress task B", a.Member, http.MethodPatch,
			fmt.Sprintf("%s/tasks/%d/progress", dasar, b.TaskID),
			map[string]any{"progress": 50, "version": 1}, taskB},
		{"PM assign user ke task B", a.PM, http.MethodPost,
			fmt.Sprintf("%s/tasks/%d/assignees", dasar, b.TaskID),
			map[string]any{"user_ids": []uint64{a.Member.ID}},
			func(t testing.TB) string { return hitungBaris(t, "task_assignees", "task_id", b.TaskID) }},
		{"MEMBER komentar di task B", a.Member, http.MethodPost,
			fmt.Sprintf("%s/tasks/%d/comments", dasar, b.TaskID),
			map[string]any{"comment": "komentar dari A"},
			func(t testing.TB) string { return hitungBaris(t, "task_comments", "task_id", b.TaskID) }},
		{"PM ubah budget B", a.PM, http.MethodPut,
			fmt.Sprintf("%s/budget/%d", dasar, b.BudgetID),
			map[string]any{"allocated_budget": 1, "version": 1}, budgetB},
		{"PM buat transaksi di budget B", a.PM, http.MethodPost,
			fmt.Sprintf("%s/budget/%d/transactions", dasar, b.BudgetID),
			map[string]any{"type": "EXPENSE", "amount": 1000, "description": "dari A", "idempotency_key": uuid.NewString()},
			func(t testing.TB) string { return hitungBaris(t, "budget_transactions", "budget_id", b.BudgetID) }},
		{"MEMBER terima handover B", a.Member, http.MethodPatch,
			fmt.Sprintf("%s/handovers/%d/received", dasar, b.HandoverID),
			map[string]any{"version": 1}, handoverB},
		{"PM kembalikan handover B", a.PM, http.MethodPatch,
			fmt.Sprintf("%s/handovers/%d/returned", dasar, b.HandoverID),
			map[string]any{"reason": "dikembalikan dari A", "version": 1}, handoverB},
		{"PM ubah peran anggota B", a.PM, http.MethodPatch,
			fmt.Sprintf("%s/members/%d/role", dasar, anggotaB),
			map[string]any{"project_role": "OBSERVER"}, anggotaBData},

		// Hapus, paling akhir supaya kasus lain tetap punya objek B.
		{"PM hapus task B", a.PM, http.MethodDelete,
			fmt.Sprintf("%s/tasks/%d", dasar, b.TaskID), nil, taskB},
		{"PM hapus milestone B", a.PM, http.MethodDelete,
			fmt.Sprintf("%s/milestones/%d", dasar, b.MilestoneID), nil, milestoneB},
		{"PM keluarkan anggota B", a.PM, http.MethodDelete,
			fmt.Sprintf("%s/members/%d", dasar, anggotaB), nil, anggotaBData},
	}

	for _, k := range daftar {
		t.Run(k.nama, func(t *testing.T) {
			var sebelum string
			if k.data != nil {
				sebelum = k.data(t)
			}
			w := panggil(t, tokenUntuk(t, k.aktor), k.method, k.path, k.body)
			harapKode(t, w, http.StatusNotFound, k.nama)
			if k.data != nil {
				if sesudah := k.data(t); sesudah != sebelum {
					t.Errorf("%s: data project B berubah\nsebelum: %s\nsesudah: %s", k.nama, sebelum, sesudah)
				}
			}
		})
	}
}

// TestObjekProjectSendiriTetapBisaDiakses menjadi kontrol untuk tes di atas:
// pemeriksaan kepemilikan tidak boleh ikut menolak objek project sendiri.
func TestObjekProjectSendiriTetapBisaDiakses(t *testing.T) {
	a := uji.A
	dasar := fmt.Sprintf("/api/v1/projects/%d", a.ID)
	for _, k := range []struct {
		nama  string
		aktor userUji
		path  string
	}{
		{"PM baca task A", a.PM, fmt.Sprintf("%s/tasks/%d", dasar, a.TaskID)},
		{"MEMBER baca komentar task A", a.Member, fmt.Sprintf("%s/tasks/%d/comments", dasar, a.TaskID)},
		{"MEMBER baca transaksi budget A", a.Member, fmt.Sprintf("%s/budget/%d/transactions", dasar, a.BudgetID)},
	} {
		harapKode(t, panggil(t, tokenUntuk(t, k.aktor), http.MethodGet, k.path, nil), http.StatusOK, k.nama)
	}
}

// TestTanpaTokenDibalas401: token hilang atau kedaluwarsa harus 401, karena
// frontend hanya mencoba refresh token saat menerima 401.
func TestTanpaTokenDibalas401(t *testing.T) {
	t.Run("tanpa token", func(t *testing.T) {
		harapKode(t, panggil(t, "", http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "tanpa token")
	})
	t.Run("token kedaluwarsa", func(t *testing.T) {
		kedaluwarsa, err := jwt.GenerateAccessToken(uji.Admin.ID, string(uji.Admin.Peran), nil, 0, cfgTes.JWTAccessSecret, -1)
		if err != nil {
			t.Fatal(err)
		}
		harapKode(t, panggil(t, kedaluwarsa, http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "token kedaluwarsa")
	})
}

// TestObjekTerhapusProjectLainTetapDitolak: objek project B yang sudah
// di-soft-delete tetap tidak boleh disentuh lewat project A.
func TestObjekTerhapusProjectLainTetapDitolak(t *testing.T) {
	if err := dbTes.Exec("UPDATE tasks SET deleted_at = now() WHERE id = ?", uji.B.TaskID).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE tasks SET deleted_at = NULL WHERE id = ?", uji.B.TaskID) })
	sebelum := hitungBaris(t, "task_comments", "task_id", uji.B.TaskID)
	path := fmt.Sprintf("/api/v1/projects/%d/tasks/%d/comments", uji.A.ID, uji.B.TaskID)
	harapKode(t, panggil(t, tokenUntuk(t, uji.A.PM), http.MethodPost, path, map[string]any{"comment": "titip"}), http.StatusNotFound, "komentar di task B yang terhapus")
	if sesudah := hitungBaris(t, "task_comments", "task_id", uji.B.TaskID); sesudah != sebelum {
		t.Errorf("komentar task B berubah dari %s menjadi %s", sebelum, sesudah)
	}
}

// TestCSRFGagalDibalas403: sesi masih sah, jadi CSRF yang tidak cocok tetap
// 403 supaya frontend tidak mencoba refresh token.
func TestCSRFGagalDibalas403(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/revoke-sessions", nil)
	req.Header.Set("Authorization", "Bearer "+tokenUntuk(t, uji.Admin))
	req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
	req.Header.Set("X-CSRF-Token", "salah")
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	harapKode(t, w, http.StatusForbidden, "csrf tidak cocok")
}

// TestPMMembuatHandover: PM membuat serah terima untuk anggota project-nya.
func TestPMMembuatHandover(t *testing.T) {
	a := uji.A
	w := panggil(t, tokenUntuk(t, a.PM), http.MethodPost,
		fmt.Sprintf("/api/v1/projects/%d/handovers", a.ID),
		map[string]any{"receiver_id": a.Member.ID, "description": "serah terima uji"})
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Errorf("membuat handover: status %d, harap 201; body: %s", w.Code, w.Body.String())
	}
}
