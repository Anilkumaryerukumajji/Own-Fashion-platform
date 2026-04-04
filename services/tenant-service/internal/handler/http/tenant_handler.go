package http

import (
	"errors"
	"math"
	"net/http"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/shared/response"
	"github.com/fashion-platform/tenant-service/internal/model"
	"github.com/fashion-platform/tenant-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TenantHandler struct {
	svc    service.TenantService
	logger *zap.Logger
}

func NewTenantHandler(svc service.TenantService, logger *zap.Logger) *TenantHandler {
	return &TenantHandler{svc: svc, logger: logger}
}

func (h *TenantHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	{
		tenants := v1.Group("/tenants")
		tenants.POST("", h.Create)
		tenants.GET("", h.List)
		tenants.GET("/:id", h.GetByID)
		tenants.PATCH("/:id", h.Update)
		tenants.DELETE("/:id", h.Delete)
	}

	// Domain resolution — used by all other services
	r.GET("/resolve", h.ResolveByDomain)

	// Health
	r.GET("/health/live", h.Live)
	r.GET("/health/ready", h.Ready)
}

func (h *TenantHandler) Create(c *gin.Context) {
	var req model.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	tenant, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Created(c, model.ToResponse(tenant))
}

func (h *TenantHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid format")
		return
	}

	tenant, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, model.ToResponse(tenant))
}

func (h *TenantHandler) ResolveByDomain(c *gin.Context) {
	domain := c.Query("domain")
	if domain == "" {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "domain query param required")
		return
	}

	tenant, err := h.svc.GetByDomain(c.Request.Context(), domain)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, model.ToResponse(tenant))
}

func (h *TenantHandler) List(c *gin.Context) {
	page := 1
	limit := 20

	tenants, total, err := h.svc.List(c.Request.Context(), page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	result := make([]*model.TenantResponse, len(tenants))
	for i, t := range tenants {
		result[i] = model.ToResponse(t)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	response.OK(c, result, &response.Meta{
		Page:       page,
		PerPage:    limit,
		TotalPages: totalPages,
		TotalItems: total,
	})
}

func (h *TenantHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid format")
		return
	}

	var req model.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	tenant, err := h.svc.Update(c.Request.Context(), id, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, model.ToResponse(tenant))
}

func (h *TenantHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid format")
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, gin.H{"message": "tenant deleted successfully"})
}

func (h *TenantHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *TenantHandler) Ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

func (h *TenantHandler) handleError(c *gin.Context, err error) {
	var notFound *domainerrors.NotFoundError
	var conflict *domainerrors.ConflictError
	var validation *domainerrors.ValidationError
	var bizRule *domainerrors.BusinessRuleError

	switch {
	case errors.As(err, &notFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", notFound.Error())
	case errors.As(err, &conflict):
		response.Fail(c, http.StatusConflict, "CONFLICT", conflict.Error())
	case errors.As(err, &validation):
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "invalid input", validation.Fields)
	case errors.As(err, &bizRule):
		response.Fail(c, http.StatusUnprocessableEntity, bizRule.Code, bizRule.Message)
	default:
		h.logger.Error("unhandled_error", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
	}
}