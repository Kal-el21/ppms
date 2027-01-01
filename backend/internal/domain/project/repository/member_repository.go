package repository

import (
	"github.com/Kal-el21/backend/internal/domain/project/dto"
	"github.com/Kal-el21/backend/internal/domain/project/entity"
	"gorm.io/gorm"
)

type MemberRepository interface {
	Tambah(projectID, userID uint64, role entity.ProjectRole, actorID uint64) (*entity.ProjectMember, error)
	PeranUserAktif(userID uint64) (string, error)
	CalonAnggota(projectID uint64) ([]dto.MemberCandidate, error)
	FindByID(id uint64) (*entity.ProjectMember, error)
	FindByProjectAndUser(projectID, userID uint64) (*entity.ProjectMember, error)
	FindActiveByProject(projectID uint64) ([]entity.ProjectMember, error)
	AdaPMLain(projectID, memberID uint64) (bool, error)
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

// PeranUserAktif mengembalikan peran sistem user; kosong kalau tidak ada atau nonaktif.
func (r *memberRepository) PeranUserAktif(userID uint64) (peran string, err error) {
	err = r.db.Raw("SELECT system_role FROM users WHERE id = ? AND is_active AND deleted_at IS NULL", userID).Scan(&peran).Error
	return peran, err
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

// anggotaDenganRoleBerlaku membaca anggota dengan role yang berlaku: VIEWER selalu
// OBSERVER, sama seperti di ProjectContextMiddleware.
func (r *memberRepository) anggotaDenganRoleBerlaku() *gorm.DB {
	return r.db.Select(`project_members.*, users.full_name AS user_name,
		CASE WHEN users.system_role = 'VIEWER' THEN 'OBSERVER' ELSE project_members.project_role END AS project_role`).
		Joins("JOIN users ON users.id = project_members.user_id")
}

func (r *memberRepository) FindByID(id uint64) (*entity.ProjectMember, error) {
	var member entity.ProjectMember
	err := r.anggotaDenganRoleBerlaku().Where("project_members.id = ?", id).First(&member).Error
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
	err := r.anggotaDenganRoleBerlaku().
		Where("project_members.project_id = ? AND project_members.status = 'ACTIVE'", projectID).
		Order("project_members.joined_at ASC, project_members.id ASC").
		Find(&members).Error
	return members, err
}

// AdaPMLain memeriksa apakah project masih punya PM aktif selain anggota itu.
// PM yang akunnya sudah menjadi VIEWER tidak dihitung karena hanya bisa membaca.
func (r *memberRepository) AdaPMLain(projectID, memberID uint64) (ada bool, err error) {
	err = r.db.Raw(`SELECT EXISTS (SELECT 1 FROM project_members m JOIN users u ON u.id = m.user_id
		WHERE m.project_id = ? AND m.id <> ? AND m.project_role = 'PROJECT_MANAGER' AND m.status = 'ACTIVE'
		AND u.system_role <> 'VIEWER')`, projectID, memberID).Scan(&ada).Error
	return ada, err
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
