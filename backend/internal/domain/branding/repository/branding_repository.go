package repository

import (
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"gorm.io/gorm"
)

type BrandingRepository interface {
	Get() (*entity.AppSettings, error)
	UpdateIdentity(settings *entity.AppSettings) error
	UpdateImage(kind entity.ImageKind, objectName *string, actorID uint64) error
}

type brandingRepository struct {
	db *gorm.DB
}

func NewBrandingRepository(db *gorm.DB) BrandingRepository {
	return &brandingRepository{db: db}
}

func (r *brandingRepository) Get() (*entity.AppSettings, error) {
	var settings entity.AppSettings
	if err := r.db.First(&settings).Error; err != nil {
		return nil, err
	}
	return &settings, nil
}

func (r *brandingRepository) UpdateIdentity(settings *entity.AppSettings) error {
	return r.db.Model(settings).
		Select("app_name", "company_name", "primary_color", "updated_by").
		Updates(settings).Error
}

// UpdateImage hanya menulis satu kolom, supaya logo dan ikon bisa diunggah bersamaan.
func (r *brandingRepository) UpdateImage(kind entity.ImageKind, objectName *string, actorID uint64) error {
	return r.db.Model(&entity.AppSettings{ID: 1}).
		Updates(map[string]interface{}{string(kind): objectName, "updated_by": actorID}).Error
}
