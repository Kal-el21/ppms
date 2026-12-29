package errors

type ErrorCode string

const (
	// Permission Denial Codes (Permission Matrix FR-15.02)
	ErrInsufficientSystemRole  ErrorCode = "INSUFFICIENT_SYSTEM_ROLE"
	ErrInsufficientProjectRole ErrorCode = "INSUFFICIENT_PROJECT_ROLE"
	ErrNotProjectMember        ErrorCode = "NOT_PROJECT_MEMBER"
	ErrResourceNotOwned        ErrorCode = "RESOURCE_NOT_OWNED"
	ErrProjectLocked           ErrorCode = "PROJECT_LOCKED"
	ErrLastPMProtection        ErrorCode = "LAST_PM_PROTECTION"
	ErrLastAdminProtection     ErrorCode = "LAST_ADMIN_PROTECTION"
	ErrInvalidStateTransition  ErrorCode = "INVALID_STATE_TRANSITION"

	// General Errors
	ErrNotFound     ErrorCode = "NOT_FOUND"
	ErrValidation   ErrorCode = "VALIDATION_ERROR"
	ErrUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrConflict     ErrorCode = "CONFLICT"
	ErrInternal     ErrorCode = "INTERNAL_ERROR"

	// Tambahan Phase 7 — sebelumnya beberapa handler memakai ErrValidation
	// secara generik untuk kasus ini, sekarang dipisah agar frontend bisa
	// menampilkan pesan yang lebih spesifik per kode.
	ErrRateLimited     ErrorCode = "RATE_LIMITED"
	ErrFileTooLarge    ErrorCode = "FILE_TOO_LARGE"
	ErrUnsupportedFile ErrorCode = "UNSUPPORTED_FILE_TYPE"
	ErrDuplicateEntry  ErrorCode = "DUPLICATE_ENTRY"

	// CSRF gagal tetap 403: sesinya masih sah, jadi frontend tidak perlu refresh token.
	ErrCSRFInvalid ErrorCode = "CSRF_INVALID"
	// ErrPasswordChangeRequired: user wajib mengganti password sebelum memakai endpoint lain.
	ErrPasswordChangeRequired ErrorCode = "PASSWORD_CHANGE_REQUIRED"
)

type AppError struct {
	Code    ErrorCode    `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// FieldError menyebut isian yang ditolak dan aturan yang dilanggar.
// Kalimat untuk pengguna disusun frontend.
type FieldError struct {
	Field string `json:"field"`
	Rule  string `json:"rule"`
	Param string `json:"param,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message}
}
