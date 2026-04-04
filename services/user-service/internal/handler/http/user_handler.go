package http

import (
	"errors"
	"net/http"

	domainerrors "github.com/fashion-platform/shared/errors"
	"github.com/fashion-platform/shared/response"
	"github.com/fashion-platform/user-service/internal/middleware"
	"github.com/fashion-platform/user-service/internal/model"
	"github.com/fashion-platform/user-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserHandler struct {
	svc       service.UserService
	logger    *zap.Logger
	jwtSecret string
}

func NewUserHandler(svc service.UserService, logger *zap.Logger, jwtSecret string) *UserHandler {
	return &UserHandler{svc: svc, logger: logger, jwtSecret: jwtSecret}
}

func (h *UserHandler) RegisterRoutes(r *gin.Engine) {
	auth := middleware.JWTAuth(h.jwtSecret)

	v1 := r.Group("/api/v1", auth)
	{
		users := v1.Group("/users")
		users.GET("/me", h.GetProfile)
		users.PUT("/me", h.UpdateProfile)

		addresses := users.Group("/me/addresses")
		addresses.GET("", h.ListAddresses)
		addresses.POST("", h.CreateAddress)
		addresses.PUT("/:id", h.UpdateAddress)
		addresses.DELETE("/:id", h.DeleteAddress)
		addresses.PATCH("/:id/default", h.SetDefaultAddress)
	}

	r.GET("/health/live", h.Live)
	r.GET("/health/ready", h.Ready)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	authID, _, _ := h.extractClaims(c)

	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	user, err := h.svc.UpdateProfile(c.Request.Context(), authID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) ListAddresses(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}

	addresses, err := h.svc.ListAddresses(c.Request.Context(), user.ID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, addresses)
}

func (h *UserHandler) CreateAddress(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}

	var req model.CreateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	addr, err := h.svc.CreateAddress(c.Request.Context(), user.ID, tenantID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Created(c, addr)
}

func (h *UserHandler) UpdateAddress(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	addrID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}

	var req model.UpdateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	addr, err := h.svc.UpdateAddress(c.Request.Context(), addrID, user.ID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, addr)
}

func (h *UserHandler) DeleteAddress(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	addrID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}

	if err := h.svc.DeleteAddress(c.Request.Context(), addrID, user.ID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "address deleted"})
}

func (h *UserHandler) SetDefaultAddress(c *gin.Context) {
	authID, tenantID, email := h.extractClaims(c)

	addrID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "INVALID_ID", "invalid uuid")
		return
	}

	user, err := h.svc.GetOrCreateProfile(c.Request.Context(), authID, tenantID, email)
	if err != nil {
		h.handleError(c, err)
		return
	}

	if err := h.svc.SetDefaultAddress(c.Request.Context(), addrID, user.ID); err != nil {
		h.handleError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "default address updated"})
}

func (h *UserHandler) Live(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *UserHandler) Ready(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) }

func (h *UserHandler) extractClaims(c *gin.Context) (authID, tenantID uuid.UUID, email string) {
	authID, _ = uuid.Parse(c.GetString("user_id"))
	tenantID, _ = uuid.Parse(c.GetString("tenant_id"))
	email = c.GetString("email")
	return
}

func (h *UserHandler) handleError(c *gin.Context, err error) {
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