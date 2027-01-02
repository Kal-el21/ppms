package email

import (
	"strings"
	"testing"

	"github.com/Kal-el21/backend/internal/domain/branding/entity"
)

func TestEmailOTPMemakaiIdentitasInstalasi(t *testing.T) {
	isi := renderOTPEmail(entity.AppSettings{AppName: "Proyek <Kita>", CompanyName: "PT Contoh", PrimaryColor: "#047857"}, "Budi", "123456")
	for _, harap := range []string{"Proyek &lt;Kita&gt;", "PT Contoh", "#047857", "123456", "Budi"} {
		if !strings.Contains(isi, harap) {
			t.Errorf("email OTP tidak memuat %q", harap)
		}
	}
	for _, larang := range []string{"PPMS", "<Kita>", "#2563EB", "ZgotmplZ"} {
		if strings.Contains(isi, larang) {
			t.Errorf("email OTP masih memuat %q", larang)
		}
	}
}
