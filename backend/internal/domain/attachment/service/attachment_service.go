package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"

	"github.com/Kal-el21/backend/internal/domain/attachment/entity"
	domainerrors "github.com/Kal-el21/backend/internal/domain/attachment/errors"
	"github.com/Kal-el21/backend/internal/domain/attachment/repository"
	"github.com/Kal-el21/backend/internal/domain/attachment/validator"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/google/uuid"
)

type AttachmentService interface {
	Upload(ctx context.Context, file *multipart.FileHeader, entityType string, entityID uint64, uploadedBy uint64, isAdmin bool) (*entity.Attachment, error)
	GetByEntity(entityType string, entityID uint64, userID uint64, isAdmin bool) ([]entity.Attachment, error)
	Download(ctx context.Context, id uint64, userID uint64, isAdmin bool) (*Download, error)
	GetVersionHistory(id uint64, userID uint64, isAdmin bool) ([]entity.Attachment, error)
	Delete(id uint64, deletedBy uint64, isAdmin bool) error
}

// Download adalah lampiran beserta isi berkasnya.
type Download struct {
	Attachment *entity.Attachment
	File       io.ReadCloser
	Size       int64
}

type attachmentService struct {
	repo           repository.AttachmentRepository
	storageClient  *storage.Client
	resolver       OwnershipResolver
	requestChecker RequestOwnershipChecker
}

// RequestOwnershipChecker interface kecil untuk validasi ownership PROJECT_REQUEST
// tanpa circular import ke domain project_request secara langsung.
type RequestOwnershipChecker interface {
	IsRequestOwner(requestID uint64, userID uint64) (bool, error)
	// AttachmentsEditable bernilai false sejak request dikirim untuk direview.
	AttachmentsEditable(requestID uint64) (bool, error)
}

func NewAttachmentService(
	repo repository.AttachmentRepository,
	storageClient *storage.Client,
	resolver OwnershipResolver,
	requestChecker RequestOwnershipChecker,
) AttachmentService {
	return &attachmentService{repo: repo, storageClient: storageClient, resolver: resolver, requestChecker: requestChecker}
}

// checkAccess memvalidasi akses, dengan exception untuk PROJECT_REQUEST
// yang pakai ownership berbasis requester (bukan project membership),
// karena request belum punya project sampai approved.
// Mengembalikan role project user; kosong untuk ADMIN dan PROJECT_REQUEST.
func (s *attachmentService) checkAccess(entityType string, entityID uint64, userID uint64, isAdmin bool) (string, error) {
	if entityType == "PROJECT_REQUEST" {
		if isAdmin {
			return "", nil
		}
		isOwner, err := s.requestChecker.IsRequestOwner(entityID, userID)
		if err != nil {
			return "", err
		}
		if !isOwner {
			return "", apperrors.New(apperrors.ErrResourceNotOwned, "you are not the owner of this project request")
		}
		return "", nil
	}

	return s.resolver.ValidateAccess(entityType, entityID, userID, isAdmin)
}

// checkWrite menambah aturan unggah dan hapus di atas checkAccess: OBSERVER hanya
// membaca, dan lampiran request terkunci setelah diputuskan, juga untuk ADMIN,
// supaya dokumen yang menjadi dasar keputusan tidak berubah.
func (s *attachmentService) checkWrite(entityType string, entityID uint64, userID uint64, isAdmin bool) (string, error) {
	role, err := s.checkAccess(entityType, entityID, userID, isAdmin)
	if err != nil {
		return "", err
	}
	if role == "OBSERVER" {
		return "", domainerrors.ErrReadOnlyMember
	}
	if entityType == "PROJECT_REQUEST" {
		editable, err := s.requestChecker.AttachmentsEditable(entityID)
		if err != nil {
			return "", err
		}
		if !editable {
			return "", domainerrors.ErrRequestLocked
		}
	}
	return role, nil
}

func (s *attachmentService) Upload(ctx context.Context, file *multipart.FileHeader, entityTypeStr string, entityID uint64, uploadedBy uint64, isAdmin bool) (*entity.Attachment, error) {
	if err := validator.ValidateEntityType(entityTypeStr); err != nil {
		return nil, err
	}

	if _, err := s.checkWrite(entityTypeStr, entityID, uploadedBy, isAdmin); err != nil {
		return nil, err
	}

	if err := validator.ValidateFileSize(file.Size); err != nil {
		return nil, err
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// Magic-bytes validation (item Phase 7 #2) — baca 512 byte pertama
	// untuk deteksi MIME type aktual, bukan hanya percaya Content-Type header
	// yang bisa dipalsukan client.
	detectedMime, err := validator.DetectAndValidateMimeType(src, file.Filename)
	if err != nil {
		return nil, err
	}

	// Reset reader ke awal setelah dibaca untuk deteksi (DetectAndValidateMimeType
	// membaca beberapa byte pertama, file perlu di-seek balik sebelum upload)
	if _, err := src.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("failed to reset file reader: %w", err)
	}

	newVersion, err := s.repo.NextVersion(entity.EntityType(entityTypeStr), entityID, file.Filename)
	if err != nil {
		return nil, err
	}

	// Nama asli hanya disimpan di database; nama objek acak.
	objectName := fmt.Sprintf("%s/%d/%s", entityTypeStr, entityID, uuid.New().String())

	if err := s.storageClient.Upload(ctx, objectName, src, file.Size, detectedMime); err != nil {
		return nil, err
	}

	attachment := &entity.Attachment{
		UploadedBy:   uploadedBy,
		EntityType:   entity.EntityType(entityTypeStr),
		EntityID:     entityID,
		Version:      newVersion,
		FileName:     objectName,
		OriginalName: file.Filename,
		FilePath:     objectName,
		FileSize:     file.Size,
		MimeType:     detectedMime,
	}

	if err := s.repo.Create(attachment); err != nil {
		_ = s.storageClient.Delete(context.WithoutCancel(ctx), objectName)
		return nil, err
	}

	return attachment, nil
}

func (s *attachmentService) GetByEntity(entityTypeStr string, entityID uint64, userID uint64, isAdmin bool) ([]entity.Attachment, error) {
	if err := validator.ValidateEntityType(entityTypeStr); err != nil {
		return nil, err
	}

	if _, err := s.checkAccess(entityTypeStr, entityID, userID, isAdmin); err != nil {
		return nil, err
	}

	return s.repo.FindByEntity(entity.EntityType(entityTypeStr), entityID)
}

// Download memeriksa akses lalu membuka berkasnya. Pemanggil wajib menutup File.
func (s *attachmentService) Download(ctx context.Context, id uint64, userID uint64, isAdmin bool) (*Download, error) {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return nil, domainerrors.ErrAttachmentNotFound
	}

	if _, err := s.checkAccess(string(attachment.EntityType), attachment.EntityID, userID, isAdmin); err != nil {
		return nil, err
	}

	file, size, err := s.storageClient.Open(ctx, attachment.FilePath)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, domainerrors.ErrFileMissing
	}
	if err != nil {
		return nil, err
	}

	return &Download{Attachment: attachment, File: file, Size: size}, nil
}

func (s *attachmentService) GetVersionHistory(id uint64, userID uint64, isAdmin bool) ([]entity.Attachment, error) {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return nil, domainerrors.ErrAttachmentNotFound
	}

	if _, err := s.checkAccess(string(attachment.EntityType), attachment.EntityID, userID, isAdmin); err != nil {
		return nil, err
	}

	return s.repo.FindVersionHistory(attachment.EntityType, attachment.EntityID, attachment.OriginalName)
}

func (s *attachmentService) Delete(id uint64, deletedBy uint64, isAdmin bool) error {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return domainerrors.ErrAttachmentNotFound
	}

	role, err := s.checkWrite(string(attachment.EntityType), attachment.EntityID, deletedBy, isAdmin)
	if err != nil {
		return err
	}
	if !isAdmin && role != "PROJECT_MANAGER" && attachment.UploadedBy != deletedBy {
		return domainerrors.ErrNotUploader
	}

	// Berkas dihapus setelah database, supaya penghapusan yang ditolak tidak
	// meninggalkan lampiran tanpa berkas.
	if err := s.repo.Delete(attachment, deletedBy); err != nil {
		return err
	}
	_ = s.storageClient.Delete(context.Background(), attachment.FilePath)
	return nil
}
