package service

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

// Font bawaan PDF tidak mengenal UTF-8, jadi huruf beraksen butuh font sendiri.
var (
	//go:embed fonts/DejaVuSansCondensed.ttf
	fontRegular []byte
	//go:embed fonts/DejaVuSansCondensed-Bold.ttf
	fontBold []byte
)

type column struct {
	header string
	width  float64 // mm di PDF, totalnya paling banyak 190
	right  bool    // rata kanan di PDF, untuk kolom uang
}

type money float64

// table adalah isi laporan yang dipakai bersama oleh PDF dan Excel.
// Selnya berisi string, float64 (persen), atau money.
type table struct {
	title    string
	columns  []column
	rows     [][]any
	currency string
	locale   string
}

// pdfText mengganti emoji dan huruf langka di luar 16 bit, karena gofpdf salah membacanya dan bisa panic.
func pdfText(s string) string {
	return strings.Map(func(r rune) rune {
		if r > 0xFFFF {
			return '□'
		}
		return r
	}, s)
}

// fit memotong teks yang tidak muat supaya tidak menimpa kolom berikutnya. Teks lengkapnya ada di Excel.
func fit(pdf *gofpdf.Fpdf, s string, width float64) string {
	const cellPadding = 2
	if pdf.GetStringWidth(s) <= width-cellPadding {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && pdf.GetStringWidth(string(runes)+"…") > width-cellPadding {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func (t table) pdf() ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddUTF8FontFromBytes("DejaVu", "", fontRegular)
	pdf.AddUTF8FontFromBytes("DejaVu", "B", fontBold)
	pdf.AddPage()
	pdf.SetFont("DejaVu", "B", 14)
	pdf.Cell(190, 10, t.title)
	pdf.Ln(12)

	line := func(cells []any) {
		for i, cell := range cells {
			text, align := "", ""
			if t.columns[i].right {
				align = "R"
			}
			switch v := cell.(type) {
			case money:
				text = formatMoney(float64(v), t.currency, t.locale)
			case float64:
				text = fmt.Sprintf("%.1f", v)
			default:
				text = fit(pdf, pdfText(fmt.Sprint(v)), t.columns[i].width)
			}
			pdf.CellFormat(t.columns[i].width, 8, text, "1", 0, align, false, 0, "")
		}
		pdf.Ln(8)
	}

	headers := make([]any, len(t.columns))
	for i, c := range t.columns {
		headers[i] = c.header
	}
	pdf.SetFont("DejaVu", "B", 8)
	line(headers)
	pdf.SetFont("DejaVu", "", 8)
	for _, row := range t.rows {
		line(row)
	}

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	return buf.Bytes(), err
}

func (t table) excel() ([]byte, error) {
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", t.title)

	// Nilai uang tetap angka supaya bisa dijumlahkan. Pemisah ribuannya mengikuti bahasa Excel pembaca.
	format := "#,##0"
	if centDigits(t.currency) == 2 {
		format += ".00"
	}
	moneyStyle, err := f.NewStyle(&excelize.Style{CustomNumFmt: &format})
	if err != nil {
		return nil, err
	}

	for i, c := range t.columns {
		name, _ := excelize.ColumnNumberToName(i + 1)
		f.SetCellValue(t.title, name+"1", c.header)
		f.SetColWidth(t.title, name, name, c.width*0.6)
		for r, row := range t.rows {
			cell := fmt.Sprintf("%s%d", name, r+2)
			if v, ok := row[i].(money); ok {
				f.SetCellValue(t.title, cell, float64(v))
				f.SetCellStyle(t.title, cell, cell, moneyStyle)
				continue
			}
			f.SetCellValue(t.title, cell, row[i])
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
