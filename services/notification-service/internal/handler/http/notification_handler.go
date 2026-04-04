package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/notification-service/internal/middleware"
	"github.com/fashion-platform/notification-service/internal/model"
	"github.com/fashion-platform/notification-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NotificationHandler struct {
	svc       service.NotificationService
	log       *zap.Logger
	jwtSecret string
}

func NewNotificationHandler(svc service.NotificationService, log *zap.Logger, jwtSecret string) *NotificationHandler {
	return &NotificationHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *NotificationHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/notifications", auth)
	{
		v1.POST("",                          h.Send)
		v1.GET("",                           h.List)
		v1.GET("/:notification_id",          h.Get)
		v1.GET("/templates",                 h.ListTemplates)
		v1.POST("/templates",                h.UpsertTemplate)
		v1.GET("/preferences",               h.ListPreferences)
		v1.PUT("/preferences",               h.UpdatePreference)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *NotificationHandler) Send(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	n, err := h.svc.Send(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, n)
}

func (h *NotificationHandler) List(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var userID uuid.UUID
	if uid := c.Query("user_id"); uid != "" {
		userID, _ = uuid.Parse(uid)
	}
	limit, _  := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	notifications, total, err := h.svc.ListNotifications(
		c.Request.Context(), tenantID, userID,
		c.Query("channel"), c.Query("status"),
		limit, offset,
	)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"notifications": notifications, "total": total, "limit": limit, "offset": offset})
}

func (h *NotificationHandler) Get(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	id, err := uuid.Parse(c.Param("notification_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid notification id")
		return
	}
	n, err := h.svc.GetNotification(c.Request.Context(), tenantID, id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if n == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "notification not found")
		return
	}
	response.OK(c, n)
}

func (h *NotificationHandler) UpsertTemplate(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	t, err := h.svc.UpsertTemplate(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, t)
}

func (h *NotificationHandler) ListTemplates(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	templates, err := h.svc.ListTemplates(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"templates": templates, "total": len(templates)})
}

func (h *NotificationHandler) UpdatePreference(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	var req model.UpdatePreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.UpdatePreference(c.Request.Context(), tenantID, userID, &req); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "preference updated"})
}

func (h *NotificationHandler) ListPreferences(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	prefs, err := h.svc.ListPreferences(c.Request.Context(), tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"preferences": prefs, "total": len(prefs)})
}

func (h *NotificationHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
