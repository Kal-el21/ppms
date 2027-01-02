package entity

import "time"

// AppSettings adalah identitas instalasi ini. Tabelnya selalu berisi satu baris.
type AppSettings struct {
	ID           uint8     `gorm:"primaryKey" json:"-"`
	AppName      string    `json:"app_name"`
	CompanyName  string    `json:"company_name"`
	PrimaryColor string    `json:"primary_color"`
	UpdatedAt    time.Time `json:"updated_at"`
	UpdatedBy    *uint64   `json:"updated_by"`
}

func (AppSettings) TableName() string {
	return "app_settings"
}
