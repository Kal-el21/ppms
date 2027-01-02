package service

import (
	"fmt"
	"strings"

	brandingentity "github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/reporting/dto"
	"github.com/Kal-el21/backend/internal/domain/reporting/repository"
	userentity "github.com/Kal-el21/backend/internal/domain/user/entity"
)

type ReportingService interface {
	// Generate menyusun laporan dalam bahasa user yang memintanya.
	Generate(userID uint64, req dto.GenerateReportRequest) ([]byte, string, string, error) // returns: fileBytes, fileName, contentType, error
}

// SettingsProvider memberi mata uang, format, dan bahasa yang diatur admin.
type SettingsProvider interface {
	Get() (*brandingentity.AppSettings, error)
}

type UserProvider interface {
	FindByID(id uint64) (*userentity.User, error)
}

type reportingService struct {
	repo     repository.ReportingRepository
	settings SettingsProvider
	users    UserProvider
}

func NewReportingService(repo repository.ReportingRepository, settings SettingsProvider, users UserProvider) ReportingService {
	return &reportingService{repo: repo, settings: settings, users: users}
}

func (s *reportingService) Generate(userID uint64, req dto.GenerateReportRequest) ([]byte, string, string, error) {
	user, err := s.users.FindByID(userID)
	if err != nil {
		return nil, "", "", err
	}
	// Laporan dengan mata uang yang salah lebih buruk daripada laporan yang gagal, jadi tidak memakai nilai bawaan.
	settings, err := s.settings.Get()
	if err != nil {
		return nil, "", "", err
	}

	t, err := s.table(dto.ReportType(req.Type), req.ProjectID, texts[settings.LanguageFor(user.Language)], settings.Currency)
	if err != nil {
		return nil, "", "", err
	}
	t.currency, t.locale = settings.Currency, settings.Locale

	fileName := strings.ToLower(req.Type) + "_report"
	if req.Format == "PDF" {
		file, err := t.pdf()
		return file, fileName + ".pdf", "application/pdf", err
	}
	file, err := t.excel()
	return file, fileName + ".xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", err
}

func (s *reportingService) table(reportType dto.ReportType, projectID *uint64, tx text, currency string) (t table, err error) {
	switch reportType {
	case dto.ReportProject:
		rows, err := s.repo.GetProjectReport(projectID)
		if err != nil {
			return t, err
		}
		t.title = tx.projectReport
		t.columns = []column{{tx.name, 75, false}, {tx.status, 30, false}, {tx.progress, 25, false}, {tx.startDate, 30, false}, {tx.endDate, 30, false}}
		for _, r := range rows {
			t.rows = append(t.rows, []any{r.Name, tx.value(r.Status), r.Progress, r.StartDate, r.EndDate})
		}
	case dto.ReportTask:
		rows, err := s.repo.GetTaskReport(projectID)
		if err != nil {
			return t, err
		}
		t.title = tx.taskReport
		t.columns = []column{{tx.title, 80, false}, {tx.status, 32, false}, {tx.priority, 23, false}, {tx.progress, 25, false}, {tx.dueDate, 30, false}}
		for _, r := range rows {
			t.rows = append(t.rows, []any{r.Title, tx.value(r.Status), tx.value(r.Priority), float64(r.Progress), r.DueDate})
		}
	case dto.ReportBudget:
		rows, err := s.repo.GetBudgetReport(projectID)
		if err != nil {
			return t, err
		}
		unit := " (" + currency + ")"
		t.title = tx.budgetReport
		t.columns = []column{{"Project", 70, false}, {tx.allocated + unit, 40, true}, {tx.used + unit, 40, true}, {tx.remaining + unit, 40, true}}
		for _, r := range rows {
			t.rows = append(t.rows, []any{r.ProjectName, money(r.AllocatedBudget), money(r.UsedBudget), money(r.RemainingBudget)})
		}
	case dto.ReportMilestone:
		rows, err := s.repo.GetMilestoneReport(projectID)
		if err != nil {
			return t, err
		}
		t.title = tx.milestoneReport
		t.columns = []column{{"Project", 48, false}, {"Milestone", 48, false}, {tx.status, 26, false}, {tx.progress, 24, false}, {tx.startDate, 22, false}, {tx.endDate, 22, false}}
		for _, r := range rows {
			t.rows = append(t.rows, []any{r.ProjectName, r.Name, tx.value(r.Status), r.Progress, r.StartDate, r.EndDate})
		}
	case dto.ReportHandover:
		rows, err := s.repo.GetHandoverReport(projectID)
		if err != nil {
			return t, err
		}
		t.title = tx.handoverReport
		t.columns = []column{{"Project", 42, false}, {tx.sender, 35, false}, {tx.receiver, 35, false}, {tx.status, 24, false}, {tx.deliveryDate, 25, false}, {tx.receivedAt, 29, false}}
		for _, r := range rows {
			t.rows = append(t.rows, []any{r.ProjectName, r.SenderName, r.ReceiverName, tx.value(r.Status), r.DeliveryDate, r.ReceivedAt})
		}
	default:
		return t, fmt.Errorf("report type %s not yet implemented", reportType)
	}
	return t, nil
}
