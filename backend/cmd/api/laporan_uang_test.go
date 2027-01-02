package main

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// pakaiPengaturan mengganti pengaturan langsung di database, karena lewat API mata uang bisa terkunci.
func pakaiPengaturan(t *testing.T, mataUang, format, zona string) {
	t.Helper()
	ganti := func(m, f, z string) error {
		return dbTes.Exec("UPDATE app_settings SET currency = ?, locale = ?, timezone = ?", m, f, z).Error
	}
	if err := ganti(mataUang, format, zona); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ganti("IDR", "id-ID", "Asia/Jakarta") })
}

func laporan(t *testing.T, jenis, format string) []byte {
	t.Helper()
	w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/reports/generate", uji.A.ID),
		map[string]any{"type": jenis, "format": format})
	harapKode(t, w, http.StatusOK, "laporan "+jenis+" "+format)
	return w.Body.Bytes()
}

// teksPDF membuka isi halaman PDF yang dikompres. Teksnya UTF-16, jadi byte nol dibuang supaya huruf biasa bisa dicari.
func teksPDF(t *testing.T, pdf []byte) string {
	t.Helper()
	var teks strings.Builder
	for _, m := range regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`).FindAllSubmatch(pdf, -1) {
		if r, err := zlib.NewReader(bytes.NewReader(m[1])); err == nil {
			io.Copy(&teks, r)
		}
	}
	return strings.ReplaceAll(teks.String(), "\x00", "")
}

func TestLaporanBudgetMenyebutMataUang(t *testing.T) {
	if err := dbTes.Exec("UPDATE budgets SET allocated_budget = 1234567.5 WHERE project_id = ?", uji.A.ID).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE budgets SET allocated_budget = 1000000 WHERE project_id = ?", uji.A.ID) })

	for _, k := range []struct{ mataUang, format, pdf, excel string }{
		{"USD", "en-US", "1,234,567.50", "1,234,567.50"},
		{"EUR", "id-ID", "1.234.567,50", "1,234,567.50"},
		{"IDR", "id-ID", "1.234.568", "1,234,568"},
	} {
		t.Run(k.mataUang, func(t *testing.T) {
			pakaiPengaturan(t, k.mataUang, k.format, "Asia/Jakarta")

			pdf := teksPDF(t, laporan(t, "BUDGET", "PDF"))
			for _, harap := range []string{`Dialokasikan \(` + k.mataUang, "(" + k.pdf + ")"} {
				if !strings.Contains(pdf, harap) {
					t.Errorf("PDF tidak memuat %q", harap)
				}
			}

			f, err := excelize.OpenReader(bytes.NewReader(laporan(t, "BUDGET", "EXCEL")))
			if err != nil {
				t.Fatal(err)
			}
			judul, _ := f.GetCellValue("Laporan Budget", "B1")
			tampil, _ := f.GetCellValue("Laporan Budget", "B2")
			mentah, _ := f.GetCellValue("Laporan Budget", "B2", excelize.Options{RawCellValue: true})
			if judul != "Dialokasikan ("+k.mataUang+")" || tampil != k.excel || mentah != "1234567.5" {
				t.Errorf("Excel: judul %q, tampil %q, nilai %q", judul, tampil, mentah)
			}
		})
	}
}

func TestJamLaporanMengikutiZonaPerusahaan(t *testing.T) {
	pakaiPengaturan(t, "IDR", "id-ID", "Asia/Jakarta")
	if err := dbTes.Exec("UPDATE handovers SET received_at = '2027-01-10 20:30:00' WHERE project_id = ?", uji.A.ID).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dbTes.Exec("UPDATE handovers SET received_at = NULL WHERE project_id = ?", uji.A.ID) })

	if pdf := teksPDF(t, laporan(t, "HANDOVER", "PDF")); !strings.Contains(pdf, "(2027-01-11 03:30)") {
		t.Error("jam diterima tidak memakai zona perusahaan")
	}
}

func TestImporMenolakMataUangLain(t *testing.T) {
	pakaiPengaturan(t, "USD", "en-US", "UTC")
	ekspor := panggil(t, tokenUntuk(t, uji.Admin), http.MethodGet, "/api/v1/admin/export", nil)
	harapKode(t, ekspor, http.StatusOK, "ekspor")
	var isi struct {
		Currency string `json:"currency"`
	}
	if err := json.Unmarshal(ekspor.Body.Bytes(), &isi); err != nil || isi.Currency != "USD" {
		t.Errorf("mata uang di ekspor = %q (%v), harap USD", isi.Currency, err)
	}

	jumlah := func() (n int64) {
		dbTes.Table("projects").Count(&n)
		return n
	}
	for _, k := range []struct {
		nama, kolom string
		kode        int
		bertambah   int64
	}{
		{"mata uang lain", `"currency":"IDR",`, http.StatusBadRequest, 0},
		{"mata uang sama", `"currency":"USD",`, http.StatusOK, 1},
		{"berkas lama berisi rupiah", "", http.StatusBadRequest, 0},
	} {
		sebelum := jumlah()
		berkas := `{"version":"1.0",` + k.kolom + `"projects":[{"name":"Impor ` + k.nama + `"}]}`
		harapKode(t, kirimBerkas(t, uji.Admin, "/api/v1/admin/import", nil, "data.json", berkas), k.kode, k.nama)
		if n := jumlah() - sebelum; n != k.bertambah {
			t.Errorf("%s: project bertambah %d, harap %d", k.nama, n, k.bertambah)
		}
	}

	pakaiPengaturan(t, "IDR", "id-ID", "Asia/Jakarta")
	harapKode(t, kirimBerkas(t, uji.Admin, "/api/v1/admin/import", nil, "data.json", `{"projects":[{"name":"Impor lama"}]}`), http.StatusOK, "berkas lama di aplikasi rupiah")
}

func TestLaporanSelaluDariDataTerbaru(t *testing.T) {
	baris := func(path, jenis string) [][]string {
		t.Helper()
		w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodPost, path, map[string]any{"type": jenis, "format": "EXCEL"})
		harapKode(t, w, http.StatusOK, "laporan "+jenis)
		f, err := excelize.OpenReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		isi, err := f.GetRows(f.GetSheetName(0))
		if err != nil || len(isi) < 2 {
			t.Fatalf("laporan %s tidak berisi data: %v (%v)", jenis, isi, err)
		}
		return isi[1:]
	}
	projectA := fmt.Sprintf("/api/v1/projects/%d/reports/generate", uji.A.ID)
	ubahBudget := func(nilai string) {
		if err := dbTes.Exec("UPDATE budgets SET allocated_budget = ? WHERE project_id = ?", nilai, uji.A.ID).Error; err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { ubahBudget("1000000") })

	baris(projectA, "BUDGET")
	if b := baris(projectA, "TASK"); !slices.ContainsFunc(b, func(r []string) bool { return r[0] == "Task A" }) {
		t.Errorf("laporan task setelah laporan budget = %v, harap Task A", b)
	}
	if b := baris("/api/v1/reports/generate", "PROJECT"); len(b) < 2 || b[0][0] == "" {
		t.Errorf("laporan semua project = %v, harap Project A dan B", b)
	}
	ubahBudget("2500000")
	if b := baris(projectA, "BUDGET"); b[0][1] != "2,500,000" {
		t.Errorf("budget setelah diubah = %v, harap 2,500,000", b)
	}
}
