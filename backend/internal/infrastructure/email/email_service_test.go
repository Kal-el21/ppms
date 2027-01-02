package email

import (
	"strings"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/branding/entity"
)

func TestEmailOTPMemakaiIdentitasInstalasi(t *testing.T) {
	for bahasa, khas := range map[string][]string{
		"id": {"Kode Verifikasi Login Proyek <Kita>", "Halo Budi", "10 menit", "tidak perlu dibalas"},
		"en": {"Login Verification Code Proyek <Kita>", "Hello Budi", "10 minutes", "do not reply"},
	} {
		subjek, isi := renderOTPEmail(entity.AppSettings{AppName: "Proyek <Kita>", CompanyName: "PT Contoh", PrimaryColor: "#047857"}, bahasa, "Budi", "123456")
		if subjek != khas[0] {
			t.Errorf("%s: subjek = %q, harap %q", bahasa, subjek, khas[0])
		}
		for _, harap := range append([]string{"Proyek &lt;Kita&gt;", "PT Contoh", "#047857", "123456"}, khas[1:]...) {
			if !strings.Contains(isi, harap) {
				t.Errorf("%s: email OTP tidak memuat %q", bahasa, harap)
			}
		}
		for _, larang := range []string{"PPMS", "<Kita>", "#2563EB", "ZgotmplZ"} {
			if strings.Contains(isi, larang) {
				t.Errorf("%s: email OTP masih memuat %q", bahasa, larang)
			}
		}
	}
}
