package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/cms-service/internal/middleware"
	"github.com/fashion-platform/cms-service/internal/model"
	"github.com/fashion-platform/cms-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CMSHandler struct {
	svc       service.CMSService
	log       *zap.Logger
	jwtSecret string
}

func NewCMSHandler(svc service.CMSService, log *zap.Logger, jwtSecret string) *CMSHandler {
	return &CMSHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *CMSHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/cms", auth)
	{
		// Content
		v1.POST("/contents",                    h.CreateContent)
		v1.GET("/contents",                     h.ListContent)
		v1.GET("/contents/:id",                 h.GetContent)
		v1.GET("/contents/slug/:slug",          h.GetContentBySlug)
		v1.PUT("/contents/:id",                 h.UpdateContent)
		v1.POST("/contents/:id/publish",        h.PublishContent)
		v1.DELETE("/contents/:id",              h.DeleteContent)
		// Banners
		v1.POST("/banners",                     h.CreateBanner)
		v1.GET("/banners",                      h.ListBanners)
		v1.GET("/banners/:id",                  h.GetBanner)
		v1.PUT("/banners/:id/toggle",           h.ToggleBanner)
		v1.DELETE("/banners/:id",               h.DeleteBanner)
		// Menus
		v1.POST("/menus",                       h.CreateMenu)
		v1.GET("/menus",                        h.ListMenus)
		v1.GET("/menus/:slug",                  h.GetMenuBySlug)
		v1.PUT("/menus/:id",                    h.UpdateMenu)
		v1.DELETE("/menus/:id",                 h.DeleteMenu)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *CMSHandler) CreateContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID   := c.GetString("user_id")
	var req model.CreateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	content, err := h.svc.CreateContent(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	response.OK(c, content)
}

func (h *CMSHandler) GetContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	content, err := h.svc.GetContent(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if content == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "content not found")
		return
	}
	response.OK(c, content)
}

func (h *CMSHandler) GetContentBySlug(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	content, err := h.svc.GetContentBySlug(c.Request.Context(), tenantID, c.Param("slug"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	if content == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "content not found")
		return
	}
	response.OK(c, content)
}

func (h *CMSHandler) ListContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	limit, _  := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	contents, total, err := h.svc.ListContent(c.Request.Context(), tenantID,
		c.Query("type"), c.Query("status"), limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"contents": contents, "total": total})
}

func (h *CMSHandler) UpdateContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.UpdateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	content, err := h.svc.UpdateContent(c.Request.Context(), tenantID, c.Param("id"), &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, content)
}

func (h *CMSHandler) PublishContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	content, err := h.svc.PublishContent(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "PUBLISH_FAILED", err.Error())
		return
	}
	response.OK(c, content)
}

func (h *CMSHandler) DeleteContent(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if err := h.svc.DeleteContent(c.Request.Context(), tenantID, c.Param("id")); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "content deleted"})
}

func (h *CMSHandler) CreateBanner(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.CreateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	banner, err := h.svc.CreateBanner(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, banner)
}

func (h *CMSHandler) GetBanner(c *gin.Context) {
	banner, err := h.svc.GetBanner(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if banner == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "banner not found")
		return
	}
	response.OK(c, banner)
}

func (h *CMSHandler) ListBanners(c *gin.Context) {
	tenantID   := c.GetString("tenant_id")
	activeOnly := c.Query("active") == "true"
	banners, err := h.svc.ListBanners(c.Request.Context(), tenantID, c.Query("placement"), activeOnly)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"banners": banners, "total": len(banners)})
}

func (h *CMSHandler) ToggleBanner(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	active   := c.Query("active") != "false"
	banner, err := h.svc.ToggleBanner(c.Request.Context(), tenantID, c.Param("id"), active)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "TOGGLE_FAILED", err.Error())
		return
	}
	response.OK(c, banner)
}

func (h *CMSHandler) DeleteBanner(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if err := h.svc.DeleteBanner(c.Request.Context(), tenantID, c.Param("id")); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "banner deleted"})
}

func (h *CMSHandler) CreateMenu(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	menu, err := h.svc.CreateMenu(c.Request.Context(), tenantID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	response.OK(c, menu)
}

func (h *CMSHandler) GetMenuBySlug(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	menu, err := h.svc.GetMenuBySlug(c.Request.Context(), tenantID, c.Param("slug"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	if menu == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "menu not found")
		return
	}
	response.OK(c, menu)
}

func (h *CMSHandler) ListMenus(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	menus, err := h.svc.ListMenus(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"menus": menus, "total": len(menus)})
}

func (h *CMSHandler) UpdateMenu(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	var req model.CreateMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	menu, err := h.svc.UpdateMenu(c.Request.Context(), tenantID, c.Param("id"), &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, menu)
}

func (h *CMSHandler) DeleteMenu(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	if err := h.svc.DeleteMenu(c.Request.Context(), tenantID, c.Param("id")); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "menu deleted"})
}

func (h *CMSHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
