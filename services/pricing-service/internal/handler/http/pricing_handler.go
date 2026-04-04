package http

import (
	"net/http"

	"github.com/fashion-platform/pricing-service/internal/middleware"
	"github.com/fashion-platform/pricing-service/internal/model"
	"github.com/fashion-platform/pricing-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PricingHandler struct {
	svc       service.PricingService
	log       *zap.Logger
	jwtSecret string
}

func NewPricingHandler(svc service.PricingService, log *zap.Logger, jwtSecret string) *PricingHandler {
	return &PricingHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *PricingHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/pricing", auth)
	{
		v1.POST("/prices",          h.SetPrice)
		v1.GET("/prices/:variant_id", h.GetPrice)
		v1.POST("/prices/bulk",     h.GetPrices)
		v1.POST("/discounts",       h.CreateDiscount)
		v1.GET("/discounts",        h.ListDiscounts)
		v1.GET("/discounts/:code",  h.GetDiscount)
		v1.POST("/discounts/apply", h.ApplyDiscount)
		v1.DELETE("/discounts/:code", h.DeactivateDiscount)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *PricingHandler) SetPrice(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.SetPriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	price, err := h.svc.SetPrice(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, price)
}

func (h *PricingHandler) GetPrice(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	variantID, err := uuid.Parse(c.Param("variant_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid variant id")
		return
	}
	price, err := h.svc.GetPrice(c.Request.Context(), tenantID, variantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if price == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "price not found for this variant")
		return
	}
	response.OK(c, price)
}

func (h *PricingHandler) GetPrices(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.CalculatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	prices, err := h.svc.GetPrices(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, prices)
}

func (h *PricingHandler) CreateDiscount(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.CreateDiscountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	discount, err := h.svc.CreateDiscount(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, discount)
}

func (h *PricingHandler) ListDiscounts(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	discounts, err := h.svc.ListDiscounts(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, discounts)
}

func (h *PricingHandler) GetDiscount(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	code := c.Param("code")
	discount, err := h.svc.GetDiscount(c.Request.Context(), tenantID, code)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if discount == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "discount not found")
		return
	}
	response.OK(c, discount)
}

func (h *PricingHandler) ApplyDiscount(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.ApplyDiscountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	result, err := h.svc.ApplyDiscount(c.Request.Context(), tenantID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "DISCOUNT_ERROR", err.Error())
		return
	}
	response.OK(c, result)
}

func (h *PricingHandler) DeactivateDiscount(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	code := c.Param("code")
	if err := h.svc.DeactivateDiscount(c.Request.Context(), tenantID, code); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "discount deactivated"})
}

func (h *PricingHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
