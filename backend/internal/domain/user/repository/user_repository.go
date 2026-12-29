package repository

import (
	"github.com/Kal-el21/backend/internal/domain/user/entity"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *entity.User) error
	FindByID(id uint64) (*entity.User, error)
	FindByEmail(email string) (*entity.User, error)
	FindBySystemRole(role entity.SystemRole) ([]entity.User, error)
	FindAll(page, limit int) ([]entity.User, int64, error)
	UbahKolom(id uint64, kolom map[string]interface{}) error
	CabutAdmin(id uint64, kolom map[string]interface{}) (bool, error)
	Restore(id uint64) error
	UpdateField(id uint64, field string, value interface{}) error
	GantiPassword(id uint64, hashLama, hashBaru string) (bool, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) FindByID(id uint64) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ? AND deleted_at IS NULL", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindBySystemRole(role entity.SystemRole) ([]entity.User, error) {
	var users []entity.User
	err := r.db.Where("system_role = ? AND is_active = true AND deleted_at IS NULL", role).
		Find(&users).Error
	return users, err
}

func (r *userRepository) FindAll(page, limit int) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64

	offset := (page - 1) * limit

	if err := r.db.Model(&entity.User{}).Where("deleted_at IS NULL").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Where("deleted_at IS NULL").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	return users, total, err
}

// UbahKolom hanya menulis kolom yang diberikan dan menaikkan version, supaya
// perubahan yang berjalan bersamaan (peran, status, password) tidak saling timpa.
func (r *userRepository) UbahKolom(id uint64, kolom map[string]interface{}) error {
	kolom["version"] = gorm.Expr("version + 1")
	return r.db.Model(&entity.User{}).Where("id = ?", id).Updates(kolom).Error
}

// CabutAdmin sama dengan UbahKolom, untuk perubahan yang mencabut hak admin
// (turun peran atau nonaktif). false berarti user ini admin aktif terakhir dan
// tidak diubah. Semua admin aktif dikunci dulu, supaya dua admin yang saling
// mencabut bersamaan tidak sama-sama berhasil.
func (r *userRepository) CabutAdmin(id uint64, kolom map[string]interface{}) (bool, error) {
	berhasil := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var admin []uint64
		if err := tx.Raw("SELECT id FROM users WHERE system_role = ? AND is_active AND deleted_at IS NULL ORDER BY id FOR UPDATE",
			entity.RoleAdmin).Scan(&admin).Error; err != nil {
			return err
		}
		if len(admin) == 1 && admin[0] == id {
			return nil
		}
		berhasil = true
		return (&userRepository{db: tx}).UbahKolom(id, kolom)
	})
	return berhasil, err
}

// GantiPassword mengganti password dan menaikkan versi token dalam satu UPDATE.
// Hanya berlaku kalau hash di database masih hashLama (yang tadi diverifikasi);
// false berarti password sudah diganti proses lain lebih dulu.
func (r *userRepository) GantiPassword(id uint64, hashLama, hashBaru string) (bool, error) {
	res := r.db.Model(&entity.User{}).
		Where("id = ? AND password_hash = ?", id, hashLama).
		Updates(map[string]interface{}{
			"password_hash":        hashBaru,
			"must_change_password": false,
			"token_version":        gorm.Expr("token_version + 1"),
			"version":              gorm.Expr("version + 1"),
		})
	return res.RowsAffected == 1, res.Error
}

func (r *userRepository) Restore(id uint64) error {
	return r.db.Model(&entity.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_active":  true,
			"deleted_at": nil,
			"deleted_by": nil,
		}).Error
}

func (r *userRepository) UpdateField(id uint64, field string, value interface{}) error {
	return r.db.Model(&entity.User{}).
		Where("id = ?", id).
		Update(field, value).Error
}
