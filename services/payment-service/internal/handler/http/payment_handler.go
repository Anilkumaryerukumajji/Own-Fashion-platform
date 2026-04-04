package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/payment-service/internal/middleware"
	"github.com/fashion-platform/payment-service/internal/model"
	"github.com/fashion-platform/payment-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PaymentHandler struct {
	svc       service.PaymentService
	log       *zap.Logger
	jwtSecret string
}

func NewPaymentHandler(svc service.PaymentService, log *zap.Logger, jwtSecret string) *PaymentHandler {
	return &PaymentHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *PaymentHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/payments", auth)
	{
		v1.POST("",                     h.InitiatePayment)
		v1.GET("",                      h.ListPayments)
		v1.GET("/:payment_id",          h.GetPayment)
		v1.GET("/order/:order_id",      h.GetPaymentByOrder)
		v1.POST("/:payment_id/confirm", h.ConfirmPayment)
		v1.POST("/:payment_id/refund",  h.RefundPayment)
		v1.POST("/:payment_id/cancel",  h.CancelPayment)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *PaymentHandler) InitiatePayment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req model.InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	payment, err := h.svc.InitiatePayment(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) ConfirmPayment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	paymentID, err := uuid.Parse(c.Param("payment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid payment id")
		return
	}
	var req model.ConfirmPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	payment, err := h.svc.ConfirmPayment(c.Request.Context(), tenantID, paymentID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CONFIRM_FAILED", err.Error())
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	paymentID, err := uuid.Parse(c.Param("payment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid payment id")
		return
	}
	payment, err := h.svc.GetPayment(c.Request.Context(), tenantID, paymentID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if payment == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "payment not found")
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) GetPaymentByOrder(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid order id")
		return
	}
	payment, err := h.svc.GetPaymentByOrder(c.Request.Context(), tenantID, orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if payment == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "payment not found for this order")
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) ListPayments(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	payments, total, err := h.svc.ListPayments(c.Request.Context(), tenantID, userID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"payments": payments, "total": total, "limit": limit, "offset": offset})
}

func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	paymentID, err := uuid.Parse(c.Param("payment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid payment id")
		return
	}
	var req model.RefundPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	payment, err := h.svc.RefundPayment(c.Request.Context(), tenantID, paymentID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "REFUND_FAILED", err.Error())
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) CancelPayment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	paymentID, err := uuid.Parse(c.Param("payment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid payment id")
		return
	}
	payment, err := h.svc.CancelPayment(c.Request.Context(), tenantID, paymentID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CANCEL_FAILED", err.Error())
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
