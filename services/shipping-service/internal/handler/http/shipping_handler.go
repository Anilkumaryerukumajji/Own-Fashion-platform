package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/shipping-service/internal/middleware"
	"github.com/fashion-platform/shipping-service/internal/model"
	"github.com/fashion-platform/shipping-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ShippingHandler struct {
	svc       service.ShippingService
	log       *zap.Logger
	jwtSecret string
}

func NewShippingHandler(svc service.ShippingService, log *zap.Logger, jwtSecret string) *ShippingHandler {
	return &ShippingHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *ShippingHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/shipping", auth)
	{
		v1.POST("",                             h.CreateShipment)
		v1.GET("",                              h.ListShipments)
		v1.GET("/:shipment_id",                 h.GetShipment)
		v1.GET("/order/:order_id",              h.GetShipmentByOrder)
		v1.GET("/track/:tracking_number",       h.GetShipmentByTracking)
		v1.PUT("/:shipment_id",                 h.UpdateShipment)
		v1.PUT("/:shipment_id/status",          h.UpdateStatus)
		v1.POST("/:shipment_id/events",         h.AddTrackingEvent)
		v1.POST("/:shipment_id/cancel",         h.CancelShipment)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *ShippingHandler) CreateShipment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req model.CreateShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	shipment, err := h.svc.CreateShipment(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) ListShipments(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	shipments, total, err := h.svc.ListShipments(c.Request.Context(), tenantID, status, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"shipments": shipments, "total": total, "limit": limit, "offset": offset})
}

func (h *ShippingHandler) GetShipment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid shipment id")
		return
	}
	shipment, err := h.svc.GetShipment(c.Request.Context(), tenantID, shipmentID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if shipment == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "shipment not found")
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) GetShipmentByOrder(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	orderID, err := uuid.Parse(c.Param("order_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid order id")
		return
	}
	shipment, err := h.svc.GetShipmentByOrder(c.Request.Context(), tenantID, orderID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if shipment == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "shipment not found for this order")
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) GetShipmentByTracking(c *gin.Context) {
	trackingNumber := c.Param("tracking_number")
	shipment, err := h.svc.GetShipmentByTracking(c.Request.Context(), trackingNumber)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if shipment == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "shipment not found")
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) UpdateShipment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid shipment id")
		return
	}
	var req model.UpdateShipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	shipment, err := h.svc.UpdateShipment(c.Request.Context(), tenantID, shipmentID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) UpdateStatus(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid shipment id")
		return
	}
	var req model.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	shipment, err := h.svc.UpdateStatus(c.Request.Context(), tenantID, shipmentID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) AddTrackingEvent(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid shipment id")
		return
	}
	var req model.AddTrackingEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	shipment, err := h.svc.AddTrackingEvent(c.Request.Context(), tenantID, shipmentID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "EVENT_FAILED", err.Error())
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) CancelShipment(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	shipmentID, err := uuid.Parse(c.Param("shipment_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid shipment id")
		return
	}
	shipment, err := h.svc.CancelShipment(c.Request.Context(), tenantID, shipmentID)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CANCEL_FAILED", err.Error())
		return
	}
	response.OK(c, shipment)
}

func (h *ShippingHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
