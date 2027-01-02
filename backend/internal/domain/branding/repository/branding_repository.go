package repository

import (
	"errors"

	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BrandingRepository interface {
	Get() (*entity.AppSettings, error)
	// Update hanya menulis kolom yang disebut dan mengembalikan isi terbarunya.
	// Mengganti mata uang menghasilkan ErrCurrencyLocked kalau sudah ada data biaya.
	Update(columns map[string]any) (*entity.AppSettings, error)
	HasCostData() (bool, error)
	// TimezoneKnown memastikan database mengenal zona itu, karena tanggal hari ini dihitung di sana.
	TimezoneKnown(name string) (bool, error)
}

var ErrCurrencyLocked = errors.New("currency is locked by existing cost data")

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
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if currency, ok := columns["currency"]; ok {
			if err := checkCurrency(tx, currency); err != nil {
				return err
			}
		}
		return tx.Model(&settings).Clauses(clause.Returning{}).Updates(columns).Error
	})
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

func checkCurrency(tx *gorm.DB, currency any) error {
	var current string
	if err := tx.Raw("SELECT currency FROM app_settings FOR UPDATE").Scan(&current).Error; err != nil || current == currency {
		return err
	}
	// Menunggu dan menahan penyimpanan biaya, supaya tidak ada angka yang masuk di antara pemeriksaan dan penggantian.
	if err := tx.Exec("LOCK TABLE budgets, project_requests, project_request_revisions, portfolio_budget_years IN SHARE MODE").Error; err != nil {
		return err
	}
	locked, err := hasCostData(tx)
	if err == nil && locked {
		return ErrCurrencyLocked
	}
	return err
}

func (r *brandingRepository) HasCostData() (bool, error) {
	return hasCostData(r.db)
}

func (r *brandingRepository) TimezoneKnown(name string) (known bool, err error) {
	err = r.db.Raw("SELECT EXISTS (SELECT 1 FROM pg_timezone_names WHERE name = ?)", name).Scan(&known).Error
	return known, err
}

// hasCostData memeriksa semua tempat yang menyimpan jumlah uang. Transaksi selalu berada di bawah budget.
func hasCostData(db *gorm.DB) (exists bool, err error) {
	err = db.Raw(`SELECT
		EXISTS (SELECT 1 FROM budgets WHERE deleted_at IS NULL)
		OR EXISTS (SELECT 1 FROM project_requests WHERE deleted_at IS NULL AND estimated_budget > 0)
		OR EXISTS (SELECT 1 FROM project_request_revisions v JOIN project_requests r ON r.id = v.project_request_id
			WHERE r.deleted_at IS NULL AND v.estimated_budget > 0)
		OR EXISTS (SELECT 1 FROM portfolio_budget_years WHERE capex_ceiling > 0 OR opex_ceiling > 0)`).Scan(&exists).Error
	return exists, err
}
