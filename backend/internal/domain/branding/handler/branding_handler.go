package handler

import (
	"net/http"

	auditservice "github.com/Kal-el21/backend/internal/domain/audit/service"
	"github.com/Kal-el21/backend/internal/domain/branding/dto"
	"github.com/Kal-el21/backend/internal/domain/branding/entity"
	"github.com/Kal-el21/backend/internal/domain/branding/service"
	apperrors "github.com/Kal-el21/backend/internal/shared/errors"
	"github.com/Kal-el21/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
)

type BrandingHandler struct {
	service  service.BrandingService
	auditSvc auditservice.AuditService
}

func NewBrandingHandler(service service.BrandingService, auditSvc auditservice.AuditService) *BrandingHandler {
	return &BrandingHandler{service: service, auditSvc: auditSvc}
}

func (h *BrandingHandler) Get(c *gin.Context) {
	settings, err := h.service.Get()
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, toBrandingResponse(settings), "")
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

func toBrandingResponse(s *entity.AppSettings) dto.BrandingResponse {
	return dto.BrandingResponse{AppName: s.AppName, CompanyName: s.CompanyName, PrimaryColor: s.PrimaryColor}
}
