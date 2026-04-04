package http

import (
	"errors"
	"net/http"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/shared/response"
	"github.com/fashion-platform/inventory-service/internal/middleware"
	"github.com/fashion-platform/inventory-service/internal/model"
	"github.com/fashion-platform/inventory-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type InventoryHandler struct {
	svc       service.InventoryService
	logger    *zap.Logger
	jwtSecret string
}

func NewInventoryHandler(svc service.InventoryService, logger *zap.Logger, jwtSecret string) *InventoryHandler {
	return &InventoryHandler{svc: svc, logger: logger, jwtSecret: jwtSecret}
}

func (h *InventoryHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)

	v1 := r.Group("/api/v1", auth)
	{
		inv := v1.Group("/inventory")
		inv.GET("",                    h.ListInventory)
		inv.POST("/set",               h.SetStock)
		inv.POST("/adjust",            h.AdjustStock)
		inv.GET("/stock/:variant_id",  h.GetStockLevel)
		inv.POST("/reserve",           h.ReserveStock)
		inv.POST("/release",           h.ReleaseReservation)
	}

	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *InventoryHandler) ListInventory(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	levels, err := h.svc.ListInventory(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, levels)
}

func (h *InventoryHandler) GetStockLevel(c *gin.Context) {
	variantID, err := uuid.Parse(c.Param("variant_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid variant uuid")
		return
	}
	warehouse := c.DefaultQuery("warehouse", "main")
	level, err := h.svc.GetStockLevel(c.Request.Context(), variantID, warehouse)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, level)
}

func (h *InventoryHandler) SetStock(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.SetStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	level, err := h.svc.SetStock(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, level)
}

func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	level, err := h.svc.AdjustStock(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, level)
}

func (h *InventoryHandler) ReserveStock(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.ReserveStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	reservation, err := h.svc.ReserveStock(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, reservation)
}

func (h *InventoryHandler) ReleaseReservation(c *gin.Context) {
	var req model.ReleaseReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.ReleaseReservation(c.Request.Context(), &req); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "reservation released"})
}

func (h *InventoryHandler) handleError(c *gin.Context, err error) {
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