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
