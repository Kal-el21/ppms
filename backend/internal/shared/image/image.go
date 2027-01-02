// Package image mengunggah dan menyajikan gambar yang tampil di aplikasi: foto profil, logo, dan ikon.
package image

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"

	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/Kal-el21/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SVG sengaja tidak ada karena bisa memuat skrip.
var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Upload menyimpan gambar dari isian form ke folder di penyimpanan dan mengembalikan nama objeknya.
func Upload(c *gin.Context, client *storage.Client, field, folder string, maxMB int64) (string, error) {
	file, err := c.FormFile(field)
	if err != nil {
		return "", apperrors.New(apperrors.ErrValidation, field+" file is required")
	}
	if file.Size > maxMB<<20 {
		return "", apperrors.New(apperrors.ErrFileTooLarge, fmt.Sprintf("image exceeds %dMB limit", maxMB))
	}

	src, err := file.Open()
	if err != nil {
		return "", apperrors.New(apperrors.ErrInternal, "failed to open file")
	}
	defer src.Close()

	// Jenisnya ditentukan dari isi berkas, bukan dari Content-Type kiriman browser.
	head, err := io.ReadAll(io.LimitReader(src, 512))
	if err != nil {
		return "", err
	}
	contentType := http.DetectContentType(head)
	ext, ok := allowedTypes[contentType]
	if !ok {
		return "", apperrors.New(apperrors.ErrUnsupportedFile, "image must be JPG, PNG, or WebP")
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	objectName := fmt.Sprintf("%s/%s%s", folder, uuid.NewString(), ext)
	if err := client.Upload(c.Request.Context(), objectName, src, file.Size, contentType); err != nil {
		return "", apperrors.New(apperrors.ErrInternal, "failed to upload image; please verify object storage is available")
	}
	return objectName, nil
}

// Serve mengirim gambar, atau 404 kalau belum pernah diunggah.
// cacheScope berisi "public" atau "private".
func Serve(c *gin.Context, client *storage.Client, objectName *string, cacheScope string) {
	notFound := apperrors.New(apperrors.ErrNotFound, "image not found")
	if objectName == nil {
		response.Error(c, notFound)
		return
	}
	file, size, err := client.Open(c.Request.Context(), *objectName)
	if errors.Is(err, storage.ErrNotFound) {
		err = notFound
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	defer file.Close()

	contentType := "application/octet-stream"
	for t, ext := range allowedTypes {
		if path.Ext(*objectName) == ext {
			contentType = t
		}
	}
	c.DataFromReader(http.StatusOK, size, contentType, file, map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Cache-Control":          cacheScope + ", max-age=86400",
	})
}
