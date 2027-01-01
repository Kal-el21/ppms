package repository

import (
	"github.com/Kal-el21/backend/internal/domain/task/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AssigneeRepository interface {
	Ubah(taskID, actorID uint64, tambah, lepas []uint64) (baru []uint64, err error)
	BisaDitugaskan(projectID uint64, userIDs []uint64) (bool, error)
	FindActiveByTaskID(taskID uint64) ([]entity.TaskAssignee, error)
	IsAssigned(taskID, userID uint64) (bool, error)
}

type assigneeRepository struct {
	db *gorm.DB
}

func NewAssigneeRepository(db *gorm.DB) AssigneeRepository {
	return &assigneeRepository{db: db}
}

// Ubah menambah dan melepas assignee sekaligus, lalu mengembalikan yang benar-benar baru ditugaskan.
// Penugasan yang dilepas tetap tersimpan sebagai riwayat.
func (r *assigneeRepository) Ubah(taskID, actorID uint64, tambah, lepas []uint64) (baru []uint64, err error) {
	err = r.db.Transaction(func(tx *gorm.DB) error {
		if len(lepas) > 0 {
			err := tx.Model(&entity.TaskAssignee{}).
				Where("task_id = ? AND user_id IN ? AND unassigned_at IS NULL", taskID, lepas).
				Updates(map[string]interface{}{"unassigned_at": gorm.Expr("now()"), "unassigned_by": actorID}).Error
			if err != nil {
				return err
			}
		}
		for _, userID := range tambah {
			// Yang sudah ditugaskan dilewati.
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).
				Create(&entity.TaskAssignee{TaskID: taskID, UserID: userID, AssignedBy: actorID})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				baru = append(baru, userID)
			}
		}
		return nil
	})
	return baru, err
}

// BisaDitugaskan memastikan semua user itu PM atau MEMBER aktif di project, dan
// bukan VIEWER karena hanya bisa membaca.
func (r *assigneeRepository) BisaDitugaskan(projectID uint64, userIDs []uint64) (bool, error) {
	var n int64
	err := r.db.Table("project_members").
		Joins("JOIN users ON users.id = project_members.user_id AND users.system_role <> 'VIEWER'").
		Where("project_id = ? AND user_id IN ? AND status = 'ACTIVE' AND project_role <> 'OBSERVER'", projectID, userIDs).
		Count(&n).Error
	return n == int64(len(userIDs)), err
}

func (r *assigneeRepository) FindActiveByTaskID(taskID uint64) ([]entity.TaskAssignee, error) {
	var assignees []entity.TaskAssignee
	err := r.db.Where("task_id = ? AND unassigned_at IS NULL", taskID).Find(&assignees).Error
	return assignees, err
}

func (r *assigneeRepository) IsAssigned(taskID, userID uint64) (bool, error) {
	var count int64
	err := r.db.Model(&entity.TaskAssignee{}).
		Where("task_id = ? AND user_id = ? AND unassigned_at IS NULL", taskID, userID).
		Count(&count).Error
	return count > 0, err
}
