package repository

import (
	"time"

	"github.com/Kal-el21/backend/internal/domain/auth/entity"
	"gorm.io/gorm"
)

type SessionRepository interface {
	Create(session *entity.UserSession) error
	FindByRefreshTokenHash(hash string) (*entity.UserSession, error)
	Rotate(oldID uint64, newSession *entity.UserSession) (bool, error)
	RevokeByID(id uint64, reason string) error
	RevokeAllByUserID(userID uint64, reason string) error
	CountFailedAttempts(email string, since time.Time) (int64, error)
}

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(session *entity.UserSession) error {
	return r.db.Create(session).Error
}

// Rotate mencabut sesi lama dan membuat penggantinya sekaligus. Hasilnya false kalau sesi lama sudah
// lebih dulu dicabut request lain; sesi baru tidak dibuat.
func (r *sessionRepository) Rotate(oldID uint64, newSession *entity.UserSession) (bool, error) {
	rotated := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&entity.UserSession{}).
			Where("id = ? AND revoked_at IS NULL", oldID).
			Updates(map[string]interface{}{
				"revoked_at":     gorm.Expr("now()"),
				"revoked_reason": "rotated",
			})
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		rotated = true
		return tx.Create(newSession).Error
	})
	return rotated, err
}

// FindByRefreshTokenHash mencari sesi yang masih berlaku, atau yang dirotasi kurang dari 30 detik lalu
// (RevokedAt terisi). Yang terakhir tidak boleh ditukar dengan token baru.
func (r *sessionRepository) FindByRefreshTokenHash(hash string) (*entity.UserSession, error) {
	var session entity.UserSession
	err := r.db.Where(`refresh_token_hash = ? AND expires_at > now() AND (revoked_at IS NULL
		OR (revoked_reason = 'rotated' AND revoked_at > now() - interval '30 seconds'))`, hash).
		First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) RevokeByID(id uint64, reason string) error {
	return r.db.Model(&entity.UserSession{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"revoked_at":     gorm.Expr("now()"),
			"revoked_reason": reason,
		}).Error
}

func (r *sessionRepository) RevokeAllByUserID(userID uint64, reason string) error {
	return r.db.Model(&entity.UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Updates(map[string]interface{}{
			"revoked_at":     gorm.Expr("now()"),
			"revoked_reason": reason,
		}).Error
}

// CountFailedAttempts: placeholder untuk rate limiting.
// Implementasi penuh memerlukan tabel log percobaan login terpisah
// atau in-memory store (Redis). Untuk Phase 1, rate limiting
// dilakukan di middleware level menggunakan in-memory counter (lihat 3.8).
func (r *sessionRepository) CountFailedAttempts(email string, since time.Time) (int64, error) {
	return 0, nil
}
