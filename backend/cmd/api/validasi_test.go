package main

import (
	"fmt"
	"net/http"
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
