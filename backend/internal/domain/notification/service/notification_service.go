package service

import (
	"fmt"
	"html"
	"strings"

	brandingentity "github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/notification/entity"
	"github.com/Kal-el21/backend/internal/domain/notification/repository"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

type CreateNotificationParams struct {
	UserID     uint64
	Type       string
	Title      string
	Message    string
	EntityType string
	EntityID   *uint64
	ActionURL  string
}

// EmailSender interface kecil untuk menghindari circular import
type EmailSender interface {
	SendNotification(to string, subject string, htmlBody string) error
}

// UserEmailProvider interface untuk ambil email & preference user
type UserEmailProvider interface {
	FindByID(id uint64) (*userentity.User, error)
}

// BrandProvider memberi nama dan warna yang dipakai di email.
type BrandProvider interface {
	Current() brandingentity.AppSettings
}

type NotificationService interface {
	Create(params CreateNotificationParams) error
	CreateOncePerDay(params CreateNotificationParams) error
	GetByUserID(userID uint64, page, limit int, unreadOnly bool) ([]entity.Notification, int64, error)
	CountUnread(userID uint64) (int64, error)
	MarkAsRead(id uint64, userID uint64) error
	MarkAllAsRead(userID uint64) error
}

type notificationService struct {
	repo         repository.NotificationRepository
	prefRepo     repository.PreferenceRepository
	emailSender  EmailSender
	userProvider UserEmailProvider
	brand        BrandProvider
	siteURL      string
}

func NewNotificationService(
	repo repository.NotificationRepository,
	prefRepo repository.PreferenceRepository,
	emailSender EmailSender,
	userProvider UserEmailProvider,
	brand BrandProvider,
	siteURL string, // awal tautan di email, misalnya https://ppms.contoh.id
) NotificationService {
	return &notificationService{
		repo:         repo,
		prefRepo:     prefRepo,
		emailSender:  emailSender,
		userProvider: userProvider,
		brand:        brand,
		siteURL:      strings.TrimRight(siteURL, "/"),
	}
}

// Create menghormati notification_preferences: jika user sudah mute type ini,
// notifikasi tidak dibuat sama sekali (bukan dibuat lalu disembunyikan).
func (s *notificationService) Create(params CreateNotificationParams) error {
	enabled, err := s.prefRepo.IsEnabled(params.UserID, params.Type)
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}

	// Simpan notifikasi in-app
	notification := &entity.Notification{
		UserID:         params.UserID,
		Type:           params.Type,
		Title:          params.Title,
		Message:        params.Message,
		EntityType:     params.EntityType,
		EntityID:       params.EntityID,
		ActionURL:      params.ActionURL,
		Channel:        entity.ChannelInApp,
		DeliveryStatus: entity.DeliverySent,
	}

	if err := s.repo.Create(notification); err != nil {
		return err
	}

	// Kirim email jika user mengaktifkan email notification
	go func() {
		user, err := s.userProvider.FindByID(params.UserID)
		if err != nil || !user.EmailNotificationEnabled {
			return
		}

		brand := s.brand.Current()
		htmlBody := fmt.Sprintf(`
			<div style="font-family:Arial,sans-serif;max-width:480px;margin:0 auto;padding:24px;">
				<div style="background:%s;padding:16px 24px;border-radius:8px 8px 0 0;">
					<p style="color:white;font-size:16px;font-weight:700;margin:0;">%s</p>
				</div>
				<div style="background:#fff;border:1px solid #E2E8F0;border-top:none;padding:24px;border-radius:0 0 8px 8px;">
					<p style="font-size:16px;font-weight:600;color:#0F172A;margin:0 0 8px;">%s</p>
					<p style="font-size:14px;color:#64748B;margin:0 0 20px;line-height:1.6;">%s</p>
					<a href="%s" style="display:inline-block;background:%s;color:white;text-decoration:none;padding:10px 20px;border-radius:6px;font-size:13px;font-weight:600;">
						Lihat Detail
					</a>
				</div>
			</div>`,
			brand.PrimaryColor,
			html.EscapeString(brand.AppName),
			// Judul dan pesan memuat teks dari pengguna, misalnya nama task.
			html.EscapeString(params.Title),
			html.EscapeString(params.Message),
			html.EscapeString(s.siteURL+params.ActionURL),
			brand.PrimaryColor,
		)

		_ = s.emailSender.SendNotification(user.Email, params.Title, htmlBody)
	}()

	return nil
}

// CreateOncePerDay melewati notifikasi yang jenis, penerima, dan entity-nya sama kalau hari ini
// sudah dikirim. EntityID wajib diisi.
func (s *notificationService) CreateOncePerDay(params CreateNotificationParams) error {
	sent, err := s.repo.SentToday(params.UserID, params.Type, *params.EntityID)
	if err != nil || sent {
		return err
	}
	return s.Create(params)
}

func (s *notificationService) GetByUserID(userID uint64, page, limit int, unreadOnly bool) ([]entity.Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.FindByUserID(userID, page, limit, unreadOnly)
}

func (s *notificationService) CountUnread(userID uint64) (int64, error) {
	return s.repo.CountUnread(userID)
}

func (s *notificationService) MarkAsRead(id uint64, userID uint64) error {
	return s.repo.MarkAsRead(id, userID)
}

func (s *notificationService) MarkAllAsRead(userID uint64) error {
	return s.repo.MarkAllAsRead(userID)
}
