package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// Detail task harus membawa assignee_ids; halaman detail task membacanya.
func TestDetailTaskMembawaAssignee(t *testing.T) {
	a := uji.A
	w := panggil(t, tokenUntuk(t, a.PM), http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/tasks/%d", a.ID, a.TaskID), nil)
	harapKode(t, w, http.StatusOK, "detail task")
	var isi struct {
		Data struct {
			AssigneeIDs []uint64 `json:"assignee_ids"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	if len(isi.Data.AssigneeIDs) != 1 || isi.Data.AssigneeIDs[0] != a.Member.ID {
		t.Fatalf("assignee_ids = %v, harap [%d]; body: %s", isi.Data.AssigneeIDs, a.Member.ID, w.Body.String())
	}
}

// Daftar komentar harus membawa nama penulisnya; halaman detail task menampilkannya.
func TestKomentarTaskMembawaNamaPenulis(t *testing.T) {
	a := uji.A
	url := fmt.Sprintf("/api/v1/projects/%d/tasks/%d/comments", a.ID, a.TaskID)
	harapKode(t, panggil(t, tokenUntuk(t, a.PM), http.MethodPost, url, map[string]string{"comment": "uji nama penulis"}), http.StatusCreated, "tambah komentar")

	w := panggil(t, tokenUntuk(t, a.PM), http.MethodGet, url, nil)
	harapKode(t, w, http.StatusOK, "daftar komentar")
	var isi struct {
		Data []struct {
			UserID   uint64 `json:"user_id"`
			UserName string `json:"user_name"`
			Comment  string `json:"comment"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	var nama string
	dbTes.Raw("SELECT full_name FROM users WHERE id = ?", a.PM.ID).Scan(&nama)
	for _, k := range isi.Data {
		if k.Comment == "uji nama penulis" {
			if k.UserID != a.PM.ID || nama == "" || k.UserName != nama {
				t.Fatalf("penulis komentar = %d %q, harap %d %q", k.UserID, k.UserName, a.PM.ID, nama)
			}
			return
		}
	}
	t.Fatalf("komentar tidak ditemukan; body: %s", w.Body.String())
}
