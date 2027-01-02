package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
)

// tanpaDataBiaya menyembunyikan budget dan request yang ada selama satu tes.
func tanpaDataBiaya(t *testing.T) {
	t.Helper()
	const penanda = "2000-01-01"
	for _, tabel := range []string{"budgets", "project_requests"} {
		if err := dbTes.Exec("UPDATE " + tabel + " SET deleted_at = '" + penanda + "' WHERE deleted_at IS NULL").Error; err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			dbTes.Exec("UPDATE " + tabel + " SET deleted_at = NULL WHERE deleted_at = '" + penanda + "'")
		})
	}
}

func ubahPengaturan(t *testing.T, kolom, nilai string, harap int, label string) {
	t.Helper()
	harapKode(t, panggil(t, tokenUntuk(t, uji.Admin), http.MethodPut, "/api/v1/admin/branding", map[string]any{kolom: nilai}), harap, label)
}

func mataUangTerkunci(t *testing.T) bool {
	t.Helper()
	w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/admin/branding", nil)
	harapKode(t, w, http.StatusOK, "baca pengaturan sebagai admin")
	var isi struct {
		Data struct {
			Currency       string `json:"currency"`
			CurrencyLocked bool   `json:"currency_locked"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	if isi.Data.Currency == "" {
		t.Fatal("pengaturan admin tidak memuat mata uang")
	}
	return isi.Data.CurrencyLocked
}

// Angka tidak dikonversi, jadi mengganti mata uang setelah ada data biaya mengubah artinya.
func TestMataUangTerkunciSetelahAdaDataBiaya(t *testing.T) {
	tanpaDataBiaya(t)
	if mataUangTerkunci(t) {
		t.Fatal("mata uang terkunci tanpa data biaya")
	}
	ubahPengaturan(t, "currency", "SGD", http.StatusOK, "ganti tanpa data biaya")
	t.Cleanup(func() { dbTes.Exec("UPDATE app_settings SET currency = 'IDR'") })

	tanpaBiaya := requestentity.ProjectRequest{RequesterID: uji.User.ID, Title: "Tanpa estimasi", Status: requestentity.StatusDraft}
	if err := dbTes.Create(&tanpaBiaya).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("DELETE FROM project_requests WHERE id = ?", tanpaBiaya.ID) })
	if mataUangTerkunci(t) {
		t.Fatal("request tanpa estimasi biaya mengunci mata uang")
	}

	for label, sql := range map[string][2]string{
		"budget project":   {"UPDATE budgets SET deleted_at = NULL WHERE id = (SELECT min(id) FROM budgets)", "UPDATE budgets SET deleted_at = '2000-01-01' WHERE deleted_at IS NULL"},
		"estimasi request": {"UPDATE project_requests SET estimated_budget = 1000 WHERE title = 'Tanpa estimasi'", "UPDATE project_requests SET estimated_budget = 0 WHERE title = 'Tanpa estimasi'"},
		"riwayat revisi request": {`INSERT INTO project_request_revisions (project_request_id, revision_number, estimated_budget, revised_by)
			SELECT id, 1, 1000, requester_id FROM project_requests WHERE title = 'Tanpa estimasi'`, "DELETE FROM project_request_revisions WHERE project_request_id = (SELECT id FROM project_requests WHERE title = 'Tanpa estimasi')"},
		"pagu tahunan": {"INSERT INTO portfolio_budget_years (year, capex_ceiling, opex_ceiling, created_by) SELECT 2099, 1000, 0, min(id) FROM users", "DELETE FROM portfolio_budget_years WHERE year = 2099"},
	} {
		t.Run(label, func(t *testing.T) {
			if err := dbTes.Exec(sql[0]).Error; err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { dbTes.Exec(sql[1]) })
			if !mataUangTerkunci(t) {
				t.Error("mata uang tidak terkunci")
			}
			ubahPengaturan(t, "currency", "USD", http.StatusBadRequest, "ganti setelah ada data biaya")
			ubahPengaturan(t, "currency", "SGD", http.StatusOK, "mata uang yang sama")
			ubahPengaturan(t, "app_name", "PPMS", http.StatusOK, "pengaturan lain")
		})
	}
	if b := bacaBranding(t); b.Currency != "SGD" {
		t.Fatalf("mata uang menjadi %s, harap SGD", b.Currency)
	}
}

// Budget yang sedang disimpan bersamaan harus ikut dihitung, karena angkanya dimaksudkan dalam mata uang lama.
func TestGantiMataUangMenungguBudgetYangSedangDisimpan(t *testing.T) {
	tanpaDataBiaya(t)
	t.Cleanup(func() { dbTes.Exec("UPDATE app_settings SET currency = 'IDR'") })
	tx := dbTes.Begin()
	defer tx.Rollback()
	if err := tx.Exec("INSERT INTO portfolio_budget_years (year, capex_ceiling, opex_ceiling, created_by) SELECT 2098, 1000, 0, min(id) FROM users").Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("DELETE FROM portfolio_budget_years WHERE year = 2098") })

	token := tokenUntuk(t, uji.Admin)
	hasil := make(chan int, 1)
	go func() {
		hasil <- panggil(t, token, http.MethodPut, "/api/v1/admin/branding", map[string]any{"currency": "USD"}).Code
	}()
	time.Sleep(300 * time.Millisecond)
	if err := tx.Commit().Error; err != nil {
		t.Fatal(err)
	}
	if kode := <-hasil; kode != http.StatusBadRequest {
		t.Errorf("status %d, harap 400", kode)
	}
}

func TestFormatDanZonaWaktu(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE app_settings SET locale = 'id-ID', timezone = 'Asia/Jakarta'") })
	ubahPengaturan(t, "locale", "en-US", http.StatusOK, "format Amerika")
	ubahPengaturan(t, "timezone", "America/New_York", http.StatusOK, "zona New York")
	for _, salah := range [][2]string{
		{"currency", "RUPIAH"}, {"currency", "idr"}, {"currency", ""},
		{"locale", "fr-FR"}, {"locale", ""},
		{"timezone", "Jakarta"}, {"timezone", "Local"}, {"timezone", ""},
	} {
		ubahPengaturan(t, salah[0], salah[1], http.StatusBadRequest, salah[0]+"="+salah[1])
	}
	if b := bacaBranding(t); b.Locale != "en-US" || b.Timezone != "America/New_York" || b.Currency != "IDR" {
		t.Fatalf("pengaturan: %+v", b)
	}
}
