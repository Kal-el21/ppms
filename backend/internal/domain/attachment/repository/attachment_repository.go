package repository

import (
	"github.com/Kal-el21/backend/internal/domain/attachment/entity"
	domainerrors "github.com/Kal-el21/backend/internal/domain/attachment/errors"
	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
	"gorm.io/gorm"
)

type AttachmentRepository interface {
	Create(attachment *entity.Attachment) error
	FindByID(id uint64) (*entity.Attachment, error)
	FindByEntity(entityType entity.EntityType, entityID uint64) ([]entity.Attachment, error)
	FindVersionHistory(entityType entity.EntityType, entityID uint64, fileName string) ([]entity.Attachment, error)
	NextVersion(entityType entity.EntityType, entityID uint64, fileName string) (int, error)
	Delete(attachment *entity.Attachment, deletedBy uint64) error
}

type attachmentRepository struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) AttachmentRepository {
	return &attachmentRepository{db: db}
}

func (r *attachmentRepository) Create(attachment *entity.Attachment) error {
	return r.tulis(attachment, func(tx *gorm.DB) error { return tx.Create(attachment).Error })
}

// tulis menahan baris request selama lampirannya diubah, supaya pengiriman atau
// penghapusan request yang disimpan bersamaan tidak lolos di antara pengecekan dan penyimpanan.
func (r *attachmentRepository) tulis(a *entity.Attachment, simpan func(tx *gorm.DB) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if a.EntityType == entity.EntityProjectRequest {
			var status requestentity.RequestStatus
			if err := tx.Raw("SELECT status FROM project_requests WHERE id = ? AND deleted_at IS NULL FOR SHARE", a.EntityID).Scan(&status).Error; err != nil {
				return err
			}
			if status == "" {
				return domainerrors.ErrRequestNotFound
			}
			if !status.AttachmentsEditable() {
				return domainerrors.ErrRequestLocked
			}
		}
		return simpan(tx)
	})
}

func (r *attachmentRepository) FindByID(id uint64) (*entity.Attachment, error) {
	var attachment entity.Attachment
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&attachment).Error
	if err != nil {
		return nil, err
	}
	return &attachment, nil
}

// FindByEntity menggunakan composite index (entity_type, entity_id) yang sudah
// didefinisikan di migration Phase 0 untuk query performant.
func (r *attachmentRepository) FindByEntity(entityType entity.EntityType, entityID uint64) ([]entity.Attachment, error) {
	var attachments []entity.Attachment
	err := r.db.Where("entity_type = ? AND entity_id = ? AND deleted_at IS NULL", entityType, entityID).
		Order("created_at DESC").
		Find(&attachments).Error
	return attachments, err
}

func (r *attachmentRepository) FindVersionHistory(entityType entity.EntityType, entityID uint64, fileName string) ([]entity.Attachment, error) {
	var attachments []entity.Attachment
	err := r.db.Where("entity_type = ? AND entity_id = ? AND original_name = ? AND deleted_at IS NULL", entityType, entityID, fileName).
		Order("version DESC").
		Find(&attachments).Error
	return attachments, err
}

// NextVersion ikut menghitung versi yang sudah dihapus supaya nomornya tidak dipakai ulang.
func (r *attachmentRepository) NextVersion(entityType entity.EntityType, entityID uint64, fileName string) (int, error) {
	var next int
	err := r.db.Model(&entity.Attachment{}).
		Where("entity_type = ? AND entity_id = ? AND original_name = ?", entityType, entityID, fileName).
		Select("COALESCE(MAX(version), 0) + 1").Scan(&next).Error
	return next, err
}

func (r *attachmentRepository) Delete(attachment *entity.Attachment, deletedBy uint64) error {
	return r.tulis(attachment, func(tx *gorm.DB) error {
		return tx.Model(&entity.Attachment{}).
			Where("id = ?", attachment.ID).
			Updates(map[string]interface{}{
				"deleted_at": gorm.Expr("now()"),
				"deleted_by": deletedBy,
			}).Error
	})
}
