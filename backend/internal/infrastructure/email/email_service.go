package email

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"gopkg.in/gomail.v2"
)

type EmailService interface {
	SendOTP(to string, recipientName string, otp string) error
	SendNotification(to string, subject string, htmlBody string) error
}

// BrandProvider memberi nama dan warna yang dipakai di email.
type BrandProvider interface {
	Current() entity.AppSettings
}

type emailService struct {
	cfg   *configs.Config
	brand BrandProvider
}

// NewEmailService menerima brand nil kalau hanya SendNotification yang dipakai.
func NewEmailService(cfg *configs.Config, brand BrandProvider) EmailService {
	return &emailService{cfg: cfg, brand: brand}
}

func (s *emailService) newDialer() *gomail.Dialer {
	d := gomail.NewDialer(s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPUser, s.cfg.SMTPPassword)
	return d
}

// SendOTP mengirimkan kode OTP 2FA untuk login.
func (s *emailService) SendOTP(to string, recipientName string, otp string) error {
	brand := s.brand.Current()
	subject := "Kode Verifikasi Login " + brand.AppName
	body := renderOTPEmail(brand, recipientName, otp)
	return s.sendHTML(to, subject, body)
}

// SendNotification mengirimkan notifikasi sistem via email
// (dipakai oleh notification service saat channel=EMAIL dan enabled=true).
func (s *emailService) SendNotification(to string, subject string, htmlBody string) error {
	return s.sendHTML(to, subject, htmlBody)
}

func (s *emailService) sendHTML(to, subject, htmlBody string) error {
	if s.cfg.SMTPUser == "" || s.cfg.SMTPPassword == "" {
		// Email tidak dikonfigurasi — log warning tapi tidak error
		// agar fitur lain tidak terblokir saat SMTP belum di-setup
		return fmt.Errorf("email service not configured: SMTP_USER or SMTP_PASSWORD is empty")
	}

	m := gomail.NewMessage()
	m.SetHeader("From", s.cfg.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	return s.newDialer().DialAndSend(m)
}

// renderOTPEmail menghasilkan HTML email OTP dengan nama dan warna instalasi ini.
func renderOTPEmail(brand entity.AppSettings, name, otp string) string {
	const tmpl = `<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"></head>
<body style="margin:0;padding:0;background:#F1F5F9;font-family:'Inter',Arial,sans-serif;">
  <table width="100%" cellpadding="0" cellspacing="0" style="padding:40px 20px;">
    <tr><td align="center">
      <table width="480" style="background:#FFFFFF;border-radius:12px;border:1px solid #E2E8F0;overflow:hidden;">
        <tr>
          <td style="background:{{.Color}};padding:28px 32px;">
            <p style="margin:0;color:white;font-size:20px;font-weight:700;letter-spacing:-0.02em;">{{.AppName}}</p>
            {{if .CompanyName}}<p style="margin:6px 0 0;color:rgba(255,255,255,0.8);font-size:13px;">{{.CompanyName}}</p>{{end}}
          </td>
        </tr>
        <tr>
          <td style="padding:32px;">
            <p style="margin:0 0 8px;font-size:18px;font-weight:600;color:#0F172A;">Kode Verifikasi Login</p>
            <p style="margin:0 0 24px;font-size:14px;color:#64748B;line-height:1.6;">
              Halo {{.Name}}, gunakan kode berikut untuk menyelesaikan login ke {{.AppName}}.
              Kode berlaku selama <strong>10 menit</strong>.
            </p>
            <div style="background:#F8FAFC;border:1px solid #E2E8F0;border-radius:8px;padding:20px;text-align:center;margin-bottom:24px;">
              <p style="margin:0;font-size:36px;font-weight:700;letter-spacing:0.15em;color:{{.Color}};">{{.OTP}}</p>
            </div>
            <p style="margin:0;font-size:12px;color:#94A3B8;line-height:1.5;">
              Jika Anda tidak mencoba login, abaikan email ini.
              Jangan bagikan kode ini kepada siapa pun.
            </p>
          </td>
        </tr>
        <tr>
          <td style="background:#F8FAFC;padding:16px 32px;border-top:1px solid #E2E8F0;">
            <p style="margin:0;font-size:11px;color:#94A3B8;">© {{.Year}} {{if .CompanyName}}{{.CompanyName}}{{else}}{{.AppName}}{{end}}. Email otomatis, tidak perlu dibalas.</p>
          </td>
        </tr>
      </table>
    </td></tr>
  </table>
</body>
</html>`

	t, err := template.New("otp").Parse(tmpl)
	if err != nil {
		return fmt.Sprintf("<p>Kode OTP Anda: <strong>%s</strong></p>", otp)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, map[string]any{
		"Name":        name,
		"OTP":         otp,
		"AppName":     brand.AppName,
		"CompanyName": brand.CompanyName,
		"Color":       brand.PrimaryColor,
		"Year":        time.Now().Year(),
	}); err != nil {
		return fmt.Sprintf("<p>Kode OTP Anda: <strong>%s</strong></p>", otp)
	}

	return buf.String()
}
