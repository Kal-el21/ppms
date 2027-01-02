package service

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"

	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/unicode/norm"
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

// pdfText menggabungkan aksen yang terpisah dari hurufnya, lalu mengganti emoji dan huruf langka
// di luar 16 bit, karena gofpdf salah membacanya dan bisa panic.
func pdfText(s string) string {
	return strings.Map(func(r rune) rune {
		if r > 0xFFFF {
			return '□'
		}
		return r
	}, norm.NFC.String(s))
}

// wrap memecah teks di spasi, atau di tengah kata kalau satu kata saja tidak muat.
// SplitText milik gofpdf tidak dipakai karena salah menghitung lebar huruf yang tidak ada di font.
func wrap(pdf *gofpdf.Fpdf, s string, width float64) []string {
	fits := func(s string) bool { return pdf.GetStringWidth(s) <= width }
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		if joined := strings.TrimSpace(line + " " + word); fits(joined) {
			line = joined
			continue
		}
		if line != "" {
			lines = append(lines, line)
		}
		line = ""
		for _, r := range word {
			if line != "" && !fits(line+string(r)) {
				lines = append(lines, line)
				line = ""
			}
			line += string(r)
		}
	}
	return append(lines, line)
}

const lineHeight = 4 // mm

// cellLines memecah isi sel menjadi beberapa baris kalau tidak muat di lebar kolomnya.
func (t table) cellLines(pdf *gofpdf.Fpdf, i int, cell any) []string {
	var s string
	switch v := cell.(type) {
	case money:
		s = formatMoney(float64(v), t.currency, t.locale)
	case float64:
		s = fmt.Sprintf("%.1f", v)
	default:
		s = pdfText(fmt.Sprint(v))
	}
	return wrap(pdf, s, t.columns[i].width-2*pdf.GetCellMargin())
}

// rowHeight mengikuti sel yang barisnya paling banyak.
func (t table) rowHeight(pdf *gofpdf.Fpdf, cells []any) float64 {
	most := 1
	for i, cell := range cells {
		most = max(most, len(t.cellLines(pdf, i, cell)))
	}
	return float64(most+1) * lineHeight
}

func (t table) pdfRow(pdf *gofpdf.Fpdf, fontStyle string, cells []any) {
	pdf.SetFont("DejaVu", fontStyle, 8)
	height := t.rowHeight(pdf, cells)
	x, y := pdf.GetXY()
	left := x
	for i, cell := range cells {
		width, align := t.columns[i].width, ""
		if t.columns[i].right {
			align = "R"
		}
		pdf.Rect(x, y, width, height, "D")
		for n, line := range t.cellLines(pdf, i, cell) {
			pdf.SetXY(x, y+lineHeight/2+float64(n)*lineHeight)
			pdf.CellFormat(width, lineHeight, line, "", 0, align, false, 0, "")
		}
		x += width
	}
	pdf.SetXY(left, y+height)
}

func (t table) pdf() ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddUTF8FontFromBytes("DejaVu", "", fontRegular)
	pdf.AddUTF8FontFromBytes("DejaVu", "B", fontBold)
	pdf.AddPage()
	pdf.SetFont("DejaVu", "B", 14)
	pdf.Cell(190, 10, t.title)
	pdf.Ln(12)

	headers := make([]any, len(t.columns))
	for i, c := range t.columns {
		headers[i] = c.header
	}
	t.pdfRow(pdf, "B", headers)
	_, pageHeight := pdf.GetPageSize()
	_, _, _, bottom := pdf.GetMargins()
	for _, row := range t.rows {
		if pdf.GetY()+t.rowHeight(pdf, row) > pageHeight-bottom {
			pdf.AddPage()
			t.pdfRow(pdf, "B", headers)
		}
		t.pdfRow(pdf, "", row)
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
