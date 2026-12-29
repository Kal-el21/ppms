package service

import (
	"errors"

	attachmentservice "github.com/Kal-el21/backend/internal/domain/attachment/service"
	"github.com/Kal-el21/backend/internal/domain/project_request/entity"
	domainerrors "github.com/Kal-el21/backend/internal/domain/project_request/errors"
	"github.com/Kal-el21/backend/internal/domain/project_request/repository"
	"gorm.io/gorm"
)

// requestOwnershipAdapter mengimplementasikan attachmentservice.RequestOwnershipChecker
// menggunakan RequestRepository yang sudah ada (Phase 2), tanpa attachment domain
// perlu import project_request secara langsung di level repository/entity.
type requestOwnershipAdapter struct {
	repo repository.RequestRepository
}

func NewRequestOwnershipAdapter(repo repository.RequestRepository) attachmentservice.RequestOwnershipChecker {
	return &requestOwnershipAdapter{repo: repo}
}

func (a *requestOwnershipAdapter) IsRequestOwner(requestID uint64, userID uint64) (bool, error) {
	request, err := a.find(requestID)
	if err != nil {
		return false, err
	}
	return request.RequesterID == userID, nil
}

func (a *requestOwnershipAdapter) IsRequestDecided(requestID uint64) (bool, error) {
	request, err := a.find(requestID)
	if err != nil {
		return false, err
	}
	return request.Status == entity.StatusApproved || request.Status == entity.StatusRejected, nil
}

func (a *requestOwnershipAdapter) find(requestID uint64) (*entity.ProjectRequest, error) {
	request, err := a.repo.FindByID(requestID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domainerrors.ErrRequestNotFound
	}
	return request, err
}
