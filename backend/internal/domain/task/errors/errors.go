package errors

import apperrors "github.com/Kal-el21/backend/internal/shared/errors"

var (
	ErrTaskNotFound     = apperrors.New(apperrors.ErrNotFound, "task not found")
	ErrVersionMismatch  = apperrors.New(apperrors.ErrConflict, "task has been modified by another process, please refresh")
	ErrNotAssigned      = apperrors.New(apperrors.ErrInsufficientProjectRole, "only assigned members can update this task")
	ErrInvalidProgress  = apperrors.New(apperrors.ErrValidation, "progress must be between 0 and 100")
	ErrDoneProgress     = apperrors.NewField(apperrors.ErrValidation, "progress", "gte", "100", "progress of a completed task must stay 100")
	ErrInvalidMilestone = apperrors.NewField(apperrors.ErrValidation, "milestone_id", "exists", "", "milestone not found in this project")
	ErrInvalidAssignee  = apperrors.NewField(apperrors.ErrValidation, "user_ids", "exists", "", "assignee must be an active PROJECT_MANAGER or MEMBER of this project")
)
