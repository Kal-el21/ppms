package repository

import (
	"github.com/Kal-el21/backend/internal/domain/milestone/entity"
	"gorm.io/gorm"
)

type MilestoneRepository interface {
	Create(milestone *entity.Milestone) error
	FindByID(id uint64) (*entity.Milestone, error)
	FindByProjectID(projectID uint64) ([]entity.Milestone, error)
	UpdateWithVersionCheck(milestone *entity.Milestone, expectedVersion int) (int64, error)
	Reorder(projectID uint64, orderedIDs []uint64) error
	Delete(id uint64, deletedBy uint64) error
}

type milestoneRepository struct {
	db *gorm.DB
}

func NewMilestoneRepository(db *gorm.DB) MilestoneRepository {
	return &milestoneRepository{db: db}
}

func (r *milestoneRepository) Create(milestone *entity.Milestone) error {
	return r.db.Create(milestone).Error
}

func (r *milestoneRepository) FindByID(id uint64) (*entity.Milestone, error) {
	var milestone entity.Milestone
	err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&milestone).Error
	if err != nil {
		return nil, err
	}
	return &milestone, nil
}

func (r *milestoneRepository) FindByProjectID(projectID uint64) ([]entity.Milestone, error) {
	var milestones []entity.Milestone
	err := r.db.Where("project_id = ? AND deleted_at IS NULL", projectID).
		Order("order_index ASC").
		Find(&milestones).Error
	return milestones, err
}

func (r *milestoneRepository) UpdateWithVersionCheck(milestone *entity.Milestone, expectedVersion int) (int64, error) {
	result := r.db.Model(&entity.Milestone{}).
		Where("id = ? AND version = ?", milestone.ID, expectedVersion).
		Updates(map[string]interface{}{
			"name":        milestone.Name,
			"description": milestone.Description,
			"start_date":  milestone.StartDate,
			"end_date":    milestone.EndDate,
			"status":      milestone.Status,
			"version":     gorm.Expr("version + 1"),
		})

	return result.RowsAffected, result.Error
}

// Reorder menyimpan semua urutan sekaligus; batal semua kalau ada milestone yang bukan milik project.
func (r *milestoneRepository) Reorder(projectID uint64, orderedIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Bergantian per project, supaya dua urutan yang berlawanan tidak saling mengunci.
		if err := tx.Exec("SELECT 1 FROM projects WHERE id = ? FOR NO KEY UPDATE", projectID).Error; err != nil {
			return err
		}
		for index, id := range orderedIDs {
			result := tx.Model(&entity.Milestone{}).
				Where("id = ? AND project_id = ? AND deleted_at IS NULL", id, projectID).
				Update("order_index", index)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
		}
		return nil
	})
}

func (r *milestoneRepository) Delete(id uint64, deletedBy uint64) error {
	return r.db.Model(&entity.Milestone{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("now()"),
			"deleted_by": deletedBy,
		}).Error
}
