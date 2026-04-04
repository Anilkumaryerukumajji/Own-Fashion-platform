package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	ChannelEmail = "email"
	ChannelSMS   = "sms"
	ChannelPush  = "push"

	StatusPending   = "pending"
	StatusSent      = "sent"
	StatusFailed    = "failed"
	StatusSkipped   = "skipped"

	TypeOrderPlaced    = "order.placed"
	TypeOrderShipped   = "order.shipped"
	TypeOrderDelivered = "order.delivered"
	TypeOrderCancelled = "order.cancelled"
	TypePaymentSuccess = "payment.success"
	TypePaymentFailed  = "payment.failed"
	TypeWelcome        = "user.welcome"
	TypePasswordReset  = "user.password_reset"
	TypePromotion      = "promotion.offer"
)

type Notification struct {
	ID         uuid.UUID  `json:"id"`
	TenantID   uuid.UUID  `json:"tenant_id"`
	UserID     uuid.UUID  `json:"user_id"`
	Channel    string     `json:"channel"`
	Type       string     `json:"type"`
	Subject    string     `json:"subject"`
	Body       string     `json:"body"`
	Recipient  string     `json:"recipient"`
	Status     string     `json:"status"`
	ErrorMsg   string     `json:"error_msg,omitempty"`
	Metadata   string     `json:"metadata,omitempty"`
	SentAt     *time.Time `json:"sent_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type NotificationTemplate struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Type      string    `json:"type"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationPreference struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	UserID    uuid.UUID `json:"user_id"`
	Channel   string    `json:"channel"`
	Type      string    `json:"type"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Kafka event payloads
type KafkaEvent struct {
	EventType string                 `json:"event_type"`
	TenantID  string                 `json:"tenant_id"`
	UserID    string                 `json:"user_id"`
	Data      map[string]interface{} `json:"data"`
	Timestamp string                 `json:"timestamp"`
}

// API requests
type SendNotificationRequest struct {
	UserID    string `json:"user_id"   binding:"required,uuid"`
	Channel   string `json:"channel"   binding:"required,oneof=email sms push"`
	Type      string `json:"type"      binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	Subject   string `json:"subject"   binding:"omitempty"`
	Body      string `json:"body"      binding:"required"`
}

type CreateTemplateRequest struct {
	Type    string `json:"type"    binding:"required"`
	Channel string `json:"channel" binding:"required,oneof=email sms push"`
	Subject string `json:"subject" binding:"omitempty"`
	Body    string `json:"body"    binding:"required"`
}

type UpdatePreferenceRequest struct {
	Channel string `json:"channel" binding:"required,oneof=email sms push"`
	Type    string `json:"type"    binding:"required"`
	Enabled bool   `json:"enabled"`
}
