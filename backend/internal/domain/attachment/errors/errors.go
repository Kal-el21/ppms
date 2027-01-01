package errors

import apperrors "github.com/Kal-el21/backend/internal/shared/errors"

var (
	ErrAttachmentNotFound = apperrors.New(apperrors.ErrNotFound, "attachment not found")
	ErrFileMissing        = apperrors.New(apperrors.ErrNotFound, "attachment file is missing from storage")
	ErrFileTooLarge       = apperrors.New(apperrors.ErrFileTooLarge, "file size exceeds maximum allowed limit of 25MB")
	ErrUnsupportedMime    = apperrors.New(apperrors.ErrUnsupportedFile, "file type is not supported")
	ErrInvalidEntityType  = apperrors.New(apperrors.ErrValidation, "invalid entity type")
	ErrReadOnlyMember     = apperrors.New(apperrors.ErrInsufficientProjectRole, "observers cannot change attachments")
	ErrNotUploader        = apperrors.New(apperrors.ErrResourceNotOwned, "only the uploader, a project manager, or an admin can delete this attachment")
	ErrRequestNotFound    = apperrors.New(apperrors.ErrNotFound, "project request not found")
	ErrRequestLocked      = apperrors.New(apperrors.ErrInvalidStateTransition, "attachments can only be changed while the request is a draft or awaiting revision")
)
