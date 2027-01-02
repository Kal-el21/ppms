package main

import (
	"strings"
	"testing"
	"time"

	brandingentity "github.com/Kal-el21/backend/internal/domain/branding/entity"
	notificationrepo "github.com/Kal-el21/backend/internal/domain/notification/repository"
	notificationservice "github.com/Kal-el21/backend/internal/domain/notification/service"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
)

type rekamEmail chan string

func (r rekamEmail) SendNotification(_, _, html string) error { r <- html; return nil }

type merekUji struct{}

func (merekUji) Current() brandingentity.AppSettings {
	return brandingentity.AppSettings{AppName: "Proyek <Kita>", PrimaryColor: "#047857"}
}

// Judul task atau project ditulis pengguna, jadi tidak boleh menjadi HTML di email orang lain.
// Tautannya juga harus lengkap, karena dibuka dari aplikasi email.
func TestIsiEmailNotifikasiTidakMenjadiHTML(t *testing.T) {
	email := make(rekamEmail, 1)
	svc := notificationservice.NewNotificationService(notificationrepo.NewNotificationRepository(dbTes),
		notificationrepo.NewPreferenceRepository(dbTes), email, userrepo.NewUserRepository(dbTes), merekUji{}, "https://ppms.uji/")
	const jahat = `<a href="https://contoh.invalid">klik</a>`
	if err := svc.Create(notificationservice.CreateNotificationParams{
		UserID: uji.A.Member.ID, Type: "UJI_EMAIL", Title: "Judul " + jahat, Message: "Task " + jahat, ActionURL: `/x"onclick="y`,
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case html := <-email:
		if strings.Contains(html, jahat) || strings.Contains(html, `"onclick=`) {
			t.Errorf("isi dari pengguna menjadi HTML: %s", html)
		}
		if !strings.Contains(html, `href="https://ppms.uji/x`) {
			t.Errorf("tautan email tidak memuat alamat situs: %s", html)
		}
		if !strings.Contains(html, "Proyek &lt;Kita&gt;") || strings.Count(html, "#047857") != 2 || strings.Contains(html, "PPMS") {
			t.Errorf("email tidak memakai nama dan warna instalasi: %s", html)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("email tidak dikirim")
	}
}
