package errors

import apperrors "github.com/Kal-el21/backend/internal/shared/errors"

var (
	ErrHandoverNotFound    = apperrors.New(apperrors.ErrNotFound, "handover not found")
	ErrVersionMismatch     = apperrors.New(apperrors.ErrConflict, "handover has been modified by another process, please refresh")
	ErrInvalidStatusChange = apperrors.New(apperrors.ErrInvalidStateTransition, "handover status cannot be changed from its current state")
	ErrNotReceiver         = apperrors.New(apperrors.ErrResourceNotOwned, "only the receiver can confirm this handover")
	ErrReceiverNotMember   = apperrors.New(apperrors.ErrValidation, "receiver must be an active member of this project")
	ErrObserverCannotClaim = apperrors.New(apperrors.ErrInsufficientProjectRole, "observers can only confirm handovers addressed to them")
	ErrReceiverIsSender    = apperrors.New(apperrors.ErrValidation, "receiver cannot be the sender")
)
