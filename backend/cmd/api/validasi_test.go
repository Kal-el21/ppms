package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Aturan di tag `validate` milik DTO harus benar-benar dijalankan saat request dibaca.
func TestInputTidakValidDitolak(t *testing.T) {
	a := uji.A
	pm := tokenUntuk(t, a.PM)
	project := fmt.Sprintf("/api/v1/projects/%d", a.ID)
	transaksi := fmt.Sprintf("%s/budget/%d/transactions", project, a.BudgetID)

	kasus := []struct {
		nama  string
		url   string
		body  map[string]any
		tabel string
	}{
		{"milestone tanpa nama", project + "/milestones", map[string]any{"description": "x"}, "milestones"},
		{"nama milestone terlalu pendek", project + "/milestones", map[string]any{"name": "ab"}, "milestones"},
		{"prioritas task tidak dikenal", project + "/tasks", map[string]any{"title": "Task uji", "priority": "ASAL"}, "tasks"},
		{"EXPENSE nol", transaksi, map[string]any{"type": "EXPENSE", "amount": 0, "idempotency_key": uuid.NewString()}, "budget_transactions"},
		{"EXPENSE negatif", transaksi, map[string]any{"type": "EXPENSE", "amount": -5, "idempotency_key": uuid.NewString()}, "budget_transactions"},
		{"REFUND negatif", transaksi, map[string]any{"type": "REFUND", "amount": -5, "idempotency_key": uuid.NewString()}, "budget_transactions"},
		{"ADJUSTMENT nol", transaksi, map[string]any{"type": "ADJUSTMENT", "adjustment_type": "ERROR_CORRECTION", "reason": "uji", "amount": 0, "idempotency_key": uuid.NewString()}, "budget_transactions"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			var sebelum, sesudah int64
			dbTes.Table(k.tabel).Count(&sebelum)
			harapKode(t, panggil(t, pm, http.MethodPost, k.url, k.body), http.StatusBadRequest, k.nama)
			dbTes.Table(k.tabel).Count(&sesudah)
			if sesudah != sebelum {
				t.Fatalf("data tetap tersimpan di %s", k.tabel)
			}
		})
	}
}

// ADJUSTMENT boleh mengurangi pemakaian, untuk membetulkan pengeluaran yang tercatat terlalu besar.
func TestAdjustmentNegatifMengurangiPemakaian(t *testing.T) {
	a := uji.A
	url := fmt.Sprintf("/api/v1/projects/%d/budget/%d/transactions", a.ID, a.BudgetID)
	total := func() (n float64) {
		dbTes.Raw("SELECT COALESCE(SUM(amount), 0) FROM budget_transactions WHERE budget_id = ?", a.BudgetID).Scan(&n)
		return n
	}
	awal := total()
	for _, body := range []map[string]any{
		{"type": "EXPENSE", "amount": 15, "idempotency_key": uuid.NewString()},
		{"type": "ADJUSTMENT", "adjustment_type": "ERROR_CORRECTION", "reason": "salah ketik", "amount": -5, "idempotency_key": uuid.NewString()},
	} {
		harapKode(t, panggil(t, tokenUntuk(t, a.PM), http.MethodPost, url, body), http.StatusCreated, fmt.Sprint(body["type"]))
	}
	if selisih := total() - awal; selisih != 10 {
		t.Fatalf("pemakaian bertambah %v, harap 10", selisih)
	}
}

// Frontend menyusun pesan dari fields; tanpa itu pengguna tidak tahu isian mana yang salah.
func TestErrorValidasiMenyebutIsian(t *testing.T) {
	a := uji.A
	pm := tokenUntuk(t, a.PM)
	project := fmt.Sprintf("/api/v1/projects/%d", a.ID)
	transaksi := fmt.Sprintf("%s/budget/%d/transactions", project, a.BudgetID)

	kasus := []struct {
		nama, url string
		body      any
		harap     string
	}{
		{"nama kosong", project + "/milestones", map[string]any{"name": ""}, `"fields":[{"field":"name","rule":"required"}]`},
		{"nama pendek", project + "/milestones", map[string]any{"name": "ab"}, `"fields":[{"field":"name","rule":"min_length","param":"3"}]`},
		{"dua isian salah", project + "/tasks", map[string]any{"title": "ab", "priority": "ASAL"},
			`"fields":[{"field":"title","rule":"min_length","param":"3"},{"field":"priority","rule":"oneof","param":"LOW MEDIUM HIGH URGENT"}]`},
		{"jumlah nol", transaksi, map[string]any{"type": "EXPENSE", "amount": 0, "idempotency_key": uuid.NewString()}, `"fields":[{"field":"amount","rule":"nonzero"}]`},
		{"jumlah negatif", transaksi, map[string]any{"type": "EXPENSE", "amount": -1, "idempotency_key": uuid.NewString()}, `"fields":[{"field":"amount","rule":"gt","param":"0"}]`},
		{"adjustment tanpa alasan", transaksi, map[string]any{"type": "ADJUSTMENT", "adjustment_type": "ERROR_CORRECTION", "amount": -1, "idempotency_key": uuid.NewString()},
			`"fields":[{"field":"reason","rule":"required"}]`},
		{"bentuk JSON salah", project + "/milestones", map[string]any{"name": 5}, `"message":"invalid request body"`},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			w := panggil(t, pm, http.MethodPost, k.url, k.body)
			harapKode(t, w, http.StatusBadRequest, k.nama)
			if !strings.Contains(w.Body.String(), k.harap) {
				t.Fatalf("body %s, harap memuat %s", w.Body.String(), k.harap)
			}
		})
	}
}

// Tanpa fields, frontend menampilkan pesan "data sudah diubah orang lain" untuk semua CONFLICT.
func TestDataYangSudahAdaMenyebutIsian(t *testing.T) {
	admin, a := tokenUntuk(t, uji.Admin), uji.A
	divisi := map[string]any{"name": "Divisi " + uuid.NewString()}
	harapKode(t, panggil(t, admin, http.MethodPost, "/api/v1/divisions", divisi), http.StatusCreated, "divisi pertama")
	var email string
	dbTes.Raw("SELECT email FROM users WHERE id = ?", uji.Admin.ID).Scan(&email)

	for _, k := range []struct {
		nama, url, isian string
		body             map[string]any
	}{
		{"nama divisi", "/api/v1/divisions", "name", divisi},
		{"email user", "/api/v1/users", "email", map[string]any{"full_name": "Uji", "email": email, "password": passwordUji, "system_role": "USER"}},
		{"anggota project", fmt.Sprintf("/api/v1/projects/%d/members", a.ID), "user_id", map[string]any{"user_id": a.Member.ID, "project_role": "MEMBER"}},
		{"budget project", fmt.Sprintf("/api/v1/projects/%d/budget", a.ID), "budget", map[string]any{"allocated_budget": 100}},
	} {
		t.Run(k.nama, func(t *testing.T) {
			w := panggil(t, admin, http.MethodPost, k.url, k.body)
			harapKode(t, w, http.StatusConflict, k.nama)
			if harap := fmt.Sprintf(`"fields":[{"field":%q,"rule":"unique"}]`, k.isian); !strings.Contains(w.Body.String(), harap) {
				t.Fatalf("body %s, harap memuat %s", w.Body.String(), harap)
			}
		})
	}
}
