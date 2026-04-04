package http

import (
	"net/http"
	"strconv"
	"github.com/aurixya/fashion-platform/services/support-service/internal/model"
	"github.com/aurixya/fashion-platform/services/support-service/internal/service"
	"github.com/aurixya/fashion-platform/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TicketHandler struct {
	svc service.TicketService
	log *zap.Logger
}

func NewTicketHandler(svc service.TicketService, log *zap.Logger) *TicketHandler {
	return &TicketHandler{svc: svc, log: log}
}

func (h *TicketHandler) RegisterRoutes(r *gin.Engine) {
	v1 := r.Group("/api/v1/support")
	v1.GET("/tickets", h.GetTickets)
	v1.POST("/tickets", h.CreateTicket)
	v1.GET("/tickets/:id", h.GetTicketByID)
	v1.PATCH("/tickets/:id/status", h.UpdateStatus)
	v1.GET("/tickets/:id/messages", h.GetMessages)
	v1.POST("/tickets/:id/messages", h.AddMessage)
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
}

func (h *TicketHandler) GetTickets(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	page, _  := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	tickets, total, err := h.svc.GetTickets(c.Request.Context(), tenantID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"tickets": tickets, "total": total})
}

func (h *TicketHandler) GetTicketByID(c *gin.Context) {
	ticket, err := h.svc.GetTicketByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "ticket not found")
		return
	}
	response.Success(c, http.StatusOK, ticket)
}

func (h *TicketHandler) CreateTicket(c *gin.Context) {
	var ticket model.Ticket
	if err := c.ShouldBindJSON(&ticket); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	ticket.ID = uuid.New()
	if err := h.svc.CreateTicket(c.Request.Context(), &ticket); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, ticket)
}

func (h *TicketHandler) UpdateStatus(c *gin.Context) {
	var body struct{ Status string `json:"status"` }
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	if err := h.svc.UpdateTicketStatus(c.Request.Context(), c.Param("id"), body.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"message": "status updated"})
}

func (h *TicketHandler) GetMessages(c *gin.Context) {
	msgs, err := h.svc.GetMessages(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusOK, gin.H{"messages": msgs})
}

func (h *TicketHandler) AddMessage(c *gin.Context) {
	var msg model.TicketMessage
	if err := c.ShouldBindJSON(&msg); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}
	msg.ID = uuid.New()
	ticketID, _ := uuid.Parse(c.Param("id"))
	msg.TicketID = ticketID
	if err := h.svc.AddMessage(c.Request.Context(), &msg); err != nil {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, msg)
}
