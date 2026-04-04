package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/order-service/internal/middleware"
	"github.com/fashion-platform/order-service/internal/model"
	"github.com/fashion-platform/order-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type OrderHandler struct {
	svc       service.OrderService
	log       *zap.Logger
	jwtSecret string
}

func NewOrderHandler(svc service.OrderService, log *zap.Logger, jwtSecret string) *OrderHandler {
	return &OrderHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *OrderHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/orders", auth)
	{
		v1.POST("",                     h.CreateOrder)
		v1.GET("",                      h.ListOrders)
		v1.GET("/:order_id",            h.GetOrder)
		v1.GET("/number/:order_number", h.GetOrderByNumber)
		v1.PUT("/:order_id/status",     h.UpdateStatus)
		v1.POST("/:order_id/cancel",    h.CancelOrder)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	order, err := h.svc.CreateOrder(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) ListOrders(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	orders, total, err := h.svc.ListOrders(c.Request.Context(), tenantID, userID, status, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"orders": orders, "total": total, "limit": limit, "offset": offset})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid order id")
		return
	}
	order, err := h.svc.GetOrder(c.Request.Context(), tenantID, orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if order == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "order not found")
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) GetOrderByNumber(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderNumber := c.Param("order_number")
	order, err := h.svc.GetOrderByNumber(c.Request.Context(), tenantID, orderNumber)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if order == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "order not found")
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid order id")
		return
	}
	var req model.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	order, err := h.svc.UpdateStatus(c.Request.Context(), tenantID, orderID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid order id")
		return
	}
	var req model.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	order, err := h.svc.CancelOrder(c.Request.Context(), tenantID, orderID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CANCEL_FAILED", err.Error())
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
