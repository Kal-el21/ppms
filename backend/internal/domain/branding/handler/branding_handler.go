package handler

import (
	"context"
	"net/http"
	"path"
	"strings"

	auditservice "github.com/Kal-el21/backend/internal/domain/audit/service"
	"github.com/Kal-el21/backend/internal/domain/branding/dto"
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/branding/service"
	"github.com/Kal-el21/backend/internal/infrastructure/storage"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/Kal-el21/backend/internal/shared/image"
	"github.com/Kal-el21/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
)

type BrandingHandler struct {
	service       service.BrandingService
	auditSvc      auditservice.AuditService
	storageClient *storage.Client
}

func NewBrandingHandler(service service.BrandingService, auditSvc auditservice.AuditService, storageClient *storage.Client) *BrandingHandler {
	return &BrandingHandler{service: service, auditSvc: auditSvc, storageClient: storageClient}
}

func (h *BrandingHandler) Get(c *gin.Context) {
	settings, err := h.service.Get()
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, toBrandingResponse(settings), "")
}

func (h *BrandingHandler) GetAdmin(c *gin.Context) {
	settings, err := h.service.Get()
	if err != nil {
		response.Error(c, err)
		return
	}
	locked, err := h.service.CurrencyLocked()
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, dto.AdminBrandingResponse{BrandingResponse: toBrandingResponse(settings), CurrencyLocked: locked}, "")
}

func (h *BrandingHandler) Update(c *gin.Context) {
	var req dto.UpdateBrandingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperrors.FromBind(err))
		return
	}

	old, err := h.service.Get()
	if err != nil {
		response.Error(c, err)
		return
	}
	actorID := c.GetUint64("user_id")
	settings, err := h.service.Update(actorID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	h.auditSvc.Log(auditservice.LogParams{
		UserID:     &actorID,
		Module:     "branding",
		Action:     "UPDATE_BRANDING",
		EntityType: "APP_SETTINGS",
		OldData:    old,
		NewData:    settings,
	})

	response.Success(c, http.StatusOK, toBrandingResponse(settings), "branding updated")
}

func (h *BrandingHandler) GetImage(kind entity.ImageKind) gin.HandlerFunc {
	return func(c *gin.Context) {
		settings, err := h.service.Get()
		if err != nil {
			response.Error(c, err)
			return
		}
		image.Serve(c, h.storageClient, settings.Image(kind), "public")
	}
}

func (h *BrandingHandler) UploadImage(kind entity.ImageKind) gin.HandlerFunc {
	return func(c *gin.Context) {
		objectName, err := image.Upload(c, h.storageClient, "file", "branding/"+string(kind), 2)
		if err != nil {
			response.Error(c, err)
			return
		}
		h.replaceImage(c, kind, &objectName)
	}
}

func (h *BrandingHandler) DeleteImage(kind entity.ImageKind) gin.HandlerFunc {
	return func(c *gin.Context) { h.replaceImage(c, kind, nil) }
}

func (h *BrandingHandler) replaceImage(c *gin.Context, kind entity.ImageKind, objectName *string) {
	cleanupCtx := context.WithoutCancel(c.Request.Context())
	actorID := c.GetUint64("user_id")
	old, err := h.service.Get()
	var settings *entity.AppSettings
	if err == nil {
		settings, err = h.service.SetImage(actorID, kind, objectName)
	}
	if err != nil {
		if objectName != nil {
			_ = h.storageClient.Delete(cleanupCtx, *objectName)
		}
		response.Error(c, err)
		return
	}
	if previous := old.Image(kind); previous != nil {
		_ = h.storageClient.Delete(cleanupCtx, *previous)
	}

	h.auditSvc.Log(auditservice.LogParams{
		UserID:     &actorID,
		Module:     "branding",
		Action:     "UPDATE_BRANDING_" + strings.ToUpper(string(kind)),
		EntityType: "APP_SETTINGS",
		OldData:    old,
		NewData:    settings,
	})

	response.Success(c, http.StatusOK, toBrandingResponse(settings), "branding updated")
}

func toBrandingResponse(s *entity.AppSettings) dto.BrandingResponse {
	return dto.BrandingResponse{
		AppName:      s.AppName,
		CompanyName:  s.CompanyName,
		PrimaryColor: s.PrimaryColor,
		LogoURL:      imageURL(s, entity.ImageLogo),
		IconURL:      imageURL(s, entity.ImageIcon),
		Currency:     s.Currency,
		Locale:       s.Locale,
		Timezone:     s.Timezone,
		Language:     s.Language,
	}
}

// imageURL berganti setiap gambar diganti, supaya browser tidak memakai gambar lama dari cache.
func imageURL(s *entity.AppSettings, kind entity.ImageKind) string {
	objectName := s.Image(kind)
	if objectName == nil {
		return ""
	}
	return "/branding/" + string(kind) + "?v=" + path.Base(*objectName)
}
