package repository

import (
	"context"
	"fmt"
	"time"
	"github.com/aurixya/fashion-platform/services/support-service/internal/model"
	"gorm.io/gorm"
)

type TicketRepository interface {
	GetTickets(ctx context.Context, tenantID string, page, limit int) ([]*model.Ticket, int64, error)
	GetTicketByID(ctx context.Context, id string) (*model.Ticket, error)
	CreateTicket(ctx context.Context, ticket *model.Ticket) error
	UpdateTicketStatus(ctx context.Context, id, status string) error
	AddMessage(ctx context.Context, msg *model.TicketMessage) error
	GetMessages(ctx context.Context, ticketID string) ([]*model.TicketMessage, error)
}

type ticketRepo struct{ db *gorm.DB }

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepo{db: db}
}

func (r *ticketRepo) GetTickets(ctx context.Context, tenantID string, page, limit int) ([]*model.Ticket, int64, error) {
	var tickets []*model.Ticket
	var total int64
	offset := (page - 1) * limit
	q := r.db.WithContext(ctx).Model(&model.Ticket{}).Where("tenant_id = ?", tenantID)
	q.Count(&total)
	err := q.Offset(offset).Limit(limit).Order("created_at DESC").Find(&tickets).Error
	return tickets, total, err
}

func (r *ticketRepo) GetTicketByID(ctx context.Context, id string) (*model.Ticket, error) {
	var ticket model.Ticket
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&ticket).Error
	return &ticket, err
}

func (r *ticketRepo) CreateTicket(ctx context.Context, ticket *model.Ticket) error {
	ticket.TicketNumber = fmt.Sprintf("TKT-%d", time.Now().UnixMilli())
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *ticketRepo) UpdateTicketStatus(ctx context.Context, id, status string) error {
	updates := map[string]interface{}{"status": status}
	if status == "resolved" {
		now := time.Now()
		updates["resolved_at"] = now
	}
	return r.db.WithContext(ctx).Model(&model.Ticket{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ticketRepo) AddMessage(ctx context.Context, msg *model.TicketMessage) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

func (r *ticketRepo) GetMessages(ctx context.Context, ticketID string) ([]*model.TicketMessage, error) {
	var msgs []*model.TicketMessage
	err := r.db.WithContext(ctx).Where("ticket_id = ?", ticketID).Order("created_at ASC").Find(&msgs).Error
	return msgs, err
}
