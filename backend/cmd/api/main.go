package main

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/Kal-el21/backend/internal/database"
	"github.com/Kal-el21/backend/internal/events"
	"github.com/Kal-el21/backend/internal/infrastructure/membership"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	"github.com/Kal-el21/backend/internal/middleware"
	"github.com/Kal-el21/backend/internal/shared/logger"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	// ── Auth ─────────────────────────────────────────────────────────────────
	authhandler "github.com/Kal-el21/backend/internal/domain/auth/handler"
	authrepo "github.com/Kal-el21/backend/internal/domain/auth/repository"
	authservice "github.com/Kal-el21/backend/internal/domain/auth/service"
	emailpkg "github.com/Kal-el21/backend/internal/infrastructure/email"

	// ── Branding ─────────────────────────────────────────────────────────────
	brandingentity "github.com/Kal-el21/backend/internal/domain/branding/entity"
	brandinghandler "github.com/Kal-el21/backend/internal/domain/branding/handler"
	brandingrepo "github.com/Kal-el21/backend/internal/domain/branding/repository"
	brandingservice "github.com/Kal-el21/backend/internal/domain/branding/service"

	// ── Division ─────────────────────────────────────────────────────────────
	divisionhandler "github.com/Kal-el21/backend/internal/domain/division/handler"
	divisionrepo "github.com/Kal-el21/backend/internal/domain/division/repository"
	divisionservice "github.com/Kal-el21/backend/internal/domain/division/service"

	// ── User ─────────────────────────────────────────────────────────────────
	userhandler "github.com/Kal-el21/backend/internal/domain/user/handler"
	userrepo "github.com/Kal-el21/backend/internal/domain/user/repository"
	userservice "github.com/Kal-el21/backend/internal/domain/user/service"

	// ── Project Request ───────────────────────────────────────────────────────
	requesthandler "github.com/Kal-el21/backend/internal/domain/project_request/handler"
	requestrepo "github.com/Kal-el21/backend/internal/domain/project_request/repository"
	requestservice "github.com/Kal-el21/backend/internal/domain/project_request/service"

	// ── Project ───────────────────────────────────────────────────────────────
	projecthandler "github.com/Kal-el21/backend/internal/domain/project/handler"
	projectrepo "github.com/Kal-el21/backend/internal/domain/project/repository"
	projectservice "github.com/Kal-el21/backend/internal/domain/project/service"

	// ── Milestone ─────────────────────────────────────────────────────────────
	milestonehandler "github.com/Kal-el21/backend/internal/domain/milestone/handler"
	milestonerepo "github.com/Kal-el21/backend/internal/domain/milestone/repository"
	milestoneservice "github.com/Kal-el21/backend/internal/domain/milestone/service"

	// ── Task ──────────────────────────────────────────────────────────────────
	taskhandler "github.com/Kal-el21/backend/internal/domain/task/handler"
	taskrepo "github.com/Kal-el21/backend/internal/domain/task/repository"
	taskservice "github.com/Kal-el21/backend/internal/domain/task/service"

	// ── Budget ────────────────────────────────────────────────────────────────
	budgethandler "github.com/Kal-el21/backend/internal/domain/budget/handler"
	budgetrepo "github.com/Kal-el21/backend/internal/domain/budget/repository"
	budgetservice "github.com/Kal-el21/backend/internal/domain/budget/service"

	// ── Attachment ────────────────────────────────────────────────────────────
	approvalhandler "github.com/Kal-el21/backend/internal/domain/approval/handler"
	approvalrepo "github.com/Kal-el21/backend/internal/domain/approval/repository"
	approvalservice "github.com/Kal-el21/backend/internal/domain/approval/service"
	attachmenthandler "github.com/Kal-el21/backend/internal/domain/attachment/handler"
	attachmentrepo "github.com/Kal-el21/backend/internal/domain/attachment/repository"
	attachmentservice "github.com/Kal-el21/backend/internal/domain/attachment/service"

	// ── Handover ──────────────────────────────────────────────────────────────
	handoverhandler "github.com/Kal-el21/backend/internal/domain/handover/handler"
	handoverrepo "github.com/Kal-el21/backend/internal/domain/handover/repository"
	handoverservice "github.com/Kal-el21/backend/internal/domain/handover/service"

	// ── Notification ──────────────────────────────────────────────────────────
	notificationhandler "github.com/Kal-el21/backend/internal/domain/notification/handler"
	notificationrepo "github.com/Kal-el21/backend/internal/domain/notification/repository"
	notificationservice "github.com/Kal-el21/backend/internal/domain/notification/service"

	// ── Dashboard ─────────────────────────────────────────────────────────────
	dashboardhandler "github.com/Kal-el21/backend/internal/domain/dashboard/handler"
	dashboardrepo "github.com/Kal-el21/backend/internal/domain/dashboard/repository"
	dashboardservice "github.com/Kal-el21/backend/internal/domain/dashboard/service"

	// ── Audit ─────────────────────────────────────────────────────────────────
	audithandler "github.com/Kal-el21/backend/internal/domain/audit/handler"
	auditrepo "github.com/Kal-el21/backend/internal/domain/audit/repository"
	auditservice "github.com/Kal-el21/backend/internal/domain/audit/service"

	// ── Reporting ─────────────────────────────────────────────────────────────
	reportinghandler "github.com/Kal-el21/backend/internal/domain/reporting/handler"
	reportingrepo "github.com/Kal-el21/backend/internal/domain/reporting/repository"
	reportingservice "github.com/Kal-el21/backend/internal/domain/reporting/service"

	// ── Search ────────────────────────────────────────────────────────────────
	searchhandler "github.com/Kal-el21/backend/internal/domain/search/handler"
	searchrepo "github.com/Kal-el21/backend/internal/domain/search/repository"
	searchservice "github.com/Kal-el21/backend/internal/domain/search/service"

	// ── Import / Export ───────────────────────────────────────────────────────
	importexporthandler "github.com/Kal-el21/backend/internal/domain/import_export/handler"
	importexportservice "github.com/Kal-el21/backend/internal/domain/import_export/service"
)

func main() {
	// =========================================================================
	// 1. CONFIG & LOGGER
	// =========================================================================
	cfg := configs.Load()
	logger.Init(cfg.AppEnv)
	if err := cfg.CekRahasia(); err != nil {
		logger.Log.Fatal().Err(err).Msg("server tidak dijalankan")
	}

	// =========================================================================
	// 2. DATABASE
	// =========================================================================
	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to connect to database")
	}

	// =========================================================================
	// 3. PENYIMPANAN BERKAS (S3)
	// =========================================================================
	storageClient, err := storage.NewClient(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to initialize storage client")
	}

	router := NewRouter(cfg, db, storageClient)

	// =========================================================================
	// 4. START SERVER
	// =========================================================================
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	logger.Log.Info().Msgf("PPMS backend starting on %s (env=%s)", addr, cfg.AppEnv)

	if err := router.Run(addr); err != nil {
		logger.Log.Fatal().Err(err).Msg("server failed to start")
	}
}

// NewRouter menyusun repository, service, handler, event subscriber, dan
// seluruh route. Dipisah dari main() supaya tes API bisa membuat router yang
// sama persis dengan server sungguhan.
func NewRouter(cfg *configs.Config, db *gorm.DB, storageClient *storage.Client) *gin.Engine {
	// Gin hanya membaca tag `binding`, sedangkan semua DTO memakai tag `validate`.
	// Tanpa baris ini tidak ada aturan DTO yang dijalankan.
	validate := binding.Validator.Engine().(*validator.Validate)
	validate.SetTagName("validate")
	// Error menyebut nama isian seperti di JSON (full_name), bukan nama field Go (FullName).
	validate.RegisterTagNameFunc(func(f reflect.StructField) string {
		nama, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return nama
	})

	// =========================================================================
	// EVENT BUS
	// =========================================================================
	eventBus := events.NewBus()

	// =========================================================================
	// 5. AUDIT SERVICE
	// Dibuat paling awal karena menjadi dependency banyak handler.
	// Hanya ada SATU deklarasi auditRepository & auditSvc di seluruh file ini.
	// =========================================================================
	auditRepository := auditrepo.NewAuditRepository(db)
	auditSvc := auditservice.NewAuditService(auditRepository)

	// =========================================================================
	// 6. REPOSITORIES
	// =========================================================================

	// Auth
	sessionRepository := authrepo.NewSessionRepository(db)
	otpRepository := authrepo.NewOTPRepository(db)
	otpSessionStore := authservice.NewOTPSessionStore()
	brandingSvc := brandingservice.NewBrandingService(brandingrepo.NewBrandingRepository(db))
	emailSvc := emailpkg.NewEmailService(cfg, brandingSvc)

	// User & Division
	userRepository := userrepo.NewUserRepository(db)
	divisionRepository := divisionrepo.NewDivisionRepository(db)

	// Project Request
	requestRepository := requestrepo.NewRequestRepository(db)
	revisionRepository := requestrepo.NewRevisionRepository(db)
	approvalRepository := requestrepo.NewApprovalRepository(db)

	// Project & Member
	projectRepository := projectrepo.NewProjectRepository(db)
	memberRepository := projectrepo.NewMemberRepository(db)

	// Milestone
	milestoneRepository := milestonerepo.NewMilestoneRepository(db)

	// Task
	taskRepository := taskrepo.NewTaskRepository(db)
	assigneeRepository := taskrepo.NewAssigneeRepository(db)
	commentRepository := taskrepo.NewCommentRepository(db)

	// Budget
	budgetRepository := budgetrepo.NewBudgetRepository(db)
	transactionRepository := budgetrepo.NewTransactionRepository(db)
	portfolioBudgetYearRepository := budgetrepo.NewPortfolioBudgetYearRepository(db)
	// Attachment
	attachmentRepository := attachmentrepo.NewAttachmentRepository(db)
	approvalWorkflowRepository := approvalrepo.NewApprovalWorkflowRepository(db)
	approvalLevelRepository := approvalrepo.NewApprovalLevelRepository(db)

	// Handover
	handoverRepository := handoverrepo.NewHandoverRepository(db)

	// Notification
	notificationRepository := notificationrepo.NewNotificationRepository(db)
	preferenceRepository := notificationrepo.NewPreferenceRepository(db)

	// Dashboard / Reporting / Search
	dashboardRepository := dashboardrepo.NewDashboardRepository(db)
	reportingRepository := reportingrepo.NewReportingRepository(db)
	searchRepository := searchrepo.NewSearchRepository(db)

	// =========================================================================
	// 7. INFRASTRUCTURE ADAPTERS (Phase 7 additions)
	// =========================================================================

	// MembershipChecker: resolves project_id from any entity_type, then checks
	// whether a user is an active member of that project (closes attachment
	// ownership security gap flagged in Phase 4, implemented in Phase 7).
	membershipChecker := membership.NewMembershipChecker(db)

	// RequestOwnershipAdapter: validates that a user is the requester/owner of
	// a PROJECT_REQUEST, used exclusively by AttachmentService for PROJECT_REQUEST
	// entity_type validation without introducing a circular import.
	requestOwnershipAdapter := requestservice.NewRequestOwnershipAdapter(requestRepository)

	// OwnershipResolver: wraps membershipChecker for the AttachmentService API.
	ownershipResolver := attachmentservice.NewOwnershipResolver(membershipChecker)

	// =========================================================================
	// 8. SERVICES
	// Order matters here: taskSvc → milestoneSvc → projectSvc because of
	// the small provider interfaces (TaskProgressProvider, MilestoneProgressProvider)
	// used to avoid circular imports between domain packages.
	// =========================================================================

	// Auth / User / Division
	authSvc := authservice.NewAuthService(userRepository, sessionRepository, otpRepository, otpSessionStore, emailSvc, cfg)
	userSvc := userservice.NewUserService(userRepository)
	divisionSvc := divisionservice.NewDivisionService(divisionRepository)

	// Project Request
	provisioningSvc := projectservice.NewProvisioningService(db)
	requestSvc := requestservice.NewRequestService(
		db, requestRepository, revisionRepository, approvalRepository, userRepository, provisioningSvc, eventBus,
	)

	// Task (must be created before Milestone so it can satisfy TaskProgressProvider)
	taskSvc := taskservice.NewTaskService(
		taskRepository, assigneeRepository, commentRepository, eventBus,
	)

	// Milestone (receives taskSvc as TaskProgressProvider)
	milestoneSvc := milestoneservice.NewMilestoneService(milestoneRepository, taskSvc, eventBus)

	// Project (receives milestoneSvc as MilestoneProgressProvider)
	projectSvc := projectservice.NewProjectService(projectRepository, milestoneSvc, eventBus)
	memberSvc := projectservice.NewMemberService(memberRepository)

	// Budget
	budgetSvc := budgetservice.NewBudgetService(budgetRepository, transactionRepository)
	transactionSvc := budgetservice.NewTransactionService(transactionRepository, budgetRepository, eventBus)
	portfolioBudgetYearSvc := budgetservice.NewPortfolioBudgetYearService(portfolioBudgetYearRepository)

	// Attachment (Phase 7: now includes ownership resolver & request checker)
	attachmentSvc := attachmentservice.NewAttachmentService(
		attachmentRepository, storageClient, ownershipResolver, requestOwnershipAdapter,
	)
	approvalWorkflowSvc := approvalservice.NewApprovalWorkflowService(approvalWorkflowRepository)
	approvalLevelSvc := approvalservice.NewApprovalLevelService(approvalLevelRepository)

	// Handover
	handoverSvc := handoverservice.NewHandoverService(handoverRepository, membershipChecker, eventBus)

	// Notification
	notificationSvc := notificationservice.NewNotificationService(
		notificationRepository,
		preferenceRepository,
		emailSvc,       // EmailSender
		userRepository, // UserEmailProvider
		brandingSvc,    // BrandProvider
		cfg.FrontendURL,
	)
	preferenceSvc := notificationservice.NewPreferenceService(preferenceRepository)

	// Dashboard / Reporting / Search
	dashboardSvc := dashboardservice.NewDashboardService(dashboardRepository)
	reportingSvc := reportingservice.NewReportingService(reportingRepository, brandingSvc, userRepository)
	searchSvc := searchservice.NewSearchService(searchRepository)

	// Import / Export (full backup & restore, ADMIN only)
	importExportSvc := importexportservice.NewImportExportService(db, brandingSvc)

	// =========================================================================
	// 9. HANDLERS
	// Write-action handlers receive auditSvc for audit trail.
	// Read-only handlers (dashboard, audit viewer, reporting, search,
	// notification) do NOT receive auditSvc.
	// =========================================================================

	authHdl := authhandler.NewAuthHandler(authSvc, auditSvc, cfg)
	userHdl := userhandler.NewUserHandler(userSvc, cfg, auditSvc, storageClient)
	divisionHdl := divisionhandler.NewDivisionHandler(divisionSvc, auditSvc)
	brandingHdl := brandinghandler.NewBrandingHandler(brandingSvc, auditSvc, storageClient)
	requestHdl := requesthandler.NewRequestHandler(requestSvc, auditSvc)
	projectHdl := projecthandler.NewProjectHandler(projectSvc, provisioningSvc, auditSvc)
	memberHdl := projecthandler.NewMemberHandler(memberSvc, auditSvc)
	milestoneHdl := milestonehandler.NewMilestoneHandler(milestoneSvc, auditSvc)
	taskHdl := taskhandler.NewTaskHandler(taskSvc, auditSvc)
	budgetHdl := budgethandler.NewBudgetHandler(budgetSvc, auditSvc)
	transactionHdl := budgethandler.NewTransactionHandler(transactionSvc, auditSvc)
	portfolioBudgetYearHdl := budgethandler.NewPortfolioBudgetYearHandler(portfolioBudgetYearSvc, auditSvc)
	attachmentHdl := attachmenthandler.NewAttachmentHandler(attachmentSvc, auditSvc)
	approvalHdl := approvalhandler.NewApprovalHandler(approvalWorkflowSvc, approvalLevelSvc)
	handoverHdl := handoverhandler.NewHandoverHandler(handoverSvc, auditSvc)

	notificationHdl := notificationhandler.NewNotificationHandler(notificationSvc, preferenceSvc)
	dashboardHdl := dashboardhandler.NewDashboardHandler(dashboardSvc)
	auditHdl := audithandler.NewAuditHandler(auditSvc)
	reportingHdl := reportinghandler.NewReportingHandler(reportingSvc)
	searchHdl := searchhandler.NewSearchHandler(searchSvc)
	importExportHdl := importexporthandler.NewImportExportHandler(importExportSvc, auditSvc)

	// =========================================================================
	// 10. EVENT SUBSCRIBERS
	// RegisterNotificationSubscriber wires up the base subscribers (request
	// approved/rejected, task assigned, handover sent). Cross-domain subscribers
	// that need access to multiple repositories are registered inline below so
	// they can close over the repository variables without creating circular
	// imports between domain packages and the events package.
	// =========================================================================
	events.RegisterNotificationSubscriber(eventBus, notificationSvc, userRepository, memberRepository, handoverRepository)

	// Recalc health project ketika milestone/task/proyek baru memengaruhi
	// status, end_date, atau progress (Phase 5). Menggunakan event bus agar
	// tidak ada circular dependency antara domain.
	projectSvcLocal := projectSvc
	recalcHealth := func(e events.Event) {
		data, ok := e.Data.(map[string]interface{})
		if !ok {
			return
		}
		rawID, ok := data["project_id"]
		if !ok {
			return
		}
		projectID, ok := rawID.(uint64)
		if !ok {
			return
		}
		_ = projectSvcLocal.RecalculateHealth(projectID)
	}
	eventBus.Subscribe("project.created", recalcHealth)
	eventBus.Subscribe("milestone.updated", recalcHealth)
	eventBus.Subscribe("task.progress_updated", recalcHealth)

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := projectSvc.RecalculateRunningHealth(); err != nil {
				logger.Log.Error().Err(err).Msg("scheduler: failed to recalculate project health")
			}

			if err := sendTaskReminders(taskRepository, assigneeRepository, notificationSvc); err != nil {
				logger.Log.Error().Err(err).Msg("scheduler: failed to send task reminders")
			}
		}
	}()

	// =========================================================================
	// 11. RATE LIMITERS (Phase 7)
	// =========================================================================
	loginRateLimiter := middleware.NewRateLimiter(5, 1*time.Minute)
	loginIPRateLimiter := middleware.NewRateLimiter(60, 1*time.Minute)
	resendOTPRateLimiter := middleware.NewRateLimiter(5, 1*time.Minute)
	refreshRateLimiter := middleware.NewRateLimiter(300, 1*time.Minute)
	transactionRateLimiter := middleware.NewRateLimiter(20, 1*time.Minute)

	// =========================================================================
	// 12. GIN ROUTER
	// =========================================================================
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()
	// Tanpa ini Gin mempercayai X-Forwarded-For dari siapa pun, sehingga batas per IP bisa dilewati.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		logger.Log.Fatal().Err(err).Msg("TRUSTED_PROXIES tidak valid")
	}
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.CORSConfig(cfg.CORSAllowedOrigins))

	// ── Health / Readiness ──────────────────────────────────────────────────
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.GET("/ready", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	// =========================================================================
	// 13. ROUTES
	// =========================================================================
	v1 := router.Group("/api/v1")

	// ── Public: identitas aplikasi, dibutuhkan halaman login ─────────────────
	v1.GET("/branding", brandingHdl.Get)
	v1.GET("/branding/logo", brandingHdl.GetImage(brandingentity.ImageLogo))
	v1.GET("/branding/icon", brandingHdl.GetImage(brandingentity.ImageIcon))

	// ── Public: Auth ─────────────────────────────────────────────────────────
	auth := v1.Group("/auth", middleware.MaxBody(16<<10))
	{
		auth.POST("/login", loginIPRateLimiter.LimitByIP(), loginRateLimiter.LimitByIPAnd(authhandler.LoginEmail), authHdl.Login)
		auth.POST("/verify-otp", authHdl.VerifyOTP)
		auth.POST("/resend-otp", loginIPRateLimiter.LimitByIP(), resendOTPRateLimiter.LimitByIPAnd(authhandler.ResendOTPSession), authHdl.ResendOTP)
		auth.POST("/refresh", refreshRateLimiter.LimitByIP(), authHdl.RefreshToken)
		auth.POST("/logout", authHdl.Logout)
	}

	// ── Protected (require valid JWT) ─────────────────────────────────────────
	authMiddleware := middleware.AuthMiddleware(cfg, userRepository)

	protected := v1.Group("")
	protected.Use(authMiddleware)
	protected.Use(middleware.CSRFProtection())
	{
		// Auth (self-service, no system-role restriction)
		protected.POST("/auth/change-password", authHdl.ChangePassword)
		protected.POST("/auth/revoke-sessions", authHdl.RevokeAllSessions)

		//Profile & Settings (self-service, no system-role restriction)
		protected.GET("/me", userHdl.GetMe)
		protected.PUT("/me", userHdl.UpdateProfile)
		protected.GET("/me/photo", userHdl.GetProfilePhoto)
		protected.POST("/me/photo", userHdl.UploadProfilePhoto)
		protected.POST("/me/toggle-2fa", userHdl.Toggle2FA)
		protected.POST("/me/toggle-email-notification", userHdl.ToggleEmailNotification)
		protected.PUT("/me/language", userHdl.UpdateLanguage)

		// ── Division ─────────────────────────────────────────────────────────
		divisions := protected.Group("/divisions")
		{
			divisions.GET("", divisionHdl.GetAll)
			divisions.GET("/:id", divisionHdl.GetByID)
			divisions.POST("", middleware.RequireSystemRole("ADMIN"), divisionHdl.Create)
			divisions.PUT("/:id", middleware.RequireSystemRole("ADMIN"), divisionHdl.Update)
			divisions.DELETE("/:id", middleware.RequireSystemRole("ADMIN"), divisionHdl.Delete)
		}

		// ── User Management (ADMIN only) ─────────────────────────────────────
		users := protected.Group("/users")
		users.Use(middleware.RequireSystemRole("ADMIN"))
		{
			users.GET("", userHdl.GetAll)
			users.GET("/:id", userHdl.GetByID)
			users.POST("", userHdl.Create)
			users.PUT("/:id", userHdl.Update)
			users.PATCH("/:id/role", userHdl.AssignRole)
			users.DELETE("/:id", userHdl.Deactivate)
			users.POST("/:id/restore", userHdl.Restore)
		}

		// ── Project Requests (VIEWER excluded) ───────────────────────────────
		requests := protected.Group("/project-requests")
		requests.Use(middleware.RequireSystemRole("USER"))
		{
			requests.POST("", requestHdl.CreateDraft)
			requests.GET("", requestHdl.GetList)
			requests.GET("/:id", requestHdl.GetByID)
			requests.PUT("/:id", requestHdl.UpdateDraft)
			requests.DELETE("/:id", requestHdl.DeleteDraft)
			requests.POST("/:id/submit", requestHdl.Submit)
			requests.POST("/:id/revise", requestHdl.Revise)
			requests.GET("/:id/revisions", requestHdl.GetRevisionHistory)
			requests.GET("/:id/approvals", requestHdl.GetApprovalHistory)
			requests.POST("/:id/review",
				middleware.RequireSystemRole("ADMIN"),
				requestHdl.Review,
			)
		}

		// ── Projects: list (system-role scoped) ──────────────────────────────
		projects := protected.Group("/projects")
		projects.Use(middleware.RequireSystemRole("USER", "VIEWER"))
		{
			projects.GET("", projectHdl.GetList)
			projects.GET("/deadline", projectHdl.GetDeadlineProjects)
		}

		// ── Project Detail (requires project membership / ADMIN override) ────
		// All routes under /projects/:id share the ProjectContextMiddleware which
		// validates membership and injects project_role into the Gin context.
		projectDetail := protected.Group("/projects/:id")
		projectDetail.Use(middleware.ProjectContextMiddleware(db, memberRepository))
		{
			// Project
			projectDetail.GET("", projectHdl.GetByID)
			projectDetail.PUT("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				projectHdl.Update,
			)
			projectDetail.DELETE("",
				middleware.RequireSystemRole("ADMIN"),
				projectHdl.Delete,
			)
			projectDetail.PATCH("/status",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				projectHdl.ChangeStatus,
			)

			// Members
			projectDetail.GET("/members", memberHdl.GetList)
			projectDetail.GET("/member-candidates",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				memberHdl.GetCandidates,
			)
			projectDetail.POST("/members",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				memberHdl.Add,
			)
			projectDetail.PATCH("/members/:memberId/role",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				middleware.ObjekMilikProject(db, "project_members", "memberId"),
				memberHdl.ChangeRole,
			)
			projectDetail.DELETE("/members/:memberId",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				middleware.ObjekMilikProject(db, "project_members", "memberId"),
				memberHdl.Remove,
			)

			// Milestones
			projectDetail.GET("/milestones", milestoneHdl.GetList)
			projectDetail.POST("/milestones",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				milestoneHdl.Create,
			)
			projectDetail.PATCH("/milestones/reorder",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				milestoneHdl.Reorder,
			)

			// Tasks
			projectDetail.GET("/tasks", taskHdl.GetList)
			projectDetail.POST("/tasks",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				taskHdl.Create,
			)

			// Budget
			projectDetail.GET("/budget", budgetHdl.GetByProjectID)
			projectDetail.POST("/budget",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				budgetHdl.Create,
			)

			// Handovers
			projectDetail.GET("/handovers", handoverHdl.GetList)
			projectDetail.POST("/handovers",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				handoverHdl.Create,
			)

			// Reporting: project-scoped (PM or ADMIN — ADMIN_OVERRIDE from context middleware)
			projectDetail.POST("/reports/generate",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				reportingHdl.GenerateForProject,
			)
		}

		// ── Milestone Detail ──────────────────────────────────────────────────
		milestoneDetail := protected.Group("/projects/:id/milestones/:milestoneId")
		milestoneDetail.Use(middleware.ProjectContextMiddleware(db, memberRepository),
			middleware.ObjekMilikProject(db, "milestones", "milestoneId"))
		{
			milestoneDetail.PUT("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				milestoneHdl.Update,
			)
			milestoneDetail.PATCH("/status",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				milestoneHdl.ChangeStatus,
			)
			milestoneDetail.DELETE("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				milestoneHdl.Delete,
			)
		}

		// ── Task Detail ───────────────────────────────────────────────────────
		// MEMBER is allowed on status/progress/comments; the service layer applies
		// the "assigned only" restriction for MEMBERs automatically.
		taskDetail := protected.Group("/projects/:id/tasks/:taskId")
		taskDetail.Use(middleware.ProjectContextMiddleware(db, memberRepository),
			middleware.ObjekMilikProject(db, "tasks", "taskId"))
		{
			taskDetail.GET("", taskHdl.GetByID)
			taskDetail.PUT("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				taskHdl.Update,
			)
			taskDetail.PATCH("/status",
				middleware.RequireProjectRole("PROJECT_MANAGER", "MEMBER"),
				taskHdl.ChangeStatus,
			)
			taskDetail.PATCH("/progress",
				middleware.RequireProjectRole("PROJECT_MANAGER", "MEMBER"),
				taskHdl.UpdateProgress,
			)
			taskDetail.POST("/assignees",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				taskHdl.AssignUsers,
			)
			taskDetail.DELETE("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				taskHdl.Delete,
			)
			taskDetail.GET("/comments", taskHdl.GetComments)
			taskDetail.POST("/comments",
				middleware.RequireProjectRole("PROJECT_MANAGER", "MEMBER"),
				taskHdl.AddComment,
			)
		}

		// ── Budget Detail (Transactions) ──────────────────────────────────────
		budgetDetail := protected.Group("/projects/:id/budget/:budgetId")
		budgetDetail.Use(middleware.ProjectContextMiddleware(db, memberRepository),
			middleware.ObjekMilikProject(db, "budgets", "budgetId"))
		{
			budgetDetail.PUT("",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				budgetHdl.Update,
			)
			budgetDetail.GET("/transactions", transactionHdl.GetList)
			budgetDetail.POST("/transactions",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				transactionRateLimiter.LimitByUser(),
				transactionHdl.Create,
			)
		}

		// ── Handover Detail ───────────────────────────────────────────────────
		handoverDetail := protected.Group("/projects/:id/handovers/:handoverId")
		handoverDetail.Use(middleware.ProjectContextMiddleware(db, memberRepository),
			middleware.ObjekMilikProject(db, "handovers", "handoverId"))
		{
			handoverDetail.PATCH("/received", handoverHdl.MarkReceived)
			handoverDetail.PATCH("/returned",
				middleware.RequireProjectRole("PROJECT_MANAGER"),
				handoverHdl.MarkReturned,
			)
		}

		// ── Attachments (generic, ownership validated in service layer) ───────
		attachments := protected.Group("/attachments")
		{
			// VIEWER hanya membaca, termasuk lampiran request miliknya.
			attachments.POST("", middleware.RequireSystemRole("USER"), attachmentHdl.Upload)
			attachments.GET("", attachmentHdl.GetByEntity)
			attachments.GET("/:id/download", attachmentHdl.Download)
			attachments.GET("/:id/versions", attachmentHdl.GetVersionHistory)
			attachments.DELETE("/:id", middleware.RequireSystemRole("USER"), attachmentHdl.Delete)
		}

		// ── Notifications ─────────────────────────────────────────────────────
		notifications := protected.Group("/notifications")
		{
			notifications.GET("", notificationHdl.GetList)
			notifications.PATCH("/:id/read", notificationHdl.MarkAsRead)
			notifications.PATCH("/read-all", notificationHdl.MarkAllAsRead)
			notifications.GET("/preferences", notificationHdl.GetPreferences)
			notifications.PUT("/preferences", notificationHdl.UpdatePreference)
		}

		// ── Dashboard ─────────────────────────────────────────────────────────
		protected.GET("/dashboard", dashboardHdl.GetSummary)

		// ── Audit Logs (ADMIN only) ───────────────────────────────────────────
		protected.GET("/audit-logs",
			middleware.RequireSystemRole("ADMIN"),
			auditHdl.GetList,
		)

		// ── Reporting: system-wide (ADMIN only; project-scoped is above) ─────
		approvalWorkflows := protected.Group("/approval-workflows")
		approvalWorkflows.Use(middleware.RequireSystemRole("ADMIN"))
		{
			approvalWorkflows.GET("", approvalHdl.ListWorkflows)
			approvalWorkflows.POST("", approvalHdl.CreateWorkflow)
			approvalWorkflows.GET("/:id", approvalHdl.GetWorkflow)
			approvalWorkflows.GET("/:id/levels", approvalHdl.GetLevels)
			approvalWorkflows.POST("/:id/levels", approvalHdl.CreateLevel)
		}

		// ── Branding (ADMIN only) ───────────────────────────────────────────
		branding := protected.Group("/admin/branding", middleware.RequireSystemRole("ADMIN"))
		{
			branding.GET("", brandingHdl.GetAdmin)
			branding.PUT("", brandingHdl.Update)
			branding.POST("/logo", brandingHdl.UploadImage(brandingentity.ImageLogo))
			branding.DELETE("/logo", brandingHdl.DeleteImage(brandingentity.ImageLogo))
			branding.POST("/icon", brandingHdl.UploadImage(brandingentity.ImageIcon))
			branding.DELETE("/icon", brandingHdl.DeleteImage(brandingentity.ImageIcon))
		}

		// ── Portfolio Budget Years (ADMIN only) ─────────────────────────────
		budgetYears := protected.Group("/admin/budget-years")
		budgetYears.Use(middleware.RequireSystemRole("ADMIN"))
		{
			budgetYears.GET("", portfolioBudgetYearHdl.GetAll)
			budgetYears.GET("/:id", portfolioBudgetYearHdl.GetByID)
			budgetYears.POST("", portfolioBudgetYearHdl.Create)
			budgetYears.PUT("/:id", portfolioBudgetYearHdl.Update)
			budgetYears.DELETE("/:id", portfolioBudgetYearHdl.Delete)
		}

		// ── Admin Direct Create Project (ADMIN only) ──────────────────────
		adminProjects := protected.Group("/admin/projects")
		adminProjects.Use(middleware.RequireSystemRole("ADMIN"))
		{
			adminProjects.POST("", projectHdl.CreateDirect)
		}

		// ── Import / Export Full Backup (ADMIN only) ──────────────────────
		adminData := protected.Group("/admin")
		adminData.Use(middleware.RequireSystemRole("ADMIN"))
		{
			adminData.GET("/export", importExportHdl.Export)
			adminData.POST("/import", importExportHdl.Import)
		}

		protected.POST("/reports/generate",
			middleware.RequireSystemRole("ADMIN"),
			reportingHdl.Generate,
		)

		// ── Global Search ─────────────────────────────────────────────────────
		protected.GET("/search", searchHdl.Search)
	}

	return router
}
