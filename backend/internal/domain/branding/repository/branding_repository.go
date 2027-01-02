package repository

import (
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BrandingRepository interface {
	Get() (*entity.AppSettings, error)
	// Update hanya menulis kolom yang disebut dan mengembalikan isi terbarunya.
	Update(columns map[string]any) (*entity.AppSettings, error)
	HasCostData() (bool, error)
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

func (r *brandingRepository) Update(columns map[string]any) (*entity.AppSettings, error) {
	settings := entity.AppSettings{ID: 1}
	if err := r.db.Model(&settings).Clauses(clause.Returning{}).Updates(columns).Error; err != nil {
		return nil, err
	}
	return &settings, nil
}

// HasCostData memeriksa semua tempat yang menyimpan jumlah uang. Transaksi selalu berada di bawah budget.
func (r *brandingRepository) HasCostData() (exists bool, err error) {
	err = r.db.Raw(`SELECT
		EXISTS (SELECT 1 FROM budgets WHERE deleted_at IS NULL)
		OR EXISTS (SELECT 1 FROM project_requests WHERE deleted_at IS NULL AND estimated_budget > 0)
		OR EXISTS (SELECT 1 FROM portfolio_budget_years WHERE capex_ceiling > 0 OR opex_ceiling > 0)`).Scan(&exists).Error
	return exists, err
}
