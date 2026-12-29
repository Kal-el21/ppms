package service

import (
	"errors"

	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"gorm.io/gorm"
)

// OwnershipResolver menentukan project_id yang terasosiasi dengan sebuah
// entity attachment, lalu memvalidasi apakah user adalah member aktif
// project tersebut (atau ADMIN). Ini menutup gap keamanan yang ditandai
// di Phase 4: sebelumnya endpoint /attachments tidak memvalidasi project
// membership sama sekali.
type OwnershipResolver interface {
	ResolveProjectID(entityType string, entityID uint64) (uint64, error)
	// ValidateAccess mengembalikan role project user; kosong untuk ADMIN.
	ValidateAccess(entityType string, entityID uint64, userID uint64, isAdmin bool) (string, error)
}

type ownershipResolver struct {
	db MembershipChecker
}

// MembershipChecker adalah interface kecil untuk menghindari import langsung
// ke domain project (circular dependency risk). Diimplementasikan oleh
// adapter yang membungkus *gorm.DB di main.go.
type MembershipChecker interface {
	GetProjectIDByEntity(entityType string, entityID uint64) (uint64, error)
	IsActiveMember(projectID uint64, userID uint64) (bool, error)
	// ActiveProjectRole mengembalikan role anggota aktif; kosong kalau bukan anggota.
	ActiveProjectRole(projectID uint64, userID uint64) (string, error)
}

func NewOwnershipResolver(checker MembershipChecker) OwnershipResolver {
	return &ownershipResolver{db: checker}
}

func (r *ownershipResolver) ResolveProjectID(entityType string, entityID uint64) (uint64, error) {
	return r.db.GetProjectIDByEntity(entityType, entityID)
}

func (r *ownershipResolver) ValidateAccess(entityType string, entityID uint64, userID uint64, isAdmin bool) (string, error) {
	projectID, err := r.db.GetProjectIDByEntity(entityType, entityID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", apperrors.New(apperrors.ErrNotFound, "related entity not found")
		}
		return "", err
	}

	// ADMIN Override (Permission Evaluation Order #1), setelah entitasnya
	// dipastikan ada dan project-nya belum dihapus.
	if isAdmin {
		return "", nil
	}

	role, err := r.db.ActiveProjectRole(projectID, userID)
	if err != nil {
		return "", err
	}

	if role == "" {
		return "", apperrors.New(apperrors.ErrNotProjectMember, "you are not an active member of the project that owns this resource")
	}

	return role, nil
}
