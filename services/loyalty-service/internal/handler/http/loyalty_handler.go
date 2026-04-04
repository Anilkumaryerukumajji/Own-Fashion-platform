package http

import (
	"net/http"
	"strconv"

	"github.com/fashion-platform/loyalty-service/internal/middleware"
	"github.com/fashion-platform/loyalty-service/internal/model"
	"github.com/fashion-platform/loyalty-service/internal/service"
	"github.com/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type LoyaltyHandler struct {
	svc       service.LoyaltyService
	log       *zap.Logger
	jwtSecret string
}

func NewLoyaltyHandler(svc service.LoyaltyService, log *zap.Logger, jwtSecret string) *LoyaltyHandler {
	return &LoyaltyHandler{svc: svc, log: log, jwtSecret: jwtSecret}
}

func (h *LoyaltyHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)
	v1 := r.Group("/api/v1/loyalty", auth)
	{
		v1.GET("/account",              h.GetAccount)
		v1.GET("/account/:user_id",     h.GetAccountByUserID)
		v1.POST("/earn",                h.EarnPoints)
		v1.POST("/redeem",              h.RedeemPoints)
		v1.POST("/adjust",              h.AdjustPoints)
		v1.GET("/transactions",         h.ListTransactions)
		v1.GET("/transactions/:user_id", h.ListUserTransactions)
		v1.GET("/rules",                h.ListRules)
		v1.POST("/rules",               h.UpsertRule)
	}
	r.GET("/health/live",  func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
}

func (h *LoyaltyHandler) GetAccount(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	resp, err := h.svc.GetAccount(c.Request.Context(), tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *LoyaltyHandler) GetAccountByUserID(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid user id")
		return
	}
	resp, err := h.svc.GetAccount(c.Request.Context(), tenantID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *LoyaltyHandler) EarnPoints(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.EarnPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	acc, err := h.svc.EarnPoints(c.Request.Context(), tenantID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "EARN_FAILED", err.Error())
		return
	}
	response.OK(c, acc)
}

func (h *LoyaltyHandler) RedeemPoints(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.RedeemPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	resp, err := h.svc.RedeemPoints(c.Request.Context(), tenantID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "REDEEM_FAILED", err.Error())
		return
	}
	response.OK(c, resp)
}

func (h *LoyaltyHandler) AdjustPoints(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.AdjustPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	acc, err := h.svc.AdjustPoints(c.Request.Context(), tenantID, &req)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "ADJUST_FAILED", err.Error())
		return
	}
	response.OK(c, acc)
}

func (h *LoyaltyHandler) ListTransactions(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, _   := uuid.Parse(c.GetString("user_id"))
	limit, _  := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	txns, total, err := h.svc.ListTransactions(c.Request.Context(), tenantID, userID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"transactions": txns, "total": total})
}

func (h *LoyaltyHandler) ListUserTransactions(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid user id")
		return
	}
	limit, _  := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	txns, total, err := h.svc.ListTransactions(c.Request.Context(), tenantID, userID, limit, offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"transactions": txns, "total": total})
}

func (h *LoyaltyHandler) UpsertRule(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	var req model.CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	rule, err := h.svc.UpsertRule(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, rule)
}

func (h *LoyaltyHandler) ListRules(c *gin.Context) {
	tenantID, _ := uuid.Parse(c.GetString("tenant_id"))
	rules, err := h.svc.ListRules(c.Request.Context(), tenantID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"rules": rules, "total": len(rules)})
}

func (h *LoyaltyHandler) handleError(c *gin.Context, err error) {
	h.log.Error("unhandled_error", zap.Error(err))
	response.Fail(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong")
}
