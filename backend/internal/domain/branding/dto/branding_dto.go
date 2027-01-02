package dto

// UpdateBrandingRequest hanya mengubah isian yang dikirim, supaya halaman yang sudah lama terbuka
// tidak menimpa isian lain dengan nilai lama.
type UpdateBrandingRequest struct {
	AppName      *string `json:"app_name" validate:"omitempty,max=40"`
	CompanyName  *string `json:"company_name" validate:"omitempty,max=100"`
	PrimaryColor *string `json:"primary_color" validate:"omitempty,hexcolor,len=7"`
	Currency     *string `json:"currency" validate:"omitempty,iso4217"`
	Locale       *string `json:"locale" validate:"omitempty,oneof=id-ID en-GB en-US"`
	Timezone     *string `json:"timezone" validate:"omitempty,timezone"`
	Language     *string `json:"language" validate:"omitempty,oneof=id en"`
}

// BrandingResponse bisa dibaca tanpa login, jadi hanya berisi yang tampil di halaman login.
type BrandingResponse struct {
	AppName      string `json:"app_name"`
	CompanyName  string `json:"company_name"`
	PrimaryColor string `json:"primary_color"`
	LogoURL      string `json:"logo_url,omitempty"`
	IconURL      string `json:"icon_url,omitempty"`
	Currency     string `json:"currency"`
	Locale       string `json:"locale"`
	Timezone     string `json:"timezone"`
	Language     string `json:"language"`
}

type AdminBrandingResponse struct {
	BrandingResponse
	// CurrencyLocked true kalau sudah ada data biaya, jadi mata uang tidak bisa diganti lagi.
	CurrencyLocked bool `json:"currency_locked"`
}
