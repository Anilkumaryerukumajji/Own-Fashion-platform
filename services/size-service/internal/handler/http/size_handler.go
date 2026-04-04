package http

import (
	"net/http"

	"github.com/fashion-platform/size-service/internal/middleware"
	"github.com/fashion-platform/size-service/internal/model"
	"github.com/fashion-platform/size-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SizeHandler struct {
	svc       service.SizeService
	log       *zap.Logger
	jwtSecret string
}

func NewSizeHandler(svc service.SizeService, log *zap.Logger, jwtSecret string) *SizeHandler {
	return &SizeHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *SizeHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/sizes", auth)
	{
		v1.POST("/charts",                               h.CreateSizeChart)
		v1.GET("/charts",                                h.ListSizeCharts)
		v1.GET("/charts/:chart_id",                      h.GetSizeChart)
		v1.DELETE("/charts/:chart_id",                   h.DeleteSizeChart)
		v1.POST("/charts/:chart_id/entries",             h.AddSizeEntry)
		v1.DELETE("/charts/:chart_id/entries/:entry_id", h.DeleteSizeEntry)
		v1.POST("/assign",                               h.AssignChartToProduct)
		v1.GET("/product/:product_id",                   h.GetProductSizeChart)
		v1.POST("/product/:product_id/recommend",        h.RecommendSize)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *SizeHandler) CreateSizeChart(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.CreateSizeChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	chart, err := h.svc.CreateSizeChart(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, chart)
}

func (h *SizeHandler) GetSizeChart(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	chartID, err := uuid.Parse(c.Param("chart_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid chart id")
		return
	}
	chart, err := h.svc.GetSizeChart(c.Request.Context(), tenantID, chartID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if chart == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "size chart not found")
		return
	}
	response.OK(c, chart)
}

func (h *SizeHandler) ListSizeCharts(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	charts, err := h.svc.ListSizeCharts(c.Request.Context(), tenantID, c.Query("category_type"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"charts": charts, "total": len(charts)})
}

func (h *SizeHandler) DeleteSizeChart(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	chartID, err := uuid.Parse(c.Param("chart_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid chart id")
		return
	}
	if err := h.svc.DeleteSizeChart(c.Request.Context(), tenantID, chartID); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "size chart deleted"})
}

func (h *SizeHandler) AddSizeEntry(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	chartID, err := uuid.Parse(c.Param("chart_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid chart id")
		return
	}
	var req model.AddSizeEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	chart, err := h.svc.AddSizeEntry(c.Request.Context(), tenantID, chartID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "ADD_ENTRY_FAILED", err.Error())
		return
	}
	response.OK(c, chart)
}

func (h *SizeHandler) DeleteSizeEntry(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	chartID, err := uuid.Parse(c.Param("chart_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid chart id")
		return
	}
	entryID, err := uuid.Parse(c.Param("entry_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid entry id")
		return
	}
	if err := h.svc.DeleteSizeEntry(c.Request.Context(), tenantID, chartID, entryID); err != nil {
		response.Fail(c, http.StatusBadRequest, "DELETE_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "size entry deleted"})
}

func (h *SizeHandler) AssignChartToProduct(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.AssignChartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.AssignChartToProduct(c.Request.Context(), tenantID, &req); err != nil {
		response.Fail(c, http.StatusBadRequest, "ASSIGN_FAILED", err.Error())
		return
	}
	response.OK(c, gin.H{"message": "size chart assigned to product"})
}

func (h *SizeHandler) GetProductSizeChart(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid product id")
		return
	}
	chart, err := h.svc.GetProductSizeChart(c.Request.Context(), tenantID, productID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	if chart == nil {
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", "no size chart for this product")
		return
	}
	response.OK(c, chart)
}

func (h *SizeHandler) RecommendSize(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	productID, err := uuid.Parse(c.Param("product_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid product id")
		return
	}
	var m model.MeasurementInput
	if err := c.ShouldBindJSON(&m); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	rec, err := h.svc.RecommendSize(c.Request.Context(), tenantID, productID, &m)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "RECOMMEND_FAILED", err.Error())
		return
	}
	response.OK(c, rec)
}

func (h *SizeHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
