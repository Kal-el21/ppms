package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/domain/auth/dto"
	"github.com/Kal-el21/backend/internal/domain/auth/entity"
	domainerrors "github.com/Kal-el21/backend/internal/domain/auth/errors"
	"github.com/Kal-el21/backend/internal/domain/auth/jwt"
	"github.com/Kal-el21/backend/internal/domain/auth/repository"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/Kal-el21/backend/internal/shared/logger"
	"golang.org/x/crypto/bcrypt"
	gormerrors "gorm.io/gorm"
)

// EmailSenderIface adalah interface kecil untuk dependency injection email
// ke dalam auth service, tanpa circular import ke infrastructure/email package.
// Nama sengaja menggunakan suffix "Iface" untuk membedakan dari package name.
type EmailSenderIface interface {
	SendOTP(to string, recipientName string, language *string, otp string) error
}

type AuthService interface {
	Login(req dto.LoginRequest, ipAddress, deviceInfo string) (*LoginResult, error)
	VerifyOTPAndLogin(req dto.VerifyOTPRequest, ipAddress, deviceInfo string) (*LoginResult, error)
	ResendOTP(req dto.ResendOTPRequest) error
	RefreshToken(req dto.RefreshTokenRequest) (*RefreshResult, error)
	Logout(req dto.LogoutRequest) error
	ChangePassword(userID uint64, req dto.ChangePasswordRequest) error
	RevokeAllSessions(userID uint64, reason string) error
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	User         dto.UserSummary
	// OTPSessionToken terisi kalau login masih menunggu OTP; token dan User belum ada.
	OTPSessionToken string
}

// RefreshResult kosong kalau token yang sama baru saja dirotasi request lain.
type RefreshResult struct {
	AccessToken  string
	RefreshToken string
}

type authService struct {
	userRepo    userrepo.UserRepository
	sessionRepo repository.SessionRepository
	otpRepo     repository.OTPRepository
	otpSessions *OTPSessionStore
	emailSvc    EmailSenderIface // gunakan tipe lokal, bukan package.Type
	cfg         *configs.Config
}

func NewAuthService(
	userRepo userrepo.UserRepository,
	sessionRepo repository.SessionRepository,
	otpRepo repository.OTPRepository,
	otpSessions *OTPSessionStore,
	emailSvc EmailSenderIface,
	cfg *configs.Config,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		otpRepo:     otpRepo,
		otpSessions: otpSessions,
		emailSvc:    emailSvc,
		cfg:         cfg,
	}
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func generateOTPCode() (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", (int(b[0])<<16|int(b[1])<<8|int(b[2]))%1000000), nil
}

// Login memeriksa email dan password. Kalau 2FA aktif, hasilnya hanya OTPSessionToken dan sesi
// baru dibuat di VerifyOTPAndLogin.
func (s *authService) Login(req dto.LoginRequest, ipAddress, deviceInfo string) (*LoginResult, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gormerrors.ErrRecordNotFound) {
			return nil, domainerrors.ErrInvalidCredentials
		}
		return nil, err
	}

	if !user.IsActive {
		logger.Log.Warn().
			Uint64("user_id", user.ID).
			Str("email", user.Email).
			Msg("auth: login attempt for inactive user")
		return nil, domainerrors.ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		logger.Log.Warn().
			Uint64("user_id", user.ID).
			Str("email", user.Email).
			Err(err).
			Msg("auth: invalid password")
		return nil, domainerrors.ErrInvalidCredentials
	}

	if !user.TwoFAEnabled {
		return s.createSessionAndTokens(user, ipAddress, deviceInfo)
	}

	otpCode, err := generateOTPCode()
	if err != nil {
		return nil, err
	}

	otpHash, err := bcrypt.GenerateFromPassword([]byte(otpCode), 10)
	if err != nil {
		return nil, err
	}

	otpRecord := &entity.OTPToken{
		UserID:    user.ID,
		TokenHash: string(otpHash),
		Purpose:   entity.OTPLogin,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		IPAddress: ipAddress,
	}
	if err := s.otpRepo.Create(otpRecord); err != nil {
		return nil, err
	}

	go func() {
		_ = s.emailSvc.SendOTP(user.Email, user.FullName, user.Language, otpCode)
	}()

	sessionToken, err := s.otpSessions.Create(user.ID, user.TokenVersion, 15*time.Minute)
	if err != nil {
		return nil, err
	}

	return &LoginResult{OTPSessionToken: sessionToken}, nil
}

func (s *authService) VerifyOTPAndLogin(req dto.VerifyOTPRequest, ipAddress, deviceInfo string) (*LoginResult, error) {
	otpSesi, ok := s.otpSessions.Consume(req.OTPSessionToken)
	if !ok {
		return nil, apperrors.New(apperrors.ErrUnauthorized, "otp session expired or invalid, please login again")
	}
	userID := otpSesi.UserID

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, domainerrors.ErrInvalidCredentials
	}

	// Password diganti, semua perangkat dikeluarkan, atau akun dinonaktifkan
	// setelah langkah 1: login ini tidak boleh diselesaikan.
	if !user.IsActive || user.TokenVersion != otpSesi.TokenVersion {
		return nil, apperrors.New(apperrors.ErrUnauthorized, "otp session expired or invalid, please login again")
	}

	otpRecord, err := s.otpRepo.FindActiveByUserAndPurpose(userID, entity.OTPLogin)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrUnauthorized, "otp expired or already used")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(otpRecord.TokenHash), []byte(req.OTPCode)); err != nil {
		return nil, apperrors.New(apperrors.ErrUnauthorized, "invalid otp code")
	}

	if err := s.otpRepo.MarkUsed(otpRecord.ID); err != nil {
		return nil, err
	}

	return s.createSessionAndTokens(user, ipAddress, deviceInfo)
}

func (s *authService) ResendOTP(req dto.ResendOTPRequest) error {
	otpSesi, ok := s.otpSessions.Peek(req.OTPSessionToken)
	if !ok {
		return apperrors.New(apperrors.ErrUnauthorized, "otp session expired, please login again")
	}

	user, err := s.userRepo.FindByID(otpSesi.UserID)
	if err != nil {
		return err
	}
	if !user.IsActive || user.TokenVersion != otpSesi.TokenVersion {
		return apperrors.New(apperrors.ErrUnauthorized, "otp session expired, please login again")
	}

	otpCode, err := generateOTPCode()
	if err != nil {
		return err
	}

	otpHash, err := bcrypt.GenerateFromPassword([]byte(otpCode), 10)
	if err != nil {
		return err
	}

	otpRecord := &entity.OTPToken{
		UserID:    otpSesi.UserID,
		TokenHash: string(otpHash),
		Purpose:   entity.OTPLogin,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := s.otpRepo.Create(otpRecord); err != nil {
		return err
	}

	go func() {
		_ = s.emailSvc.SendOTP(user.Email, user.FullName, user.Language, otpCode)
	}()

	return nil
}

func (s *authService) RefreshToken(req dto.RefreshTokenRequest) (*RefreshResult, error) {
	if _, err := jwt.ValidateRefreshToken(req.RefreshToken, s.cfg.JWTRefreshSecret); err != nil {
		return nil, domainerrors.ErrInvalidToken
	}

	tokenHash := hashToken(req.RefreshToken)
	session, err := s.sessionRepo.FindByRefreshTokenHash(tokenHash)
	if err != nil {
		if errors.Is(err, gormerrors.ErrRecordNotFound) {
			return nil, domainerrors.ErrSessionRevoked
		}
		return nil, err
	}

	user, err := s.userRepo.FindByID(session.UserID)
	if err != nil {
		if errors.Is(err, gormerrors.ErrRecordNotFound) {
			return nil, domainerrors.ErrInvalidToken
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, domainerrors.ErrUserInactive
	}

	// Sesi dari versi token lama (mis. rotasi yang berbalapan dengan pencabutan
	// semua sesi) tidak boleh dipakai lagi.
	if session.TokenVersion != user.TokenVersion {
		return nil, domainerrors.ErrSessionRevoked
	}

	// Token sama baru saja dipakai tab lain; browser sudah memegang cookie penggantinya.
	if session.RevokedAt != nil {
		return &RefreshResult{}, nil
	}

	newAccessToken, err := jwt.GenerateAccessToken(user.ID, string(user.SystemRole), user.DivisionID, user.TokenVersion, s.cfg.JWTAccessSecret, s.cfg.JWTAccessExpiryMinutes)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := jwt.GenerateRefreshToken(user.ID, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiryDays)
	if err != nil {
		return nil, err
	}

	newSession := &entity.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: hashToken(newRefreshToken),
		TokenVersion:     user.TokenVersion,
		DeviceInfo:       session.DeviceInfo,
		IPAddress:        session.IPAddress,
		ExpiresAt:        time.Now().AddDate(0, 0, s.cfg.JWTRefreshExpiryDays),
	}

	rotated, err := s.sessionRepo.Rotate(session.ID, newSession)
	if err != nil {
		return nil, err
	}
	if !rotated {
		// Didahului request lain: tab lain yang merotasi, atau logout yang mencabutnya.
		if _, err := s.sessionRepo.FindByRefreshTokenHash(tokenHash); err != nil {
			if errors.Is(err, gormerrors.ErrRecordNotFound) {
				return nil, domainerrors.ErrSessionRevoked
			}
			return nil, err
		}
		return &RefreshResult{}, nil
	}

	return &RefreshResult{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *authService) Logout(req dto.LogoutRequest) error {
	tokenHash := hashToken(req.RefreshToken)
	session, err := s.sessionRepo.FindByRefreshTokenHash(tokenHash)
	if err != nil {
		if errors.Is(err, gormerrors.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	return s.sessionRepo.RevokeByID(session.ID, "logout")
}

func (s *authService) ChangePassword(userID uint64, req dto.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return domainerrors.ErrWrongOldPassword
	}

	// Tag validate di DTO tidak dibaca Gin, jadi syarat password baru dicek di sini.
	if len(req.NewPassword) < 8 || req.NewPassword == req.OldPassword {
		return domainerrors.ErrWeakNewPassword
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), s.cfg.BcryptCost)
	if err != nil {
		return err
	}

	berhasil, err := s.userRepo.GantiPassword(userID, user.PasswordHash, string(newHash))
	if err != nil {
		return err
	}
	if !berhasil {
		return domainerrors.ErrWrongOldPassword
	}

	return s.sessionRepo.RevokeAllByUserID(userID, "password_changed")
}

func (s *authService) RevokeAllSessions(userID uint64, reason string) error {
	// Naikkan versi token supaya access token yang sudah terbit ikut ditolak.
	if err := s.userRepo.UpdateField(userID, "token_version", gormerrors.Expr("token_version + 1")); err != nil {
		return err
	}
	return s.sessionRepo.RevokeAllByUserID(userID, reason)
}

func (s *authService) createSessionAndTokens(user *userentity.User, ipAddress, deviceInfo string) (*LoginResult, error) {
	accessToken, err := jwt.GenerateAccessToken(user.ID, string(user.SystemRole), user.DivisionID, user.TokenVersion, s.cfg.JWTAccessSecret, s.cfg.JWTAccessExpiryMinutes)
	if err != nil {
		return nil, err
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.ID, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiryDays)
	if err != nil {
		return nil, err
	}

	session := &entity.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: hashToken(refreshToken),
		TokenVersion:     user.TokenVersion,
		DeviceInfo:       deviceInfo,
		IPAddress:        ipAddress,
		ExpiresAt:        time.Now().AddDate(0, 0, s.cfg.JWTRefreshExpiryDays),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserSummary{
			ID:                 user.ID,
			FullName:           user.FullName,
			Email:              user.Email,
			SystemRole:         string(user.SystemRole),
			DivisionID:         user.DivisionID,
			MustChangePassword: user.MustChangePassword,
			Language:           user.Language,
		},
	}, nil
}
