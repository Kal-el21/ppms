package entity

import "time"

// ImageKind sama dengan nama kolomnya.
type ImageKind string

const (
	ImageLogo ImageKind = "logo"
	ImageIcon ImageKind = "icon"
)

// AppSettings adalah pengaturan instalasi ini. Tabelnya selalu berisi satu baris.
type AppSettings struct {
	ID           uint8     `gorm:"primaryKey" json:"-"`
	AppName      string    `json:"app_name"`
	CompanyName  string    `json:"company_name"`
	PrimaryColor string    `json:"primary_color"`
	Logo         *string   `json:"logo"` // nama objek di penyimpanan
	Icon         *string   `json:"icon"`
	Currency     string    `json:"currency"` // kode ISO 4217
	Locale       string    `json:"locale"`   // format angka dan tanggal
	Timezone     string    `json:"timezone"` // nama IANA
	Language     string    `json:"language"` // bahasa teks untuk user yang belum memilih sendiri
	UpdatedAt    time.Time `json:"updated_at"`
	UpdatedBy    *uint64   `json:"updated_by"`
}

// Image mengembalikan nama objek logo atau ikon, nil kalau belum diunggah.
func (s *AppSettings) Image(kind ImageKind) *string {
	if kind == ImageIcon {
		return s.Icon
	}
	return s.Logo
}

// LanguageFor mengembalikan pilihan bahasa user, atau bahasa perusahaan kalau user belum memilih.
func (s AppSettings) LanguageFor(userChoice *string) string {
	if userChoice != nil {
		return *userChoice
	}
	return s.Language
}

func (AppSettings) TableName() string {
	return "app_settings"
}
