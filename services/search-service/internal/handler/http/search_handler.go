package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/search-service/internal/middleware"
	"github.com/fashion-platform/search-service/internal/model"
	"github.com/fashion-platform/search-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SearchHandler struct {
	svc       service.SearchService
	log       *zap.Logger
	jwtSecret string
}

func NewSearchHandler(svc service.SearchService, log *zap.Logger, jwtSecret string) *SearchHandler {
	return &SearchHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *SearchHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/search", auth)
	{
		v1.GET("",                    h.Search)
		v1.GET("/suggest",            h.Suggest)
		v1.POST("/index",             h.IndexProduct)
		v1.DELETE("/index/:product_id", h.DeleteProduct)
		v1.POST("/index/ensure",      h.EnsureIndex)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *SearchHandler) Search(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))

	inStockStr := c.Query("in_stock")
	var inStock *bool
	if inStockStr != "" {
		b := inStockStr == "true"
		inStock = &b
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	minPrice, _ := strconv.ParseFloat(c.Query("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(c.Query("max_price"), 64)

	req := &model.SearchRequest{
		Query:    c.Query("q"),
		Category: c.Query("category"),
		Brand:    c.Query("brand"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		InStock:  inStock,
		SortBy:   c.DefaultQuery("sort_by", "relevance"),
		Tags:     c.QueryArray("tags"),
		Limit:    limit,
		Offset:   offset,
	}

	result, err := h.svc.Search(c.Request.Context(), tenantID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *SearchHandler) Suggest(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	q := c.Query("q")
	if q == "" {
		response.Fail(c, http.StatusBadRequest, "MISSING_QUERY", "q is required")
		return
	}
	size, _ := strconv.Atoi(c.DefaultQuery("size", "5"))
	req := &model.SuggestRequest{Query: q, Size: size}
	result, err := h.svc.Suggest(c.Request.Context(), tenantID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *SearchHandler) IndexProduct(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.IndexProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.IndexProduct(c.Request.Context(), tenantID, &req); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "product indexed", "id": req.ID})
}

func (h *SearchHandler) DeleteProduct(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID := c.Param("product_id")
	if err := h.svc.DeleteProduct(c.Request.Context(), tenantID, productID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "product removed from index"})
}

func (h *SearchHandler) EnsureIndex(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	if err := h.svc.EnsureIndex(c.Request.Context(), tenantID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "index ready"})
}

func (h *SearchHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
