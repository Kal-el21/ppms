package service

import (
	"errors"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/branding/repository"
)

type repoRusak struct{ repository.BrandingRepository }

func (repoRusak) Get() (*entity.AppSettings, error) { return nil, errors.New("database mati") }

func TestIdentitasBawaanSaatPengaturanTidakTerbaca(t *testing.T) {
	merek := (&brandingService{repo: repoRusak{}}).Current()
	if merek.AppName != "PPMS" || merek.PrimaryColor != "#2563EB" {
		t.Fatalf("identitas = %+v, harap bawaan", merek)
	}
}
