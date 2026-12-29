package main

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	attachmententity "github.com/Kal-el21/backend/internal/domain/attachment/entity"
	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
	"github.com/Kal-el21/backend/internal/shared/cookie"
)

// unggah mengirim berkas berjenis tidak didukung. Yang berhak mendapat 400 karena
// jenis berkasnya, yang tidak berhak ditolak lebih dulu, jadi MinIO tidak dibutuhkan.
func unggah(t *testing.T, u userUji, tipe string, id uint64) *httptest.ResponseRecorder {
	t.Helper()
	var isi bytes.Buffer
	form := multipart.NewWriter(&isi)
	form.WriteField("entity_type", tipe)
	form.WriteField("entity_id", fmt.Sprint(id))
	f, err := form.CreateFormFile("file", "uji.gz")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte("\x1f\x8b\x08uji"))
	form.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/attachments", &isi)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tokenUntuk(t, u))
	req.AddCookie(&http.Cookie{Name: cookie.CSRFTokenCookie, Value: csrfUji})
	req.Header.Set("X-CSRF-Token", csrfUji)
	w := httptest.NewRecorder()
	routerTes.ServeHTTP(w, req)
	return w
}

func harapIsi(t *testing.T, w *httptest.ResponseRecorder, kode int, kodeError, konteks string) {
	t.Helper()
	harapKode(t, w, kode, konteks)
	if !bytes.Contains(w.Body.Bytes(), []byte(kodeError)) {
		t.Errorf("%s: harap %s; body: %s", konteks, kodeError, w.Body.String())
	}
}

func lampiranUji(t *testing.T, tipe attachmententity.EntityType, id, pengunggah uint64) string {
	t.Helper()
	a := attachmententity.Attachment{UploadedBy: pengunggah, EntityType: tipe, EntityID: id, Version: 1,
		FileName: "uji", OriginalName: "uji.pdf", FilePath: "uji/tidak-ada", FileSize: 1, MimeType: "application/pdf"}
	if err := dbTes.Create(&a).Error; err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("/api/v1/attachments/%d", a.ID)
}

func hapusLampiran(t *testing.T, u userUji, path string) *httptest.ResponseRecorder {
	t.Helper()
	return panggil(t, tokenUntuk(t, u), http.MethodDelete, path, nil)
}

// OBSERVER hanya membaca; lampiran dihapus oleh pengunggahnya, PM, atau ADMIN.
func TestAturanLampiranProject(t *testing.T) {
	observer := uji.User
	if err := dbTes.Exec(`INSERT INTO project_members (project_id, user_id, project_role, status) VALUES (?, ?, 'OBSERVER', 'ACTIVE')`,
		uji.A.ID, observer.ID).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		dbTes.Exec("DELETE FROM project_members WHERE project_id = ? AND user_id = ?", uji.A.ID, observer.ID)
	})

	for _, k := range []struct {
		tipe string
		id   uint64
	}{{"PROJECT", uji.A.ID}, {"TASK", uji.A.TaskID}} {
		harapIsi(t, unggah(t, observer, k.tipe, k.id), http.StatusForbidden, "INSUFFICIENT_PROJECT_ROLE", "OBSERVER mengunggah ke "+k.tipe)
		harapIsi(t, unggah(t, uji.A.Member, k.tipe, k.id), http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "MEMBER mengunggah ke "+k.tipe)
	}
	harapIsi(t, unggah(t, uji.Admin, "PROJECT", uji.A.ID), http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "ADMIN mengunggah")

	milikPM := lampiranUji(t, "PROJECT", uji.A.ID, uji.A.PM.ID)
	harapKode(t, panggil(t, tokenUntuk(t, observer), http.MethodGet, milikPM+"/versions", nil), http.StatusOK, "OBSERVER melihat")
	harapKode(t, hapusLampiran(t, uji.A.Member, milikPM), http.StatusForbidden, "MEMBER menghapus milik PM")

	// Pengunggah yang sekarang OBSERVER tidak bisa menghapus miliknya lagi.
	milikObserver := lampiranUji(t, "PROJECT", uji.A.ID, observer.ID)
	harapKode(t, hapusLampiran(t, observer, milikObserver), http.StatusForbidden, "OBSERVER menghapus miliknya")

	milikMember := lampiranUji(t, "PROJECT", uji.A.ID, uji.A.Member.ID)
	harapKode(t, hapusLampiran(t, uji.A.Member, milikMember), http.StatusOK, "MEMBER menghapus miliknya")
	harapKode(t, hapusLampiran(t, uji.A.PM, milikObserver), http.StatusOK, "PM menghapus milik orang lain")
	harapKode(t, hapusLampiran(t, uji.Admin, milikPM), http.StatusOK, "ADMIN menghapus milik orang lain")
}

// Lampiran request yang sudah diputuskan tidak berubah lagi, termasuk oleh ADMIN.
func TestLampiranRequestTerkunciSetelahDiputuskan(t *testing.T) {
	for _, status := range []requestentity.RequestStatus{requestentity.StatusApproved, requestentity.StatusRejected} {
		id := requestUji(t, status)
		path := lampiranUji(t, "PROJECT_REQUEST", id, uji.User.ID)
		for _, u := range []userUji{uji.User, uji.Admin} {
			label := fmt.Sprintf("%s pada request %s", u.Peran, status)
			harapIsi(t, unggah(t, u, "PROJECT_REQUEST", id), http.StatusBadRequest, "INVALID_STATE_TRANSITION", "unggah oleh "+label)
			harapKode(t, hapusLampiran(t, u, path), http.StatusBadRequest, "hapus oleh "+label)
			harapKode(t, panggil(t, tokenUntuk(t, u), http.MethodGet, path+"/versions", nil), http.StatusOK, "lihat oleh "+label)
		}
	}

	id := requestUji(t, requestentity.StatusUnderReview)
	harapIsi(t, unggah(t, uji.User, "PROJECT_REQUEST", id), http.StatusBadRequest, "UNSUPPORTED_FILE_TYPE", "unggah sebelum diputuskan")
	harapKode(t, unggah(t, uji.A.PM, "PROJECT_REQUEST", id), http.StatusForbidden, "unggah oleh bukan pemilik")
	harapKode(t, hapusLampiran(t, uji.User, lampiranUji(t, "PROJECT_REQUEST", id, uji.User.ID)), http.StatusOK, "hapus sebelum diputuskan")
	harapKode(t, unggah(t, uji.Admin, "PROJECT_REQUEST", 999999), http.StatusNotFound, "unggah ke request yang tidak ada")
}
