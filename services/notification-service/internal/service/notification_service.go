package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fashion-platform/notification-service/internal/model"
	"github.com/fashion-platform/notification-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NotificationService interface {
	Send(ctx context.Context, tenantID uuid.UUID, req *model.SendNotificationRequest) (*model.Notification, error)
	ProcessKafkaEvent(ctx context.Context, event *model.KafkaEvent) error
	ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, channel, status string, limit, offset int) ([]model.Notification, int64, error)
	GetNotification(ctx context.Context, tenantID, id uuid.UUID) (*model.Notification, error)
	UpsertTemplate(ctx context.Context, tenantID uuid.UUID, req *model.CreateTemplateRequest) (*model.NotificationTemplate, error)
	ListTemplates(ctx context.Context, tenantID uuid.UUID) ([]model.NotificationTemplate, error)
	UpdatePreference(ctx context.Context, tenantID, userID uuid.UUID, req *model.UpdatePreferenceRequest) error
	ListPreferences(ctx context.Context, tenantID, userID uuid.UUID) ([]model.NotificationPreference, error)
}

type notificationService struct {
	repo repository.NotificationRepository
	log  *zap.Logger
}

func NewNotificationService(repo repository.NotificationRepository, log *zap.Logger) NotificationService {
	return &notificationService{repo: repo, log: log}
}

func (s *notificationService) Send(ctx context.Context, tenantID uuid.UUID, req *model.SendNotificationRequest) (*model.Notification, error) {
	userID, _ := uuid.Parse(req.UserID)

	// Check preference
	pref, _ := s.repo.GetPreference(ctx, tenantID, userID, req.Channel, req.Type)
	if pref != nil && !pref.Enabled {
		n := &model.Notification{
			ID:        uuid.New(),
			TenantID:  tenantID,
			UserID:    userID,
			Channel:   req.Channel,
			Type:      req.Type,
			Subject:   req.Subject,
			Body:      req.Body,
			Recipient: req.Recipient,
			Status:    model.StatusSkipped,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		s.repo.CreateNotification(ctx, n)
		return n, nil
	}

	n := &model.Notification{
		ID:        uuid.New(),
		TenantID:  tenantID,
		UserID:    userID,
		Channel:   req.Channel,
		Type:      req.Type,
		Subject:   req.Subject,
		Body:      req.Body,
		Recipient: req.Recipient,
		Status:    model.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateNotification(ctx, n); err != nil {
		return nil, fmt.Errorf("NotificationService.Send create: %w", err)
	}

	// Simulate sending
	err := s.dispatch(n)
	now := time.Now()
	if err != nil {
		s.repo.UpdateNotificationStatus(ctx, n.ID, model.StatusFailed, err.Error(), nil)
		n.Status = model.StatusFailed
	} else {
		s.repo.UpdateNotificationStatus(ctx, n.ID, model.StatusSent, "", &now)
		n.Status = model.StatusSent
		n.SentAt = &now
	}
	return n, nil
}

func (s *notificationService) dispatch(n *model.Notification) error {
	// Simulated dispatch - in production integrate with SES/Twilio/FCM
	s.log.Info("notification_dispatched",
		zap.String("channel", n.Channel),
		zap.String("type", n.Type),
		zap.String("recipient", n.Recipient),
		zap.String("id", n.ID.String()),
	)
	return nil // always succeeds in dev
}

func (s *notificationService) ProcessKafkaEvent(ctx context.Context, event *model.KafkaEvent) error {
	tenantID, err := uuid.Parse(event.TenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant_id in event: %w", err)
	}
	userID, err := uuid.Parse(event.UserID)
	if err != nil {
		return fmt.Errorf("invalid user_id in event: %w", err)
	}

	subject, body := s.buildMessage(event)
	channels := []string{model.ChannelEmail, model.ChannelSMS}

	for _, channel := range channels {
		// Check for template override
		tmpl, _ := s.repo.GetTemplate(ctx, tenantID, event.EventType, channel)
		finalSubject := subject
		finalBody := body
		if tmpl != nil {
			finalSubject = tmpl.Subject
			finalBody = s.interpolate(tmpl.Body, event.Data)
		}

		recipient := s.extractRecipient(channel, event.Data)
		if recipient == "" {
			continue
		}

		req := &model.SendNotificationRequest{
			UserID:    userID.String(),
			Channel:   channel,
			Type:      event.EventType,
			Recipient: recipient,
			Subject:   finalSubject,
			Body:      finalBody,
		}
		if _, err := s.Send(ctx, tenantID, req); err != nil {
			s.log.Error("kafka_event_send_failed",
				zap.String("event_type", event.EventType),
				zap.String("channel", channel),
				zap.Error(err),
			)
		}
	}
	return nil
}

func (s *notificationService) buildMessage(event *model.KafkaEvent) (subject, body string) {
	data := event.Data
	switch event.EventType {
	case model.TypeOrderPlaced:
		subject = "Order Confirmed!"
		body = fmt.Sprintf("Your order #%v has been placed successfully. Total: ₹%v", data["order_id"], data["total"])
	case model.TypeOrderShipped:
		subject = "Your order is on its way!"
		body = fmt.Sprintf("Order #%v has been shipped. Tracking: %v", data["order_id"], data["tracking_number"])
	case model.TypeOrderDelivered:
		subject = "Order Delivered!"
		body = fmt.Sprintf("Your order #%v has been delivered. Hope you love it!", data["order_id"])
	case model.TypeOrderCancelled:
		subject = "Order Cancelled"
		body = fmt.Sprintf("Your order #%v has been cancelled. Refund will be processed in 5-7 days.", data["order_id"])
	case model.TypePaymentSuccess:
		subject = "Payment Successful"
		body = fmt.Sprintf("Payment of ₹%v received for order #%v.", data["amount"], data["order_id"])
	case model.TypePaymentFailed:
		subject = "Payment Failed"
		body = fmt.Sprintf("Payment for order #%v failed. Please retry.", data["order_id"])
	case model.TypeWelcome:
		subject = "Welcome to Allen Solly!"
		body = fmt.Sprintf("Hi %v! Welcome aboard. Enjoy 10%% off your first order.", data["name"])
	default:
		subject = "Notification"
		body = fmt.Sprintf("You have a new notification: %v", event.EventType)
	}
	return
}

func (s *notificationService) interpolate(template string, data map[string]interface{}) string {
	result := template
	for k, v := range data {
		result = strings.ReplaceAll(result, "{{"+k+"}}", fmt.Sprintf("%v", v))
	}
	return result
}

func (s *notificationService) extractRecipient(channel string, data map[string]interface{}) string {
	switch channel {
	case model.ChannelEmail:
		if v, ok := data["email"]; ok {
			return fmt.Sprintf("%v", v)
		}
	case model.ChannelSMS:
		if v, ok := data["phone"]; ok {
			return fmt.Sprintf("%v", v)
		}
	case model.ChannelPush:
		if v, ok := data["device_token"]; ok {
			return fmt.Sprintf("%v", v)
		}
	}
	return ""
}

func (s *notificationService) ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, channel, status string, limit, offset int) ([]model.Notification, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	notifications, total, err := s.repo.ListNotifications(ctx, tenantID, userID, channel, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("NotificationService.List: %w", err)
	}
	if notifications == nil {
		notifications = []model.Notification{}
	}
	return notifications, total, nil
}

func (s *notificationService) GetNotification(ctx context.Context, tenantID, id uuid.UUID) (*model.Notification, error) {
	n, err := s.repo.GetNotification(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("NotificationService.Get: %w", err)
	}
	if n == nil || n.TenantID != tenantID {
		return nil, nil
	}
	return n, nil
}

func (s *notificationService) UpsertTemplate(ctx context.Context, tenantID uuid.UUID, req *model.CreateTemplateRequest) (*model.NotificationTemplate, error) {
	t := &model.NotificationTemplate{
		ID:        uuid.New(),
		TenantID:  tenantID,
		Type:      req.Type,
		Channel:   req.Channel,
		Subject:   req.Subject,
		Body:      req.Body,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.UpsertTemplate(ctx, t); err != nil {
		return nil, fmt.Errorf("NotificationService.UpsertTemplate: %w", err)
	}
	return t, nil
}

func (s *notificationService) ListTemplates(ctx context.Context, tenantID uuid.UUID) ([]model.NotificationTemplate, error) {
	templates, err := s.repo.ListTemplates(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("NotificationService.ListTemplates: %w", err)
	}
	if templates == nil {
		templates = []model.NotificationTemplate{}
	}
	return templates, nil
}

func (s *notificationService) UpdatePreference(ctx context.Context, tenantID, userID uuid.UUID, req *model.UpdatePreferenceRequest) error {
	p := &model.NotificationPreference{
		ID:        uuid.New(),
		TenantID:  tenantID,
		UserID:    userID,
		Channel:   req.Channel,
		Type:      req.Type,
		Enabled:   req.Enabled,
		UpdatedAt: time.Now(),
	}
	return s.repo.UpsertPreference(ctx, p)
}

func (s *notificationService) ListPreferences(ctx context.Context, tenantID, userID uuid.UUID) ([]model.NotificationPreference, error) {
	prefs, err := s.repo.ListPreferences(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("NotificationService.ListPreferences: %w", err)
	}
	if prefs == nil {
		prefs = []model.NotificationPreference{}
	}
	return prefs, nil
}
