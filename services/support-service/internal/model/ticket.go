package model

import (
	"time"
	"github.com/google/uuid"
)

type Ticket struct {
	ID           uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null"`
	UserID       uuid.UUID  `json:"user_id" gorm:"type:uuid;not null"`
	TicketNumber string     `json:"ticket_number" gorm:"uniqueIndex"`
	Subject      string     `json:"subject" gorm:"not null"`
	Description  string     `json:"description"`
	Category     string     `json:"category" gorm:"default:general"`
	Priority     string     `json:"priority" gorm:"default:medium"`
	Status       string     `json:"status" gorm:"default:open"`
	AssignedTo   *uuid.UUID `json:"assigned_to,omitempty" gorm:"type:uuid"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" gorm:"index"`
}

type TicketMessage struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TicketID   uuid.UUID `json:"ticket_id" gorm:"type:uuid;not null"`
	SenderID   uuid.UUID `json:"sender_id" gorm:"type:uuid;not null"`
	SenderRole string    `json:"sender_role" gorm:"default:customer"`
	Message    string    `json:"message" gorm:"not null"`
	IsInternal bool      `json:"is_internal" gorm:"default:false"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Ticket) TableName() string        { return "shared.support_tickets" }
func (TicketMessage) TableName() string { return "shared.support_messages" }
