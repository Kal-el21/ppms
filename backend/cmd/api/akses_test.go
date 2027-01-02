package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var perbarui = flag.Bool("update", false, "tulis ulang testdata/akses.golden dari perilaku sekarang")

const fileFoto = "testdata/akses.golden"

// Satu-satunya route yang boleh diakses tanpa login. Menambah isi daftar ini
// berarti membuka endpoint ke publik.
var routePublik = map[string]bool{
	"GET /health":                  true,
	"GET /ready":                   true,
	"GET /api/v1/branding":         true,
	"GET /api/v1/branding/logo":    true,
	"GET /api/v1/branding/icon":    true,
	"POST /api/v1/auth/login":      true,
	"POST /api/v1/auth/verify-otp": true,
	"POST /api/v1/auth/resend-otp": true,
	"POST /api/v1/auth/refresh":    true,
	"POST /api/v1/auth/logout":     true,
}

// ID yang tidak ada di data uji. Handler yang lolos pengaman hanya akan
// membalas 404, jadi tes ini tidak mengubah atau menghapus data uji.
const idTidakAda = "999999"

var polaParam = regexp.MustCompile(`:[A-Za-z]+`)

type routeUji struct {
	Method string
	Path   string
}

func (r routeUji) String() string { return r.Method + " " + r.Path }

// routeBerpengaman mengembalikan semua route terdaftar selain yang publik, terurut.
func routeBerpengaman() []routeUji {
	var daftar []routeUji
	for _, r := range routerTes.Routes() {
		ru := routeUji{r.Method, r.Path}
		if !routePublik[ru.String()] {
			daftar = append(daftar, ru)
		}
	}
	sort.Slice(daftar, func(i, j int) bool { return daftar[i].String() < daftar[j].String() })
	return daftar
}

// isiPath mengganti parameter path dengan nilai uji. :id di bawah /projects
// diisi project A supaya pemeriksaan keanggotaan project ikut berjalan.
func isiPath(path string) string {
	if strings.HasPrefix(path, "/api/v1/projects/:id") {
		path = strings.Replace(path, ":id", fmt.Sprint(uji.A.ID), 1)
	}
	return polaParam.ReplaceAllString(path, idTidakAda)
}

func ditolak(kode int) bool {
	return kode == http.StatusUnauthorized || kode == http.StatusForbidden
}

// TestRoutePublikTerdaftar memastikan daftar routePublik tidak berisi route
// yang sudah tidak ada, supaya daftar itu tetap mencerminkan router.
func TestRoutePublikTerdaftar(t *testing.T) {
	ada := map[string]bool{}
	for _, r := range routerTes.Routes() {
		ada[r.Method+" "+r.Path] = true
	}
	for r := range routePublik {
		if !ada[r] {
			t.Errorf("route publik %q tidak terdaftar di router; hapus dari routePublik", r)
		}
	}
}

// TestSemuaRouteButuhLogin memastikan setiap route selain routePublik menolak
// request tanpa token dengan 401. Route baru otomatis ikut teruji.
func TestSemuaRouteButuhLogin(t *testing.T) {
	for _, r := range routeBerpengaman() {
		w := panggil(t, "", r.Method, isiPath(r.Path), nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s tanpa login: status %d, harap 401", r, w.Code)
		}
	}
}

// TestFotoHakAkses mencatat peran mana yang lolos pengaman tiap route, lalu
// membandingkannya dengan testdata/akses.golden. Perubahan hak akses yang
// disengaja: jalankan dengan -update lalu commit file golden-nya, supaya
// perubahannya terlihat di diff PR.
//
// "Lolos" berarti status selain 401/403. Body request kosong dan ID tidak ada,
// jadi 400/404 tetap dihitung lolos: yang diuji pengamannya, bukan handler.
func TestFotoHakAkses(t *testing.T) {
	peran := []struct {
		nama string
		user userUji
	}{
		{"ADMIN", uji.Admin},
		{"USER", uji.User},
		{"VIEWER", uji.Viewer},
		{"PM", uji.A.PM},
		{"MEMBER", uji.A.Member},
	}
	token := map[string]string{}
	for _, p := range peran {
		token[p.nama] = tokenUntuk(t, p.user)
	}

	var baris []string
	for _, r := range routeBerpengaman() {
		var lolos []string
		for _, p := range peran {
			if w := panggil(t, token[p.nama], r.Method, isiPath(r.Path), nil); !ditolak(w.Code) {
				lolos = append(lolos, p.nama)
			}
			// DELETE /projects/:id menghapus project A beserta isinya; pulihkan
			// supaya pemanggilan berikutnya tetap memakai project yang aktif.
			for _, tabel := range []string{"milestones", "tasks", "budgets", "handovers"} {
				dbTes.Exec("UPDATE "+tabel+" SET deleted_at = NULL, deleted_by = NULL WHERE project_id = ?", uji.A.ID)
			}
			dbTes.Exec("UPDATE projects SET deleted_at = NULL, deleted_by = NULL WHERE id = ?", uji.A.ID)
			// POST /auth/revoke-sessions menaikkan versi token user uji; kembalikan supaya token tes tetap berlaku.
			dbTes.Exec("UPDATE users SET token_version = 0")
		}
		isi := "-"
		if len(lolos) > 0 {
			isi = strings.Join(lolos, " ")
		}
		baris = append(baris, r.String()+": "+isi)
	}

	kepala := "# Peran yang lolos pengaman tiap endpoint. Tanda - berarti tidak ada.\n" +
		"# PM dan MEMBER adalah anggota project A; USER bukan anggota project mana pun.\n" +
		"# Dibuat oleh: go test ./cmd/api -run TestFotoHakAkses -update\n"
	sekarang := kepala + strings.Join(baris, "\n") + "\n"

	if *perbarui {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fileFoto, []byte(sekarang), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	data, err := os.ReadFile(fileFoto)
	if err != nil {
		t.Fatalf("membaca %s: %v (buat dengan -update)", fileFoto, err)
	}
	lama := strings.ReplaceAll(string(data), "\r\n", "\n")
	if lama == sekarang {
		return
	}

	// Tampilkan hanya baris yang berbeda supaya mudah dibaca.
	petaLama := map[string]string{}
	for b := range strings.SplitSeq(lama, "\n") {
		if k, v, ok := strings.Cut(b, ": "); ok && !strings.HasPrefix(b, "#") {
			petaLama[k] = v
		}
	}
	for _, b := range baris {
		k, v, _ := strings.Cut(b, ": ")
		if vLama, ada := petaLama[k]; !ada {
			t.Errorf("route baru %s: %s", k, v)
		} else if vLama != v {
			t.Errorf("hak akses berubah %s: dulu %q, sekarang %q", k, vLama, v)
		}
		delete(petaLama, k)
	}
	for k := range petaLama {
		t.Errorf("route hilang: %s", k)
	}
	t.Log("kalau perubahan ini disengaja: go test ./cmd/api -run TestFotoHakAkses -update")
}

// TestHalamanBacaTanpaError500 membuka semua route GET dengan ID yang benar-benar ada.
// Foto hak akses menghitung 500 sebagai lolos, jadi query yang rusak untuk satu peran tidak terlihat di sana.
func TestHalamanBacaTanpaError500(t *testing.T) {
	a := uji.A
	id := strings.NewReplacer(
		"/projects/:id", fmt.Sprintf("/projects/%d", a.ID),
		":milestoneId", fmt.Sprint(a.MilestoneID),
		":taskId", fmt.Sprint(a.TaskID),
		":budgetId", fmt.Sprint(a.BudgetID),
		":handoverId", fmt.Sprint(a.HandoverID),
	)
	for nama, user := range map[string]userUji{"ADMIN": uji.Admin, "USER": uji.User, "VIEWER": uji.Viewer, "PM": a.PM, "MEMBER": a.Member} {
		token := tokenUntuk(t, user)
		for _, r := range routeBerpengaman() {
			if r.Method != http.MethodGet {
				continue
			}
			if w := panggil(t, token, r.Method, isiPath(id.Replace(r.Path)), nil); w.Code >= 500 {
				t.Errorf("%s sebagai %s: status %d; body: %s", r, nama, w.Code, w.Body.String())
			}
		}
	}
}
