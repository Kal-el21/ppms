package dto

type UpdateBrandingRequest struct {
	AppName      string `json:"app_name" validate:"required,max=40"`
	CompanyName  string `json:"company_name" validate:"max=100"`
	PrimaryColor string `json:"primary_color" validate:"required,hexcolor,len=7"`
}

// BrandingResponse bisa dibaca tanpa login, jadi hanya berisi yang tampil di halaman login.
type BrandingResponse struct {
	AppName      string `json:"app_name"`
	CompanyName  string `json:"company_name"`
	PrimaryColor string `json:"primary_color"`
	LogoURL      string `json:"logo_url,omitempty"`
	IconURL      string `json:"icon_url,omitempty"`
}
