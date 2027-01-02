package service

import (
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
		return entity.AppSettings{AppName: "PPMS", PrimaryColor: "#2563EB"}
	}
	return *settings
}

func (s *brandingService) Update(actorID uint64, req dto.UpdateBrandingRequest) (*entity.AppSettings, error) {
	appName := strings.TrimSpace(req.AppName)
	if appName == "" {
		return nil, apperrors.NewField(apperrors.ErrValidation, "app_name", "required", "", "app name is required")
	}
	if contrastWithWhite(req.PrimaryColor) < minContrast {
		return nil, apperrors.NewField(apperrors.ErrValidation, "primary_color", "contrast", "", "primary color is too light for white text")
	}

	settings, err := s.repo.Get()
	if err != nil {
		return nil, err
	}
	settings.AppName = appName
	settings.CompanyName = strings.TrimSpace(req.CompanyName)
	settings.PrimaryColor = strings.ToUpper(req.PrimaryColor)
	settings.UpdatedBy = &actorID
	if err := s.repo.UpdateIdentity(settings); err != nil {
		return nil, err
	}
	return settings, nil
}

func (s *brandingService) SetImage(actorID uint64, kind entity.ImageKind, objectName *string) (*entity.AppSettings, error) {
	if err := s.repo.UpdateImage(kind, objectName, actorID); err != nil {
		return nil, err
	}
	return s.repo.Get()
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
