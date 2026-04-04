package http

import (
	"errors"
	"net/http"
	"strings"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/shared/response"
	"github.com/fashion-platform/auth-service/internal/model"
	"github.com/fashion-platform/auth-service/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	svc    service.AuthService
	logger *zap.Logger
}

func NewAuthHandler(svc service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger}
}

func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/api/v1/auth")
	{
		v1.POST("/register", h.Register)
		v1.POST("/login", h.Login)
		v1.POST("/refresh", h.Refresh)
		v1.POST("/logout", h.Logout)
		v1.GET("/validate", h.Validate)
	}

	r.GET("/health/live", h.Live)
	r.GET("/health/ready", h.Ready)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	result, err := h.svc.Register(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, result)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	result, err := h.svc.Login(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, result)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req model.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	tokens, err := h.svc.RefreshTokens(c.Request.Context(), req.RefreshToken)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, tokens)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req model.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}
	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "logged out successfully"})
}

func (h *AuthHandler) Validate(c *gin.Context) {
	auth := c.GetHeader("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", "missing bearer token")
		return
	}
	tokenStr := strings.TrimPrefix(auth, "Bearer ")
	claims, err := h.svc.ValidateToken(c.Request.Context(), tokenStr)
	if err != nil {
		response.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
		return
	}
	response.OK(c, claims)
}

func (h *AuthHandler) Live(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *AuthHandler) Ready(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) }

func (h *AuthHandler) handleError(c *gin.Context, err error) {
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