package http

import (
	"net/http"
	"strconv"
	"github.com/aurixya/fashion-platform/services/admin-service/internal/service"
	"github.com/aurixya/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AdminHandler struct {
	svc service.AdminService
	log *zap.Logger
}

func NewAdminHandler(svc service.AdminService, log *zap.Logger) *AdminHandler {
	return &AdminHandler{svc: svc, log: log}
}

func (h *AdminHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/api/v1/admin")
	v1.GET("/stats", h.GetStats)
	v1.GET("/tenants", h.GetTenants)
	v1.GET("/tenants/:id", h.GetTenantByID)
	v1.PATCH("/tenants/:id/status", h.UpdateTenantStatus)
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
}

func (h *AdminHandler) GetStats(c *gin.Context) {
	stats, err := h.svc.GetStats(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, stats)
}

func (h *AdminHandler) GetTenants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	tenants, total, err := h.svc.GetTenants(c.Request.Context(), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"tenants": tenants, "total": total})
}

func (h *AdminHandler) GetTenantByID(c *gin.Context) {
	tenant, err := h.svc.GetTenantByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "tenant not found")
		return
	}
	response.Success(c, http.StatusOK, tenant)
}

func (h *AdminHandler) UpdateTenantStatus(c *gin.Context) {
	var body struct{ Status string `json:"status"` }
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	if err := h.svc.UpdateTenantStatus(c.Request.Context(), c.Param("id"), body.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "status updated"})
}
