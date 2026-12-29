package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

// Assignee ditambah dan dilepas tanpa mengganggu yang tidak disebut, dan hanya PM/MEMBER aktif yang bisa ditambahkan.
func TestAssigneeTaskDiubah(t *testing.T) {
	a := uji.A
	pm := tokenUntuk(t, a.PM)
	_, baru := userBaru(t, "assignee-baru", userentity.RoleUser)
	_, pengamat := userBaru(t, "assignee-observer", userentity.RoleUser)
	_, luar := userBaru(t, "assignee-luar", userentity.RoleUser)
	for id, role := range map[uint64]string{baru.ID: "MEMBER", pengamat.ID: "OBSERVER"} {
		if kode, isi := tambahAnggota(t, a.PM, a.ID, id, role); kode != http.StatusCreated {
			t.Fatalf("tambah anggota = %d; body: %s", kode, isi)
		}
	}

	tasks := fmt.Sprintf("/api/v1/projects/%d/tasks", a.ID)
	w := panggil(t, pm, http.MethodPost, tasks, map[string]any{"title": "Task assignee", "priority": "LOW"})
	harapKode(t, w, http.StatusCreated, "buat task")
	var task struct {
		Data struct {
			ID          uint64   `json:"id"`
			AssigneeIDs []uint64 `json:"assignee_ids"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("%s/%d", tasks, task.Data.ID)

	keluarkanBaru := func() {
		if err := dbTes.Exec("UPDATE project_members SET status = 'REMOVED' WHERE project_id = ? AND user_id = ?", a.ID, baru.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range []struct {
		nama    string
		sebelum func()
		tambah  []uint64
		lepas   []uint64
		kode    int
		hasil   []uint64
	}{
		{"dua anggota", nil, []uint64{a.Member.ID, baru.ID}, nil, http.StatusOK, []uint64{a.Member.ID, baru.ID}},
		{"sudah ditugaskan", nil, []uint64{a.Member.ID, baru.ID, baru.ID}, nil, http.StatusOK, []uint64{a.Member.ID, baru.ID}},
		{"satu dilepas", nil, nil, []uint64{a.Member.ID}, http.StatusOK, []uint64{baru.ID}},
		{"bukan anggota", nil, []uint64{luar.ID}, []uint64{baru.ID}, http.StatusBadRequest, []uint64{baru.ID}},
		{"observer", nil, []uint64{pengamat.ID}, nil, http.StatusBadRequest, []uint64{baru.ID}},
		{"assignee lama yang sudah keluar tidak menghalangi", keluarkanBaru, []uint64{a.Member.ID}, nil, http.StatusOK, []uint64{a.Member.ID, baru.ID}},
		{"dikosongkan", nil, nil, []uint64{a.Member.ID, baru.ID}, http.StatusOK, []uint64{}},
	} {
		t.Run(k.nama, func(t *testing.T) {
			if k.sebelum != nil {
				k.sebelum()
			}
			harapKode(t, panggil(t, pm, http.MethodPost, url+"/assignees", map[string]any{"user_ids": k.tambah, "remove_user_ids": k.lepas}), k.kode, "simpan assignee")
			w := panggil(t, pm, http.MethodGet, url, nil)
			harapKode(t, w, http.StatusOK, "detail task")
			if err := json.Unmarshal(w.Body.Bytes(), &task); err != nil {
				t.Fatal(err)
			}
			slices.Sort(task.Data.AssigneeIDs)
			if !slices.Equal(task.Data.AssigneeIDs, k.hasil) {
				t.Fatalf("assignee = %v, harap %v", task.Data.AssigneeIDs, k.hasil)
			}
		})
	}
	harapKode(t, panggil(t, pm, http.MethodPost, url+"/assignees", map[string]any{}), http.StatusBadRequest, "tanpa user_ids")
}

func TestDetailRequestMembawaNamaPengaju(t *testing.T) {
	id := requestUji(t, requestentity.StatusDraft)
	w := panggil(t, tokenUntuk(t, uji.User), http.MethodGet, fmt.Sprintf("/api/v1/project-requests/%d", id), nil)
	harapKode(t, w, http.StatusOK, "detail request")
	var isi struct {
		Data struct {
			RequesterName string `json:"requester_name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	var nama string
	dbTes.Raw("SELECT full_name FROM users WHERE id = ?", uji.User.ID).Scan(&nama)
	if nama == "" || isi.Data.RequesterName != nama {
		t.Fatalf("requester_name = %q, harap %q", isi.Data.RequesterName, nama)
	}
}
