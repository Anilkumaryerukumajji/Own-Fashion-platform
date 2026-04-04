package service

import (
	"context"
	"github.com/aurixya/fashion-platform/services/support-service/internal/model"
	"github.com/aurixya/fashion-platform/services/support-service/internal/repository"
	"go.uber.org/zap"
)

type TicketService interface {
	GetTickets(ctx context.Context, tenantID string, page, limit int) ([]*model.Ticket, int64, error)
	GetTicketByID(ctx context.Context, id string) (*model.Ticket, error)
	CreateTicket(ctx context.Context, ticket *model.Ticket) error
	UpdateTicketStatus(ctx context.Context, id, status string) error
	AddMessage(ctx context.Context, msg *model.TicketMessage) error
	GetMessages(ctx context.Context, ticketID string) ([]*model.TicketMessage, error)
}

type ticketService struct {
	repo repository.TicketRepository
	log  *zap.Logger
}

func NewTicketService(repo repository.TicketRepository, log *zap.Logger) TicketService {
	return &ticketService{repo: repo, log: log}
}

func (s *ticketService) GetTickets(ctx context.Context, tenantID string, page, limit int) ([]*model.Ticket, int64, error) {
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 20 }
	return s.repo.GetTickets(ctx, tenantID, page, limit)
}
func (s *ticketService) GetTicketByID(ctx context.Context, id string) (*model.Ticket, error) {
	return s.repo.GetTicketByID(ctx, id)
}
func (s *ticketService) CreateTicket(ctx context.Context, ticket *model.Ticket) error {
	return s.repo.CreateTicket(ctx, ticket)
}
func (s *ticketService) UpdateTicketStatus(ctx context.Context, id, status string) error {
	return s.repo.UpdateTicketStatus(ctx, id, status)
}
func (s *ticketService) AddMessage(ctx context.Context, msg *model.TicketMessage) error {
	return s.repo.AddMessage(ctx, msg)
}
func (s *ticketService) GetMessages(ctx context.Context, ticketID string) ([]*model.TicketMessage, error) {
	return s.repo.GetMessages(ctx, ticketID)
}
