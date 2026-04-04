package http

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/shared/response"
	"github.com/fashion-platform/product-service/internal/middleware"
	"github.com/fashion-platform/product-service/internal/model"
	"github.com/fashion-platform/product-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ProductHandler struct {
	svc       service.ProductService
	logger    *zap.Logger
	jwtSecret string
}

func NewProductHandler(svc service.ProductService, logger *zap.Logger, jwtSecret string) *ProductHandler {
	return &ProductHandler{svc: svc, logger: logger, jwtSecret: jwtSecret}
}

func (h *ProductHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)

	v1 := r.Group("/api/v1")
	{
		// Categories — write requires auth, read is public
		v1.GET("/categories", h.ListCategories)
		v1.POST("/categories", auth, h.CreateCategory)

		// Products
		v1.GET("/products", h.ListProducts)
		v1.GET("/products/:id", h.GetProduct)
		v1.POST("/products", auth, h.CreateProduct)
		v1.PUT("/products/:id", auth, h.UpdateProduct)
		v1.DELETE("/products/:id", auth, h.DeleteProduct)

		// Variants
		v1.GET("/products/:id/variants", h.ListVariants)
		v1.POST("/products/:id/variants", auth, h.CreateVariant)
	}

	r.GET("/health/live", h.Live)
	r.GET("/health/ready", h.Ready)
}

func (h *ProductHandler) CreateCategory(c *gin.Context) {
	tenantID := h.tenantID(c)
	var req model.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	cat, err := h.svc.CreateCategory(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, cat)
}

func (h *ProductHandler) ListCategories(c *gin.Context) {
	tenantID := h.tenantIDFromQuery(c)
	if tenantID == uuid.Nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "tenant_id query param required")
		return
	}
	cats, err := h.svc.ListCategories(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, cats)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	tenantID := h.tenantID(c)
	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	p, err := h.svc.CreateProduct(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, p)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}
	tenantID := h.tenantIDFromQuery(c)
	if tenantID == uuid.Nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "tenant_id query param required")
		return
	}
	p, err := h.svc.GetProduct(c.Request.Context(), id, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	tenantID := h.tenantIDFromQuery(c)
	if tenantID == uuid.Nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "tenant_id query param required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status := c.Query("status")

	products, total, err := h.svc.ListProducts(c.Request.Context(), tenantID, page, limit, status)
	if err != nil {
		h.handleError(c, err)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	response.OK(c, products, &response.Meta{
		Page:       page,
		PerPage:    limit,
		TotalPages: totalPages,
		TotalItems: total,
	})
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}
	tenantID := h.tenantID(c)
	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	p, err := h.svc.UpdateProduct(c.Request.Context(), id, tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}
	tenantID := h.tenantID(c)
	if err := h.svc.DeleteProduct(c.Request.Context(), id, tenantID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "product deleted"})
}

func (h *ProductHandler) CreateVariant(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}
	tenantID := h.tenantID(c)
	var req model.CreateVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	v, err := h.svc.CreateVariant(c.Request.Context(), productID, tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, v)
}

func (h *ProductHandler) ListVariants(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}
	tenantID := h.tenantIDFromQuery(c)
	if tenantID == uuid.Nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "tenant_id query param required")
		return
	}
	variants, err := h.svc.ListVariants(c.Request.Context(), productID, tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, variants)
}

func (h *ProductHandler) Live(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *ProductHandler) Ready(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) }

// ── helpers ───────────────────────────────────────────────────────────────────

func (h *ProductHandler) tenantID(c *gin.Context) uuid.UUID {
	id, _ := uuid.Parse(c.GetString("tenant_id"))
	return id
}

func (h *ProductHandler) tenantIDFromQuery(c *gin.Context) uuid.UUID {
	// Try from JWT context first, then query param
	if tid := c.GetString("tenant_id"); tid != "" {
		id, _ := uuid.Parse(tid)
		return id
	}
	id, _ := uuid.Parse(c.Query("tenant_id"))
	return id
}

func (h *ProductHandler) handleError(c *gin.Context, err error) {
	var notFound *domainerrors.NotFoundError
	var conflict *domainerrors.ConflictError
	var validation *domainerrors.ValidationError
	var bizRule *domainerrors.BusinessRuleError

	switch {
	case errors.As(err, &notFound):
		response.Fail(c, http.StatusNotFound, "NOT_FOUND", notFound.Error())
	case errors.As(err, &conflict):
		response.Fail(c, http.StatusConflict, "CONFLICT", conflict.Error())
	case errors.As(err, &validation):
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", "invalid input", validation.Fields)
	case errors.As(err, &bizRule):
		response.Fail(c, http.StatusUnprocessableEntity, bizRule.Code, bizRule.Message)
	default:
		h.logger.Error("unhandled_error", zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
	}
}