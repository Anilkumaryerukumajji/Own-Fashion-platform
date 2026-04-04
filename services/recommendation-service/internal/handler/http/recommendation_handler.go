package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/recommendation-service/internal/middleware"
	"github.com/fashion-platform/recommendation-service/internal/model"
	"github.com/fashion-platform/recommendation-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type RecommendationHandler struct {
	svc       service.RecommendationService
	log       *zap.Logger
	jwtSecret string
}

func NewRecommendationHandler(svc service.RecommendationService, log *zap.Logger, jwtSecret string) *RecommendationHandler {
	return &RecommendationHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *RecommendationHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/recommendations", auth)
	{
		v1.POST("/events",         h.TrackEvent)
		v1.GET("/personalized",    h.GetPersonalized)
		v1.GET("/similar",         h.GetSimilar)
		v1.GET("/trending",        h.GetTrending)
		v1.GET("/history",         h.GetUserHistory)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *RecommendationHandler) TrackEvent(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	var req model.TrackEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.TrackEvent(c.Request.Context(), tenantID, userID, &req); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "event tracked"})
}

func (h *RecommendationHandler) GetPersonalized(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	limit, _    := strconv.Atoi(c.DefaultQuery("limit", "10"))
	resp, err := h.svc.GetPersonalized(c.Request.Context(), tenantID, userID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *RecommendationHandler) GetSimilar(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID   := c.Query("product_id")
	category    := c.Query("category")
	brand       := c.Query("brand")
	limit, _    := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if productID == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_PARAM", "product_id is required")
		return
	}
	resp, err := h.svc.GetSimilar(c.Request.Context(), tenantID, productID, category, brand, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *RecommendationHandler) GetTrending(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	limit, _    := strconv.Atoi(c.DefaultQuery("limit", "10"))
	resp, err := h.svc.GetTrending(c.Request.Context(), tenantID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *RecommendationHandler) GetUserHistory(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	limit, _    := strconv.Atoi(c.DefaultQuery("limit", "20"))
	events, err := h.svc.GetUserHistory(c.Request.Context(), tenantID, userID, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"events": events, "total": len(events)})
}

func (h *RecommendationHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
