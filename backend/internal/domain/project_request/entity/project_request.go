package entity

import "time"

type RequestStatus string

const (
	StatusDraft             RequestStatus = "DRAFT"
	StatusSubmitted         RequestStatus = "SUBMITTED"
	StatusUnderReview       RequestStatus = "UNDER_REVIEW"
	StatusApproved          RequestStatus = "APPROVED"
	StatusRejected          RequestStatus = "REJECTED"
	StatusRevisionRequested RequestStatus = "REVISION_REQUESTED"
	StatusRevised           RequestStatus = "REVISED"
)

// AttachmentsEditable bernilai true selama request masih di tangan pemiliknya. Sejak dikirim,
// lampirannya terkunci supaya yang disetujui sama dengan yang dibaca admin.
func (s RequestStatus) AttachmentsEditable() bool {
	return s == StatusDraft || s == StatusRevisionRequested
}

type InitiationType string

const (
	InitiationNewInitiative InitiationType = "NEW_INITIATIVE"
	InitiationRenewal       InitiationType = "RENEWAL"
	InitiationEnhancement   InitiationType = "ENHANCEMENT"
)

type RequestPriority string

const (
	PriorityLow    RequestPriority = "LOW"
	PriorityMedium RequestPriority = "MEDIUM"
	PriorityHigh   RequestPriority = "HIGH"
	PriorityUrgent RequestPriority = "URGENT"
)

type BudgetType string

const (
	BudgetTypeCapex BudgetType = "CAPEX"
	BudgetTypeOpex  BudgetType = "OPEX"
)

type ProjectRequest struct {
	ID          uint64 `gorm:"primaryKey" json:"id"`
	RequesterID uint64 `gorm:"not null" json:"requester_id"`
	// RequesterName hanya diisi di detail request.
	RequesterName string `gorm:"-" json:"requester_name,omitempty"`

	RequestNumber *string `gorm:"unique;default:null" json:"request_number,omitempty"`

	Title       string `gorm:"not null" json:"title"`
	Description string `json:"description"`

	BusinessGoal    string  `json:"business_goal"`
	ExpectedOutcome string  `json:"expected_outcome"`
	EstimatedBudget float64 `json:"estimated_budget"`

	Category          string          `json:"category"`
	InitiationType    *InitiationType `json:"initiation_type,omitempty"`
	Priority          RequestPriority `gorm:"not null;default:MEDIUM" json:"priority"`
	ProposedStartDate *time.Time      `json:"proposed_start_date,omitempty"`
	ProposedEndDate   *time.Time      `json:"proposed_end_date,omitempty"`
	BudgetType        *BudgetType     `json:"budget_type,omitempty"`
	BudgetName        string          `json:"budget_name"`
	Notes             string          `json:"notes"`

	Status RequestStatus `gorm:"not null;default:DRAFT" json:"status"`

	CurrentRevision int `gorm:"default:0" json:"current_revision"`

	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	RejectedAt  *time.Time `json:"rejected_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	DeletedBy *uint64    `json:"deleted_by,omitempty"`

	Version int `gorm:"default:1" json:"version"`
}

func (ProjectRequest) TableName() string {
	return "project_requests"
}
