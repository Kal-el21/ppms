package repository

import (
	"github.com/Kal-el21/backend/internal/domain/project/dto"
	"github.com/Kal-el21/backend/internal/domain/project/entity"
	"gorm.io/gorm"
)

type MemberRepository interface {
	Tambah(projectID, userID uint64, role entity.ProjectRole, actorID uint64) (*entity.ProjectMember, error)
	UserCocok(userID uint64, role entity.ProjectRole) (bool, error)
	CalonAnggota(projectID uint64) ([]dto.MemberCandidate, error)
	FindByID(id uint64) (*entity.ProjectMember, error)
	FindByProjectAndUser(projectID, userID uint64) (*entity.ProjectMember, error)
	FindActiveByProject(projectID uint64) ([]entity.ProjectMember, error)
	CountActiveProjectManagers(projectID uint64) (int64, error)
	UpdateRole(id uint64, role entity.ProjectRole) error
	ChangeStatus(id uint64, status entity.MemberStatus, changedBy uint64) error
}

type memberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) MemberRepository {
	return &memberRepository{db: db}
}

// Tambah membuat anggota baru, atau mengaktifkan lagi yang pernah keluar karena
// tabelnya hanya menyimpan satu baris per user per project. nil berarti user
// itu sudah anggota aktif.
func (r *memberRepository) Tambah(projectID, userID uint64, role entity.ProjectRole, actorID uint64) (*entity.ProjectMember, error) {
	var member entity.ProjectMember
	res := r.db.Raw(`INSERT INTO project_members (project_id, user_id, project_role) VALUES (?, ?, ?)
		ON CONFLICT (project_id, user_id) DO UPDATE SET
			project_role = EXCLUDED.project_role, status = 'ACTIVE', joined_at = now(), left_at = NULL,
			status_changed_by = ?, status_changed_at = now()
		WHERE project_members.status <> 'ACTIVE'
		RETURNING *`, projectID, userID, role, actorID).Scan(&member)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &member, nil
}

// UserCocok memastikan user aktif, dan bukan VIEWER kalau akan menjadi PM.
func (r *memberRepository) UserCocok(userID uint64, role entity.ProjectRole) (cocok bool, err error) {
	err = r.db.Raw(`SELECT EXISTS (SELECT 1 FROM users WHERE id = ? AND is_active AND deleted_at IS NULL
		AND NOT (system_role = 'VIEWER' AND ? = 'PROJECT_MANAGER'))`, userID, string(role)).Scan(&cocok).Error
	return cocok, err
}

// CalonAnggota mengembalikan user aktif yang belum menjadi anggota aktif project.
func (r *memberRepository) CalonAnggota(projectID uint64) ([]dto.MemberCandidate, error) {
	calon := []dto.MemberCandidate{}
	err := r.db.Raw(`SELECT id, full_name FROM users
		WHERE is_active AND deleted_at IS NULL
		AND id NOT IN (SELECT user_id FROM project_members WHERE project_id = ? AND status = 'ACTIVE')
		ORDER BY full_name, id`, projectID).Scan(&calon).Error
	return calon, err
}

func (r *memberRepository) FindByID(id uint64) (*entity.ProjectMember, error) {
	var member entity.ProjectMember
	err := r.db.Where("id = ?", id).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *memberRepository) FindByProjectAndUser(projectID, userID uint64) (*entity.ProjectMember, error) {
	var member entity.ProjectMember
	err := r.db.Where("project_id = ? AND user_id = ? AND status = 'ACTIVE'", projectID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *memberRepository) FindActiveByProject(projectID uint64) ([]entity.ProjectMember, error) {
	var members []entity.ProjectMember
	err := r.db.Select("project_members.*, users.full_name AS user_name").
		Joins("JOIN users ON users.id = project_members.user_id").
		Where("project_members.project_id = ? AND project_members.status = 'ACTIVE'", projectID).
		Order("project_members.joined_at ASC, project_members.id ASC").
		Find(&members).Error
	return members, err
}

func (r *memberRepository) CountActiveProjectManagers(projectID uint64) (int64, error) {
	var count int64
	err := r.db.Model(&entity.ProjectMember{}).
		Where("project_id = ? AND project_role = 'PROJECT_MANAGER' AND status = 'ACTIVE'", projectID).
		Count(&count).Error
	return count, err
}

func (r *memberRepository) UpdateRole(id uint64, role entity.ProjectRole) error {
	return r.db.Model(&entity.ProjectMember{}).
		Where("id = ?", id).
		Update("project_role", role).Error
}

func (r *memberRepository) ChangeStatus(id uint64, status entity.MemberStatus, changedBy uint64) error {
	return r.db.Model(&entity.ProjectMember{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":            status,
			"status_changed_by": changedBy,
			"status_changed_at": gorm.Expr("now()"),
			"left_at":           gorm.Expr("now()"),
		}).Error
}
