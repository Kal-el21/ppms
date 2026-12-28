package main

import (
	"testing"

	"github.com/Kal-el21/backend/internal/domain/user/dto"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
	usersvc "github.com/Kal-el21/backend/internal/domain/user/service"
)

// repoSalinanLama mengembalikan salinan user yang dibaca sebelum perubahan
// lain tersimpan, seperti dua permintaan yang berjalan bersamaan.
type repoSalinanLama struct {
	userrepo.UserRepository
	lama *userentity.User
}

func (r repoSalinanLama) FindByID(uint64) (*userentity.User, error) {
	salinan := *r.lama
	return &salinan, nil
}

// Menyimpan perubahan dari salinan lama tidak boleh mengembalikan peran dan
// status aktif yang sudah diubah admin di antaranya.
func TestSimpanUserTidakMengembalikanPeranDanStatusLama(t *testing.T) {
	u, _ := userBaru(t, "simpan-salinan-lama", userentity.RoleAdmin)
	repo := userrepo.NewUserRepository(dbTes)
	lama, err := repo.FindByID(u.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Admin lain menurunkan peran dan menonaktifkan user ini.
	if err := dbTes.Model(&userentity.User{}).Where("id = ?", u.ID).
		Updates(map[string]interface{}{"system_role": userentity.RoleUser, "is_active": false}).Error; err != nil {
		t.Fatal(err)
	}

	svc := usersvc.NewUserService(repoSalinanLama{UserRepository: repo, lama: lama})
	kasus := map[string]func() error{
		"ubah profil": func() error {
			_, err := svc.UpdateProfile(u.ID, dto.UpdateProfileRequest{FullName: "Nama Baru"})
			return err
		},
		"ubah data oleh admin": func() error {
			_, err := svc.Update(u.ID, dto.UpdateUserRequest{FullName: "Nama Baru Lagi"})
			return err
		},
	}
	for nama, jalan := range kasus {
		if err := jalan(); err != nil {
			t.Fatalf("%s: %v", nama, err)
		}
		var sekarang userentity.User
		dbTes.First(&sekarang, u.ID)
		if sekarang.SystemRole != userentity.RoleUser || sekarang.IsActive {
			t.Fatalf("%s mengembalikan data lama: peran %s, aktif %v", nama, sekarang.SystemRole, sekarang.IsActive)
		}
	}
}
