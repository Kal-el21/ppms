package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func catatTransaksi(t *testing.T, token string, p projectUji, kunci string, jumlah int) (int, uint64) {
	t.Helper()
	w := panggil(t, token, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/budget/%d/transactions", p.ID, p.BudgetID),
		map[string]any{"type": "EXPENSE", "amount": jumlah, "idempotency_key": kunci})
	var isi struct {
		Data struct {
			ID uint64 `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &isi)
	return w.Code, isi.Data.ID
}

func jumlahTransaksi(budgetID uint64) (n int64) {
	dbTes.Table("budget_transactions").Where("budget_id = ?", budgetID).Count(&n)
	return n
}

// Kunci yang sama di budget lain tidak boleh mengembalikan transaksi milik budget pertama.
func TestKunciTransaksiTidakTertukarAntarBudget(t *testing.T) {
	a, b := uji.A, uji.B
	kunci := uuid.NewString()
	sebelumA := jumlahTransaksi(a.BudgetID)
	sebelumB := jumlahTransaksi(b.BudgetID)

	kode, id := catatTransaksi(t, tokenUntuk(t, a.PM), a, kunci, 10)
	if kode != http.StatusCreated {
		t.Fatalf("transaksi pertama: status %d, harap 201", kode)
	}
	if kode, idUlang := catatTransaksi(t, tokenUntuk(t, a.PM), a, kunci, 10); kode != http.StatusCreated || idUlang != id {
		t.Errorf("kirim ulang: status %d id %d, harap 201 id %d", kode, idUlang, id)
	}
	if kode, idB := catatTransaksi(t, tokenUntuk(t, b.PM), b, kunci, 99); kode != http.StatusConflict || idB != 0 {
		t.Errorf("kunci milik budget lain: status %d id %d, harap 409 tanpa data", kode, idB)
	}
	if kode, _ := catatTransaksi(t, tokenUntuk(t, a.PM), a, "", 10); kode != http.StatusBadRequest {
		t.Errorf("tanpa kunci: status %d, harap 400", kode)
	}

	if n := jumlahTransaksi(a.BudgetID) - sebelumA; n != 1 {
		t.Errorf("budget A bertambah %d transaksi, harap 1", n)
	}
	if n := jumlahTransaksi(b.BudgetID) - sebelumB; n != 0 {
		t.Errorf("budget B bertambah %d transaksi, harap 0", n)
	}
}

// Klik ganda bisa tiba bersamaan: keduanya lolos pengecekan awal, lalu salah satu ditolak database.
func TestTransaksiBersamaanDenganKunciSama(t *testing.T) {
	kunci, token := uuid.NewString(), tokenUntuk(t, uji.Admin)
	sebelum := jumlahTransaksi(uji.A.BudgetID)
	const n = 3
	// Kunci tabel menahan INSERT tapi tidak SELECT, jadi semua request pasti lolos pengecekan awal dulu.
	kunciTabel := dbTes.Begin()
	defer kunciTabel.Rollback()
	if err := kunciTabel.Exec("LOCK TABLE budget_transactions IN EXCLUSIVE MODE").Error; err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	kode, id := make([]int, n), make([]uint64, n)
	for i := range n {
		wg.Go(func() { kode[i], id[i] = catatTransaksi(t, token, uji.A, kunci, 10) })
	}
	menunggu := 0
	for range 100 {
		dbTes.Raw("SELECT count(*) FROM pg_locks WHERE NOT granted AND relation = 'budget_transactions'::regclass").Scan(&menunggu)
		if menunggu == n {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	kunciTabel.Rollback()
	wg.Wait()
	if menunggu != n {
		t.Fatalf("hanya %d dari %d request yang sempat bertabrakan", menunggu, n)
	}
	for i := range n {
		if kode[i] != http.StatusCreated || id[i] != id[0] {
			t.Errorf("permintaan %d: status %d id %d, harap 201 id %d", i, kode[i], id[i], id[0])
		}
	}
	if m := jumlahTransaksi(uji.A.BudgetID) - sebelum; m != 1 {
		t.Errorf("tersimpan %d transaksi, harap 1", m)
	}
}
