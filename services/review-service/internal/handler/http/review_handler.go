package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/review-service/internal/middleware"
	"github.com/fashion-platform/review-service/internal/model"
	"github.com/fashion-platform/review-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ReviewHandler struct {
	svc       service.ReviewService
	log       *zap.Logger
	jwtSecret string
}

func NewReviewHandler(svc service.ReviewService, log *zap.Logger, jwtSecret string) *ReviewHandler {
	return &ReviewHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *ReviewHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/reviews", auth)
	{
		v1.POST("",                              h.CreateReview)
		v1.GET("/:review_id",                    h.GetReview)
		v1.PUT("/:review_id",                    h.UpdateReview)
		v1.DELETE("/:review_id",                 h.DeleteReview)
		v1.POST("/:review_id/vote",              h.VoteReview)
		v1.PUT("/:review_id/moderate",           h.ModerateReview)
		v1.GET("/product/:product_id",           h.ListProductReviews)
		v1.GET("/product/:product_id/rating",    h.GetProductRating)
		v1.GET("/my",                            h.ListMyReviews)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *ReviewHandler) CreateReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	var req model.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	review, err := h.svc.CreateReview(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}
	response.OK(c, review)
}

func (h *ReviewHandler) GetReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	reviewID, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid review id")
		return
	}
	review, err := h.svc.GetReview(c.Request.Context(), tenantID, reviewID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if review == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "review not found")
		return
	}
	response.OK(c, review)
}

func (h *ReviewHandler) ListProductReviews(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid product id")
		return
	}
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	reviews, total, err := h.svc.ListProductReviews(c.Request.Context(), tenantID, productID, status, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"reviews": reviews, "total": total, "limit": limit, "offset": offset})
}

func (h *ReviewHandler) ListMyReviews(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	reviews, total, err := h.svc.ListUserReviews(c.Request.Context(), tenantID, userID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"reviews": reviews, "total": total})
}

func (h *ReviewHandler) UpdateReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	reviewID, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid review id")
		return
	}
	var req model.UpdateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	review, err := h.svc.UpdateReview(c.Request.Context(), tenantID, userID, reviewID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
		return
	}
	response.OK(c, review)
}

func (h *ReviewHandler) DeleteReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	reviewID, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid review id")
		return
	}
	if err := h.svc.DeleteReview(c.Request.Context(), tenantID, userID, reviewID); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "review deleted"})
}

func (h *ReviewHandler) ModerateReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	reviewID, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid review id")
		return
	}
	var req model.ModerateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	review, err := h.svc.ModerateReview(c.Request.Context(), tenantID, reviewID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "MODERATE_FAILED", err.Error())
		return
	}
	response.OK(c, review)
}

func (h *ReviewHandler) VoteReview(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))
	reviewID, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid review id")
		return
	}
	var req model.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.VoteReview(c.Request.Context(), tenantID, userID, reviewID, &req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VOTE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "vote recorded"})
}

func (h *ReviewHandler) GetProductRating(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid product id")
		return
	}
	rating, err := h.svc.GetProductRating(c.Request.Context(), tenantID, productID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, rating)
}

func (h *ReviewHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
