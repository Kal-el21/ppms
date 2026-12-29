package main

import (
	"encoding/json"
	"net/http"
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
