package service

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/Kal-el21/backend/internal/domain/branding/dto"
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/branding/repository"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
)

// minContrast adalah batas WCAG AA untuk teks biasa. Tombol memakai teks putih
// di atas warna utama.
const minContrast = 4.5

type BrandingService interface {
	Get() (*entity.AppSettings, error)
	// Current dipakai email: kalau pengaturan tidak bisa dibaca, hasilnya identitas bawaan
	// supaya kode login tetap terkirim.
	Current() entity.AppSettings
	// CurrencyLocked true kalau sudah ada data biaya. Angkanya tidak dikonversi, jadi mengganti
	// mata uang akan mengubah arti angka lama.
	CurrencyLocked() (bool, error)
	Update(actorID uint64, req dto.UpdateBrandingRequest) (*entity.AppSettings, error)
	// SetImage mengganti logo atau ikon; nil berarti kembali ke bawaan.
	SetImage(actorID uint64, kind entity.ImageKind, objectName *string) (*entity.AppSettings, error)
}

type brandingService struct {
	repo repository.BrandingRepository
}

func NewBrandingService(repo repository.BrandingRepository) BrandingService {
	return &brandingService{repo: repo}
}

func (s *brandingService) Get() (*entity.AppSettings, error) {
	return s.repo.Get()
}

func (s *brandingService) Current() entity.AppSettings {
	settings, err := s.repo.Get()
	if err != nil {
		return entity.AppSettings{AppName: "PPMS", PrimaryColor: "#2563EB", Currency: "IDR", Locale: "id-ID", Timezone: "Asia/Jakarta", Language: "id"}
	}
	return *settings
}

func (s *brandingService) CurrencyLocked() (bool, error) {
	return s.repo.HasCostData()
}

func (s *brandingService) Update(actorID uint64, req dto.UpdateBrandingRequest) (*entity.AppSettings, error) {
	columns := map[string]any{"updated_by": actorID}
	if req.AppName != nil {
		appName := strings.TrimSpace(*req.AppName)
		if appName == "" {
			return nil, apperrors.NewField(apperrors.ErrValidation, "app_name", "required", "", "app name is required")
		}
		columns["app_name"] = appName
	}
	if req.CompanyName != nil {
		columns["company_name"] = strings.TrimSpace(*req.CompanyName)
	}
	if req.PrimaryColor != nil {
		if contrastWithWhite(*req.PrimaryColor) < minContrast {
			return nil, apperrors.NewField(apperrors.ErrValidation, "primary_color", "contrast", "", "primary color is too light for white text")
		}
		columns["primary_color"] = strings.ToUpper(*req.PrimaryColor)
	}
	if req.Currency != nil {
		columns["currency"] = *req.Currency
	}
	if req.Locale != nil {
		columns["locale"] = *req.Locale
	}
	if req.Timezone != nil {
		known, err := s.repo.TimezoneKnown(*req.Timezone)
		if err != nil {
			return nil, err
		}
		if !known {
			return nil, apperrors.NewField(apperrors.ErrValidation, "timezone", "timezone", "", "timezone is not known by the database")
		}
		columns["timezone"] = *req.Timezone
	}
	if req.Language != nil {
		columns["language"] = *req.Language
	}
	settings, err := s.repo.Update(columns)
	if errors.Is(err, repository.ErrCurrencyLocked) {
		return nil, apperrors.NewField(apperrors.ErrValidation, "currency", "locked", "", "currency cannot change once cost data exists")
	}
	return settings, err
}

func (s *brandingService) SetImage(actorID uint64, kind entity.ImageKind, objectName *string) (*entity.AppSettings, error) {
	return s.repo.Update(map[string]any{string(kind): objectName, "updated_by": actorID})
}

// contrastWithWhite menghitung rasio kontras WCAG antara warna #RRGGBB dan putih.
func contrastWithWhite(hex string) float64 {
	rgb, _ := strconv.ParseUint(hex[1:], 16, 32) // formatnya sudah diperiksa di DTO
	linear := func(shift uint) float64 {
		c := float64(rgb>>shift&0xFF) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(16) + 0.7152*linear(8) + 0.0722*linear(0)
	return 1.05 / (luminance + 0.05)
}
