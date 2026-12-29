package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

// Grup tanpa hasil harus berupa array kosong, bukan null; kotak pencarian
// membaca jumlah hasil tiap grup.
func TestPencarianTanpaHasilTetapArray(t *testing.T) {
	w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/search?q=zzqxjkvw", nil)
	harapKode(t, w, http.StatusOK, "pencarian")
	var isi struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	for _, grup := range []string{"projects", "tasks", "requests"} {
		if string(isi.Data[grup]) != "[]" {
			t.Errorf("%s = %s, harap []", grup, isi.Data[grup])
		}
	}
}

// Alamat halaman task butuh ID project, jadi hasil pencarian task harus membawanya.
func TestPencarianTaskMembawaProject(t *testing.T) {
	var judul string
	if err := dbTes.Table("tasks").Where("id = ?", uji.B.TaskID).Pluck("title", &judul).Error; err != nil {
		t.Fatal(err)
	}
	w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/search?q="+url.QueryEscape(judul), nil)
	harapKode(t, w, http.StatusOK, "pencarian")
	var isi struct {
		Data struct {
			Tasks []struct {
				EntityID  uint64 `json:"entity_id"`
				ProjectID uint64 `json:"project_id"`
			} `json:"tasks"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &isi); err != nil {
		t.Fatal(err)
	}
	for _, h := range isi.Data.Tasks {
		if h.EntityID == uji.B.TaskID {
			if h.ProjectID != uji.B.ID {
				t.Errorf("project_id = %d, harap %d", h.ProjectID, uji.B.ID)
			}
			return
		}
	}
	t.Fatalf("task %q tidak ada di hasil pencarian: %s", judul, w.Body.String())
}
