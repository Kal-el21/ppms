package main

import (
	"bytes"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func barisLaporan(t *testing.T, jenis string) (judul string, baris [][]string) {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(laporan(t, jenis, "EXCEL")))
	if err != nil {
		t.Fatal(err)
	}
	judul = f.GetSheetName(0)
	baris, err = f.GetRows(judul)
	if err != nil || len(baris) < 2 {
		t.Fatalf("laporan %s tidak berisi data: %v (%v)", jenis, baris, err)
	}
	return judul, baris
}

func TestLaporanDalamBahasaPengunduh(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE users SET language = NULL") })
	harap := map[string]map[string]struct{ judul, kepala, status string }{
		"id": {
			"PROJECT":   {"Laporan Project", "Nama|Status|Progres (%)|Mulai|Selesai", "Aktif"},
			"TASK":      {"Laporan Task", "Judul|Status|Prioritas|Progres (%)|Tenggat", "Belum Dikerjakan"},
			"MILESTONE": {"Laporan Milestone", "Project|Milestone|Status|Progres (%)|Mulai|Selesai", ""},
			"BUDGET":    {"Laporan Budget", "Project|Dialokasikan (IDR)|Terpakai (IDR)|Sisa (IDR)", ""},
			"HANDOVER":  {"Laporan Handover", "Project|Pengirim|Penerima|Status|Tanggal Kirim|Diterima Pada", ""},
		},
		"en": {
			"PROJECT":   {"Project Report", "Name|Status|Progress (%)|Start Date|End Date", "Active"},
			"TASK":      {"Task Report", "Title|Status|Priority|Progress (%)|Due Date", "To Do"},
			"MILESTONE": {"Milestone Report", "Project|Milestone|Status|Progress (%)|Start Date|End Date", ""},
			"BUDGET":    {"Budget Report", "Project|Allocated (IDR)|Used (IDR)|Remaining (IDR)", ""},
			"HANDOVER":  {"Handover Report", "Project|Sender|Receiver|Status|Delivery Date|Received At", ""},
		},
	}
	for _, bahasa := range []string{"id", "en"} {
		if bahasa == "en" {
			pilihBahasa(t, uji.Admin, map[string]any{"language": "en"}, http.StatusOK, "pilih Inggris")
		}
		for jenis, h := range harap[bahasa] {
			judul, baris := barisLaporan(t, jenis)
			if kepala := strings.Join(baris[0], "|"); judul != h.judul || kepala != h.kepala {
				t.Errorf("%s %s = %q %q, harap %q %q", bahasa, jenis, judul, kepala, h.judul, h.kepala)
			}
			if h.status != "" && !slices.ContainsFunc(baris[1:], func(r []string) bool { return r[1] == h.status }) {
				t.Errorf("%s %s: status %q tidak ada di %v", bahasa, jenis, h.status, baris[1:])
			}
			if pdf := teksPDF(t, laporan(t, jenis, "PDF")); !strings.Contains(pdf, "("+h.judul+")") {
				t.Errorf("%s %s: judul PDF bukan %q", bahasa, jenis, h.judul)
			}
		}
	}
}

func TestHurufBeraksenDiPDF(t *testing.T) {
	t.Cleanup(func() { dbTes.Exec("UPDATE projects SET name = 'Project A' WHERE id = ?", uji.A.ID) })
	for nama, harap := range map[string]string{
		"Café São Paulo": "(Caf\xe9 S\xe3o Paulo)",
		"Łódź":           "(\x01\x41\xf3d\x01\x7a)",
		// Aksen terpisah, seperti nama berkas dari macOS, dan spasi tanpa lebar.
		"Cafe\u0301 Paulo": "(Caf\xe9 Paulo)",
		"ab\u200bcd":       "(ab\x20\x0bcd)",
		// Emoji tidak didukung pustaka PDF. Yang penting laporannya tetap jadi dan huruf sesudahnya benar.
		"Roket 🚀 Café 🚀": "Caf\xe9 ",
	} {
		if err := dbTes.Exec("UPDATE projects SET name = ? WHERE id = ?", nama, uji.A.ID).Error; err != nil {
			t.Fatal(err)
		}
		if pdf := teksPDF(t, laporan(t, "PROJECT", "PDF")); !strings.Contains(pdf, harap) {
			t.Errorf("PDF tidak memuat %q dengan benar", nama)
		}
	}
}

func TestTeksPanjangDiPDFTurunBaris(t *testing.T) {
	t.Cleanup(func() {
		dbTes.Exec("UPDATE projects SET name = 'Project A' WHERE id = ?", uji.A.ID)
		dbTes.Exec("DELETE FROM tasks WHERE title LIKE 'Panjang%'")
	})
	nama := strings.Repeat("Panjang ", 20) + "Selesai"
	if err := dbTes.Exec("UPDATE projects SET name = ? WHERE id = ?", nama, uji.A.ID).Error; err != nil {
		t.Fatal(err)
	}
	pdf := teksPDF(t, laporan(t, "PROJECT", "PDF"))
	if n := strings.Count(pdf, "Panjang"); n != 20 || strings.Contains(pdf, "("+nama+")") {
		t.Errorf("nama panjang harus utuh dan terbagi beberapa baris, kata yang tampil = %d", n)
	}
	// Huruf yang tidak ada di font tetap punya lebar, jadi harus ikut dipecah.
	if err := dbTes.Exec("UPDATE projects SET name = ? WHERE id = ?", strings.Repeat("中", 80), uji.A.ID).Error; err != nil {
		t.Fatal(err)
	}
	pdf = teksPDF(t, laporan(t, "PROJECT", "PDF"))
	if n := strings.Count(pdf, "N-"); n != 80 || strings.Contains(pdf, strings.Repeat("N-", 80)) {
		t.Errorf("80 huruf Cina harus terbagi beberapa baris, yang tampil = %d", n)
	}

	if err := dbTes.Exec("INSERT INTO tasks (project_id, title, created_by) SELECT project_id, ? || n, created_by FROM tasks, generate_series(1, 30) n WHERE title = 'Task A'", nama).Error; err != nil {
		t.Fatal(err)
	}
	mentah := laporan(t, "TASK", "PDF")
	halaman := strings.Count(string(mentah), "/Type /Page\n")
	if kepala := strings.Count(teksPDF(t, mentah), "(Tenggat)"); halaman < 2 || kepala != halaman {
		t.Errorf("judul kolom tampil %d kali di %d halaman", kepala, halaman)
	}
}

func TestUrutanLaporanTetap(t *testing.T) {
	// Menghapus lalu mengembalikan baris memindahkannya ke belakang, di tabel maupun di indeks deleted_at.
	semua := func(jenis string) string {
		t.Helper()
		w := panggil(t, tokenUntuk(t, uji.Admin), http.MethodPost, "/api/v1/reports/generate", map[string]any{"type": jenis, "format": "EXCEL"})
		harapKode(t, w, http.StatusOK, "laporan "+jenis)
		f, err := excelize.OpenReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		baris, _ := f.GetRows(f.GetSheetName(0))
		if len(baris) < 3 {
			t.Fatalf("laporan %s butuh minimal dua baris: %v", jenis, baris)
		}
		return fmt.Sprint(baris)
	}
	for jenis, tabel := range map[string]string{"PROJECT": "projects", "TASK": "tasks", "BUDGET": "budgets", "MILESTONE": "milestones", "HANDOVER": "handovers"} {
		var hasil []string
		for _, ujung := range []string{"MIN", "MAX"} {
			var id uint64
			if err := dbTes.Raw("SELECT " + ujung + "(id) FROM " + tabel + " WHERE deleted_at IS NULL").Scan(&id).Error; err != nil {
				t.Fatal(err)
			}
			for _, nilai := range []string{"now()", "NULL"} {
				if err := dbTes.Exec("UPDATE "+tabel+" SET deleted_at = "+nilai+" WHERE id = ?", id).Error; err != nil {
					t.Fatal(err)
				}
			}
			hasil = append(hasil, semua(jenis))
		}
		if hasil[0] != hasil[1] {
			t.Errorf("urutan laporan %s berubah:\n%s\n%s", jenis, hasil[0], hasil[1])
		}
	}
}
