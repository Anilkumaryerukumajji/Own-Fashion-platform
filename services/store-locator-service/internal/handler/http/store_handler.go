package http

import (
	"net/http"
	"strconv"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/model"
	"github.com/aurixya/fashion-platform/services/store-locator-service/internal/service"
	"github.com/aurixya/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type StoreHandler struct {
	svc service.StoreService
	log *zap.Logger
}

func NewStoreHandler(svc service.StoreService, log *zap.Logger) *StoreHandler {
	return &StoreHandler{svc: svc, log: log}
}

func (h *StoreHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/api/v1/stores")
	v1.GET("", h.GetStores)
	v1.GET("/:id", h.GetStoreByID)
	v1.POST("", h.CreateStore)
	v1.PUT("/:id", h.UpdateStore)
	v1.DELETE("/:id", h.DeleteStore)
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
}

func (h *StoreHandler) GetStores(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	page, _  := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	stores, total, err := h.svc.GetStores(c.Request.Context(), tenantID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"stores": stores, "total": total})
}

func (h *StoreHandler) GetStoreByID(c *gin.Context) {
	store, err := h.svc.GetStoreByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "store not found")
		return
	}
	response.Success(c, http.StatusOK, store)
}

func (h *StoreHandler) CreateStore(c *gin.Context) {
	var store model.Store
	if err := c.ShouldBindJSON(&store); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	store.ID = uuid.New()
	if err := h.svc.CreateStore(c.Request.Context(), &store); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, store)
}

func (h *StoreHandler) UpdateStore(c *gin.Context) {
	store, err := h.svc.GetStoreByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "store not found")
		return
	}
	if err := c.ShouldBindJSON(store); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	if err := h.svc.UpdateStore(c.Request.Context(), store); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, store)
}

func (h *StoreHandler) DeleteStore(c *gin.Context) {
	if err := h.svc.DeleteStore(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "store deleted"})
}
