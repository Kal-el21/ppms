package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	attachmententity "github.com/Kal-el21/backend/internal/domain/attachment/entity"
	requestentity "github.com/Kal-el21/backend/internal/domain/project_request/entity"
	"github.com/Kal-el21/backend/internal/shared/cookie"
)

// unggah mengirim berkas berjenis tidak didukung. Yang berhak mendapat 400 karena
// jenis berkasnya, yang tidak berhak ditolak lebih dulu.
func unggah(t *testing.T, u userUji, tipe string, id uint64) *httptest.ResponseRecorder {
	t.Helper()
	return unggahIsi(t, u, tipe, id, "\x1f\x8b\x08uji")
}

func unggahIsi(t *testing.T, u userUji, tipe string, id uint64, berkas string) *httptest.ResponseRecorder {
	t.Helper()
	return unggahBerkas(t, u, tipe, id, "uji", berkas)
}

func unggahBerkas(t *testing.T, u userUji, tipe string, id uint64, nama, berkas string) *httptest.ResponseRecorder {
	t.Helper()
	return kirimBerkas(t, u, "/api/v1/attachments", map[string]string{"entity_type": tipe, "entity_id": fmt.Sprint(id)}, nama, berkas)
}

func kirimBerkas(t *testing.T, u userUji, path string, kolom map[string]string, nama, berkas string) *httptest.ResponseRecorder {
	t.Helper()
	var isi bytes.Buffer
	form := multipart.NewWriter(&isi)
	for k, v := range kolom {
		form.WriteField(k, v)
	}
	f, err := form.CreateFormFile("file", nama)
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(f, berkas)
	form.Close()

	req := httptest.NewRequest(http.MethodPost, path, &isi)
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

// Lampiran request hanya berubah selama masih draft atau diminta revisi, termasuk oleh ADMIN.
func TestLampiranRequestTerkunciSejakDikirim(t *testing.T) {
	for _, status := range []requestentity.RequestStatus{
		requestentity.StatusSubmitted, requestentity.StatusUnderReview, requestentity.StatusRevised,
		requestentity.StatusApproved, requestentity.StatusRejected,
	} {
		id := requestUji(t, status)
		path := lampiranUji(t, "PROJECT_REQUEST", id, uji.User.ID)
		for _, u := range []userUji{uji.User, uji.Admin} {
			label := fmt.Sprintf("%s pada request %s", u.Peran, status)
			harapIsi(t, unggah(t, u, "PROJECT_REQUEST", id), http.StatusBadRequest, "INVALID_STATE_TRANSITION", "unggah oleh "+label)
			harapKode(t, hapusLampiran(t, u, path), http.StatusBadRequest, "hapus oleh "+label)
			harapKode(t, panggil(t, tokenUntuk(t, u), http.MethodGet, path+"/versions", nil), http.StatusOK, "lihat oleh "+label)
		}
	}

	for _, status := range []requestentity.RequestStatus{requestentity.StatusDraft, requestentity.StatusRevisionRequested} {
		id := requestUji(t, status)
		harapKode(t, unggahIsi(t, uji.User, "PROJECT_REQUEST", id, "berkas teks"), http.StatusCreated, "unggah saat "+string(status))
		harapKode(t, unggah(t, uji.A.PM, "PROJECT_REQUEST", id), http.StatusForbidden, "unggah oleh bukan pemilik")
		harapKode(t, hapusLampiran(t, uji.User, lampiranUji(t, "PROJECT_REQUEST", id, uji.User.ID)), http.StatusOK, "hapus saat "+string(status))
	}
	harapKode(t, unggah(t, uji.Admin, "PROJECT_REQUEST", 999999), http.StatusNotFound, "unggah ke request yang tidak ada")
}

// Request yang dikirim tepat di antara pengecekan dan penyimpanan tetap mengunci lampiran.
func TestLampiranRequestTerkunciSaatDikirimBersamaan(t *testing.T) {
	jumlah := func(id uint64) (n int64) {
		dbTes.Table("attachments").Where("entity_type = 'PROJECT_REQUEST' AND entity_id = ? AND deleted_at IS NULL", id).Count(&n)
		return n
	}
	for nama, aksi := range map[string]func(id uint64, path string) *httptest.ResponseRecorder{
		"unggah": func(id uint64, _ string) *httptest.ResponseRecorder {
			return unggahIsi(t, uji.User, "PROJECT_REQUEST", id, "berkas teks")
		},
		"hapus": func(_ uint64, path string) *httptest.ResponseRecorder { return hapusLampiran(t, uji.User, path) },
	} {
		t.Run(nama, func(t *testing.T) {
			id := requestUji(t, requestentity.StatusDraft)
			path := lampiranUji(t, "PROJECT_REQUEST", id, uji.User.ID)
			kirim := dbTes.Begin()
			defer kirim.Rollback()
			if err := kirim.Exec("UPDATE project_requests SET status = 'UNDER_REVIEW' WHERE id = ?", id).Error; err != nil {
				t.Fatal(err)
			}
			var w *httptest.ResponseRecorder
			var wg sync.WaitGroup
			wg.Go(func() { w = aksi(id, path) })
			menunggu := tungguTertahan(1)
			kirim.Commit()
			wg.Wait()
			if menunggu < 1 {
				t.Errorf("%s tidak menunggu pengiriman yang sedang disimpan", nama)
			}
			harapIsi(t, w, http.StatusBadRequest, "INVALID_STATE_TRANSITION", nama)
			if n := jumlah(id); n != 1 {
				t.Errorf("lampiran = %d, harap tetap 1", n)
			}
		})
	}
}

// Request yang dihapus di tengah unggah tidak menerima lampiran lagi.
func TestLampiranDitolakSaatRequestDihapusBersamaan(t *testing.T) {
	id := requestUji(t, requestentity.StatusDraft)
	hapus := dbTes.Begin()
	defer hapus.Rollback()
	if err := hapus.Exec("UPDATE project_requests SET deleted_at = now() WHERE id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	var w *httptest.ResponseRecorder
	var wg sync.WaitGroup
	wg.Go(func() { w = unggahIsi(t, uji.User, "PROJECT_REQUEST", id, "berkas teks") })
	menunggu := tungguTertahan(1)
	hapus.Commit()
	wg.Wait()
	if menunggu < 1 {
		t.Fatal("unggah tidak menunggu penghapusan request")
	}
	harapKode(t, w, http.StatusNotFound, "unggah ke request yang baru dihapus")
}
