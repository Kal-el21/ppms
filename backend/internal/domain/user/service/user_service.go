package service

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/Kal-el21/backend/internal/domain/user/dto"
	"github.com/Kal-el21/backend/internal/domain/user/entity"
	domainerrors "github.com/Kal-el21/backend/internal/domain/user/errors"
	"github.com/Kal-el21/backend/internal/domain/user/repository"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	Create(req dto.CreateUserRequest, bcryptCost int) (*entity.User, error)
	GetByID(id uint64) (*entity.User, error)
	GetByEmail(email string) (*entity.User, error)
	GetAll(page, limit int) ([]entity.User, int64, error)
	Update(id uint64, req dto.UpdateUserRequest) (*entity.User, error)
	AssignRole(id uint64, req dto.AssignRoleRequest) (*entity.User, error)
	Deactivate(id uint64, deletedBy uint64) error
	Restore(id uint64) error
	UpdateProfile(id uint64, req dto.UpdateProfileRequest) (*entity.User, error)
	UpdateProfilePhoto(id uint64, objectName string) error
	Toggle2FA(id uint64, enabled bool) error
	ToggleEmailNotification(id uint64, enabled bool) error
	// UpdateLanguage menyimpan pilihan bahasa; string kosong berarti mengikuti bahasa perusahaan.
	UpdateLanguage(id uint64, language string) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Create(req dto.CreateUserRequest, bcryptCost int) (*entity.User, error) {
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.SystemRole = strings.ToUpper(strings.TrimSpace(req.SystemRole))

	if req.FullName == "" {
		return nil, domainerrors.ErrInvalidFullName
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, apperrors.New(apperrors.ErrValidation, "email is invalid")
	}
	if len(req.Password) < 8 {
		return nil, apperrors.New(apperrors.ErrValidation, "password must be at least 8 characters")
	}
	if !isValidSystemRole(req.SystemRole) {
		return nil, apperrors.New(apperrors.ErrValidation, "system role is invalid")
	}

	existing, err := s.repo.FindByEmail(req.Email)
	if err == nil && existing != nil {
		return nil, domainerrors.ErrEmailTaken
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, mapUserPersistenceError(err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrInternal, "failed to hash password")
	}

	user := &entity.User{
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		SystemRole:   entity.SystemRole(req.SystemRole),
		DivisionID:   req.DivisionID,
		IsActive:     true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, mapUserPersistenceError(err)
	}

	return user, nil
}

func isValidSystemRole(role string) bool {
	switch entity.SystemRole(role) {
	case entity.RoleAdmin, entity.RoleUser, entity.RoleViewer:
		return true
	default:
		return false
	}
}

func mapUserPersistenceError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domainerrors.ErrEmailTaken
		case "23503":
			return domainerrors.ErrInvalidDivision
		case "23502", "23514", "22P02":
			return apperrors.New(apperrors.ErrValidation, "user data is invalid")
		case "42703", "42P01":
			return apperrors.New(apperrors.ErrInternal, "database schema is not up to date; please run migrations")
		}
	}
	return err
}

func (s *userService) GetByID(id uint64) (*entity.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainerrors.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *userService) GetByEmail(email string) (*entity.User, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainerrors.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *userService) GetAll(page, limit int) ([]entity.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.FindAll(page, limit)
}

func (s *userService) Update(id uint64, req dto.UpdateUserRequest) (*entity.User, error) {
	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	if err := s.repo.UbahKolom(id, map[string]interface{}{"full_name": req.FullName, "division_id": req.DivisionID}); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *userService) AssignRole(id uint64, req dto.AssignRoleRequest) (*entity.User, error) {
	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	kolom := map[string]interface{}{"system_role": req.SystemRole}
	if req.SystemRole == string(entity.RoleAdmin) {
		if err := s.repo.UbahKolom(id, kolom); err != nil {
			return nil, err
		}
	} else if err := s.cabutAdmin(id, kolom); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *userService) Deactivate(id uint64, deletedBy uint64) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.cabutAdmin(id, map[string]interface{}{"is_active": false, "deleted_by": deletedBy})
}

func (s *userService) cabutAdmin(id uint64, kolom map[string]interface{}) error {
	berhasil, err := s.repo.CabutAdmin(id, kolom)
	if err == nil && !berhasil {
		return domainerrors.ErrLastAdmin
	}
	return err
}

func (s *userService) Restore(id uint64) error {
	return s.repo.Restore(id)
}

func (s *userService) UpdateProfile(id uint64, req dto.UpdateProfileRequest) (*entity.User, error) {
	if strings.TrimSpace(req.FullName) == "" {
		return nil, domainerrors.ErrInvalidFullName
	}

	if _, err := s.GetByID(id); err != nil {
		return nil, err
	}
	if err := s.repo.UbahKolom(id, map[string]interface{}{"full_name": req.FullName}); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *userService) UpdateProfilePhoto(id uint64, objectName string) error {
	if err := s.repo.UpdateField(id, "profile_photo_url", objectName); err != nil {
		return mapUserPersistenceError(err)
	}
	return nil
}

func (s *userService) Toggle2FA(id uint64, enabled bool) error {
	return s.repo.UpdateField(id, "two_fa_enabled", enabled)
}

func (s *userService) UpdateLanguage(id uint64, language string) error {
	if language == "" {
		return s.repo.UpdateField(id, "language", nil)
	}
	return s.repo.UpdateField(id, "language", language)
}

func (s *userService) ToggleEmailNotification(id uint64, enabled bool) error {
	return s.repo.UpdateField(id, "email_notification_enabled", enabled)
}
