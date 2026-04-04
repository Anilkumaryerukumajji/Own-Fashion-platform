package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/notification-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, n *model.Notification) error
	UpdateNotificationStatus(ctx context.Context, id uuid.UUID, status, errMsg string, sentAt *time.Time) error
	ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, channel, status string, limit, offset int) ([]model.Notification, int64, error)
	GetNotification(ctx context.Context, id uuid.UUID) (*model.Notification, error)

	UpsertTemplate(ctx context.Context, t *model.NotificationTemplate) error
	GetTemplate(ctx context.Context, tenantID uuid.UUID, nType, channel string) (*model.NotificationTemplate, error)
	ListTemplates(ctx context.Context, tenantID uuid.UUID) ([]model.NotificationTemplate, error)

	UpsertPreference(ctx context.Context, p *model.NotificationPreference) error
	GetPreference(ctx context.Context, tenantID, userID uuid.UUID, channel, nType string) (*model.NotificationPreference, error)
	ListPreferences(ctx context.Context, tenantID, userID uuid.UUID) ([]model.NotificationPreference, error)
}

type notificationRepo struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepo{db: db}
}

func (r *notificationRepo) CreateNotification(ctx context.Context, n *model.Notification) error {
	if err := r.db.WithContext(ctx).Table("shared.notifications").Create(n).Error; err != nil {
		return fmt.Errorf("NotificationRepo.Create: %w", err)
	}
	return nil
}

func (r *notificationRepo) UpdateNotificationStatus(ctx context.Context, id uuid.UUID, status, errMsg string, sentAt *time.Time) error {
	updates := map[string]interface{}{
		"status":     status,
		"error_msg":  errMsg,
		"updated_at": time.Now(),
	}
	if sentAt != nil {
		updates["sent_at"] = sentAt
	}
	return r.db.WithContext(ctx).Table("shared.notifications").
		Where("id = ?", id).Updates(updates).Error
}

func (r *notificationRepo) ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, channel, status string, limit, offset int) ([]model.Notification, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.notifications").
		Where("tenant_id = ?", tenantID)
	if userID != uuid.Nil {
		query = query.Where("user_id = ?", userID)
	}
	if channel != "" {
		query = query.Where("channel = ?", channel)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	query.Count(&total)
	var notifications []model.Notification
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&notifications).Error; err != nil {
		return nil, 0, fmt.Errorf("NotificationRepo.List: %w", err)
	}
	return notifications, total, nil
}

func (r *notificationRepo) GetNotification(ctx context.Context, id uuid.UUID) (*model.Notification, error) {
	var n model.Notification
	err := r.db.WithContext(ctx).Table("shared.notifications").
		Where("id = ?", id).First(&n).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &n, err
}

func (r *notificationRepo) UpsertTemplate(ctx context.Context, t *model.NotificationTemplate) error {
	return r.db.WithContext(ctx).Table("shared.notification_templates").
		Where("tenant_id = ? AND type = ? AND channel = ?", t.TenantID, t.Type, t.Channel).
		Assign(map[string]interface{}{
			"subject":    t.Subject,
			"body":       t.Body,
			"is_active":  t.IsActive,
			"updated_at": time.Now(),
		}).FirstOrCreate(t).Error
}

func (r *notificationRepo) GetTemplate(ctx context.Context, tenantID uuid.UUID, nType, channel string) (*model.NotificationTemplate, error) {
	var t model.NotificationTemplate
	err := r.db.WithContext(ctx).Table("shared.notification_templates").
		Where("tenant_id = ? AND type = ? AND channel = ? AND is_active = true", tenantID, nType, channel).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}

func (r *notificationRepo) ListTemplates(ctx context.Context, tenantID uuid.UUID) ([]model.NotificationTemplate, error) {
	var templates []model.NotificationTemplate
	if err := r.db.WithContext(ctx).Table("shared.notification_templates").
		Where("tenant_id = ?", tenantID).
		Order("type, channel").Find(&templates).Error; err != nil {
		return nil, fmt.Errorf("NotificationRepo.ListTemplates: %w", err)
	}
	return templates, nil
}

func (r *notificationRepo) UpsertPreference(ctx context.Context, p *model.NotificationPreference) error {
	return r.db.WithContext(ctx).Table("shared.notification_preferences").
		Where("tenant_id = ? AND user_id = ? AND channel = ? AND type = ?", p.TenantID, p.UserID, p.Channel, p.Type).
		Assign(map[string]interface{}{
			"enabled":    p.Enabled,
			"updated_at": time.Now(),
		}).FirstOrCreate(p).Error
}

func (r *notificationRepo) GetPreference(ctx context.Context, tenantID, userID uuid.UUID, channel, nType string) (*model.NotificationPreference, error) {
	var p model.NotificationPreference
	err := r.db.WithContext(ctx).Table("shared.notification_preferences").
		Where("tenant_id = ? AND user_id = ? AND channel = ? AND type = ?", tenantID, userID, channel, nType).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *notificationRepo) ListPreferences(ctx context.Context, tenantID, userID uuid.UUID) ([]model.NotificationPreference, error) {
	var prefs []model.NotificationPreference
	if err := r.db.WithContext(ctx).Table("shared.notification_preferences").
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Find(&prefs).Error; err != nil {
		return nil, fmt.Errorf("NotificationRepo.ListPreferences: %w", err)
	}
	return prefs, nil
}
