package http

import (
	"net/http"

	"github.com/fashion-platform/cart-service/internal/middleware"
	"github.com/fashion-platform/cart-service/internal/model"
	"github.com/fashion-platform/cart-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CartHandler struct {
	svc       service.CartService
	log       *zap.Logger
	jwtSecret string
}

func NewCartHandler(svc service.CartService, log *zap.Logger, jwtSecret string) *CartHandler {
	return &CartHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *CartHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/cart", auth)
	{
		v1.GET("",                   h.GetCart)
		v1.POST("/items",            h.AddItem)
		v1.PUT("/items/:item_id",    h.UpdateItem)
		v1.DELETE("/items/:item_id", h.RemoveItem)
		v1.DELETE("",                h.ClearCart)
		v1.POST("/merge",            h.MergeCart)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *CartHandler) getTenantAndUser(c *gin.Context) (uuid.UUID, *uuid.UUID, string) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	sessionID := c.GetHeader("X-Session-ID")
	userIDStr := c.GetString("user_id")
	var userID *uuid.UUID
	if parsed, err := uuid.Parse(userIDStr); err == nil {
		userID = &parsed
	}
	return tenantID, userID, sessionID
}

func (h *CartHandler) GetCart(c *gin.Context) {
	tenantID, userID, sessionID := h.getTenantAndUser(c)
	cart, err := h.svc.GetCart(c.Request.Context(), tenantID, userID, sessionID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cart)
}

func (h *CartHandler) AddItem(c *gin.Context) {
	tenantID, userID, sessionID := h.getTenantAndUser(c)
	var req model.AddItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	cart, err := h.svc.AddItem(c.Request.Context(), tenantID, userID, sessionID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cart)
}

func (h *CartHandler) UpdateItem(c *gin.Context) {
	tenantID, userID, sessionID := h.getTenantAndUser(c)
	itemID, err := uuid.Parse(c.Param("item_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid item id")
		return
	}
	var req model.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	cart, err := h.svc.UpdateItem(c.Request.Context(), tenantID, userID, sessionID, itemID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cart)
}

func (h *CartHandler) RemoveItem(c *gin.Context) {
	tenantID, userID, sessionID := h.getTenantAndUser(c)
	itemID, err := uuid.Parse(c.Param("item_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid item id")
		return
	}
	cart, err := h.svc.RemoveItem(c.Request.Context(), tenantID, userID, sessionID, itemID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cart)
}

func (h *CartHandler) ClearCart(c *gin.Context) {
	tenantID, userID, sessionID := h.getTenantAndUser(c)
	if err := h.svc.ClearCart(c.Request.Context(), tenantID, userID, sessionID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "cart cleared"})
}

func (h *CartHandler) MergeCart(c *gin.Context) {
	tenantID, userID, _ := h.getTenantAndUser(c)
	if userID == nil {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "must be logged in to merge cart")
		return
	}
	var req model.MergeCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	cart, err := h.svc.MergeCart(c.Request.Context(), tenantID, *userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cart)
}

func (h *CartHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
