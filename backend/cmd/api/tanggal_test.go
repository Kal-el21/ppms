package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestTanggalTerisiSaatDibuat: transaksi, anggota, dan assignee baru harus
// bertanggal saat dibuat, bukan nilai kosong 0001-01-01.
func TestTanggalTerisiSaatDibuat(t *testing.T) {
	a := uji.A
	dasar := fmt.Sprintf("/api/v1/projects/%d", a.ID)
	kasus := []struct {
		nama, path, kueri, hapus string
		induk                    uint64
		body                     map[string]any
		aktor                    userUji
	}{
		{
			nama:  "transaksi budget",
			induk: a.BudgetID,
			aktor: a.PM,
			path:  fmt.Sprintf("%s/budget/%d/transactions", dasar, a.BudgetID),
			body:  map[string]any{"type": "EXPENSE", "amount": 1000, "reason": "uji tanggal", "idempotency_key": uuid.NewString()},
			kueri: "SELECT transaction_date FROM budget_transactions WHERE budget_id = ? ORDER BY id DESC LIMIT 1",
			hapus: "DELETE FROM budget_transactions WHERE budget_id = ? AND reason = 'uji tanggal'",
		},
		{
			nama:  "anggota project",
			induk: a.ID,
			aktor: a.PM,
			path:  dasar + "/members",
			body:  map[string]any{"user_id": uji.User.ID, "project_role": "OBSERVER"},
			kueri: fmt.Sprintf("SELECT joined_at FROM project_members WHERE project_id = ? AND user_id = %d", uji.User.ID),
			hapus: fmt.Sprintf("DELETE FROM project_members WHERE project_id = ? AND user_id = %d", uji.User.ID),
		},
		{
			nama:  "assignee task",
			induk: a.TaskID,
			aktor: a.PM,
			path:  fmt.Sprintf("%s/tasks/%d/assignees", dasar, a.TaskID),
			body:  map[string]any{"user_ids": []uint64{a.Member.ID, a.PM.ID}},
			kueri: fmt.Sprintf("SELECT assigned_at FROM task_assignees WHERE task_id = ? AND user_id = %d", a.PM.ID),
			hapus: fmt.Sprintf("DELETE FROM task_assignees WHERE task_id = ? AND user_id = %d", a.PM.ID),
		},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			t.Cleanup(func() { dbTes.Exec(k.hapus, k.induk) })
			w := panggil(t, tokenUntuk(t, k.aktor), http.MethodPost, k.path, k.body)
			if w.Code != http.StatusOK && w.Code != http.StatusCreated {
				t.Fatalf("status %d; body: %s", w.Code, w.Body.String())
			}
			var tgl time.Time
			if err := dbTes.Raw(k.kueri, k.induk).Scan(&tgl).Error; err != nil {
				t.Fatal(err)
			}
			if time.Since(tgl) > time.Hour || time.Since(tgl) < -time.Hour {
				t.Errorf("tanggal tersimpan %v, harap sekitar sekarang", tgl)
			}
		})
	}
}
