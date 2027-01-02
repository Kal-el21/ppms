package service

import (
	"regexp"
	"slices"
	"testing"
)

// Jenis yang terlewat akan gagal dikirim, dan isian yang berbeda antarbahasa membuat kalimatnya rusak.
func TestSemuaJenisNotifikasiPunyaDuaBahasa(t *testing.T) {
	isian := regexp.MustCompile(`%\.?\d*[a-z%]`)
	for jenis := range texts {
		id, en := texts[jenis]["id"], texts[jenis]["en"]
		if id.title == "" || id.message == "" || en.title == "" || en.message == "" {
			t.Errorf("%s belum punya teks dalam dua bahasa", jenis)
		}
		if a, b := isian.FindAllString(id.message, -1), isian.FindAllString(en.message, -1); !slices.Equal(a, b) {
			t.Errorf("%s: isian id %v, en %v", jenis, a, b)
		}
	}
}
