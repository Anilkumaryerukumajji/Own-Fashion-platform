package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fashion-platform/shipping-service/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ShippingRepository interface {
	CreateShipment(ctx context.Context, shipment *model.Shipment, address model.ShipmentAddress) error
	GetShipmentByID(ctx context.Context, shipmentID uuid.UUID) (*model.Shipment, error)
	GetShipmentByOrderID(ctx context.Context, orderID uuid.UUID) (*model.Shipment, error)
	GetShipmentByTracking(ctx context.Context, trackingNumber string) (*model.Shipment, error)
	ListShipments(ctx context.Context, tenantID uuid.UUID, status string, limit, offset int) ([]model.Shipment, int64, error)
	UpdateShipment(ctx context.Context, shipmentID uuid.UUID, updates map[string]interface{}) error
	GetAddresses(ctx context.Context, shipmentID uuid.UUID) ([]model.ShipmentAddress, error)
	AddTrackingEvent(ctx context.Context, event *model.TrackingEvent) error
	GetTrackingEvents(ctx context.Context, shipmentID uuid.UUID) ([]model.TrackingEvent, error)
}

type shippingRepo struct {
	db *gorm.DB
}

func NewShippingRepository(db *gorm.DB) ShippingRepository {
	return &shippingRepo{db: db}
}

func (r *shippingRepo) CreateShipment(ctx context.Context, shipment *model.Shipment, address model.ShipmentAddress) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("shared.shipments").Create(shipment).Error; err != nil {
			return fmt.Errorf("ShippingRepo.CreateShipment: %w", err)
		}
		if err := tx.Table("shared.shipment_addresses").Create(&address).Error; err != nil {
			return fmt.Errorf("ShippingRepo.CreateShipment address: %w", err)
		}
		event := model.TrackingEvent{
			ID:          uuid.New(),
			ShipmentID:  shipment.ID,
			Status:      shipment.Status,
			Location:    "",
			Description: "Shipment created and awaiting pickup",
			EventTime:   time.Now(),
			CreatedAt:   time.Now(),
		}
		return tx.Table("shared.shipment_tracking_events").Create(&event).Error
	})
}

func (r *shippingRepo) GetShipmentByID(ctx context.Context, shipmentID uuid.UUID) (*model.Shipment, error) {
	var shipment model.Shipment
	err := r.db.WithContext(ctx).Table("shared.shipments").
		Where("id = ?", shipmentID).First(&shipment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ShippingRepo.GetShipmentByID: %w", err)
	}
	return &shipment, nil
}

func (r *shippingRepo) GetShipmentByOrderID(ctx context.Context, orderID uuid.UUID) (*model.Shipment, error) {
	var shipment model.Shipment
	err := r.db.WithContext(ctx).Table("shared.shipments").
		Where("order_id = ?", orderID).
		Order("created_at DESC").First(&shipment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ShippingRepo.GetShipmentByOrderID: %w", err)
	}
	return &shipment, nil
}

func (r *shippingRepo) GetShipmentByTracking(ctx context.Context, trackingNumber string) (*model.Shipment, error) {
	var shipment model.Shipment
	err := r.db.WithContext(ctx).Table("shared.shipments").
		Where("tracking_number = ?", trackingNumber).First(&shipment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ShippingRepo.GetShipmentByTracking: %w", err)
	}
	return &shipment, nil
}

func (r *shippingRepo) ListShipments(ctx context.Context, tenantID uuid.UUID, status string, limit, offset int) ([]model.Shipment, int64, error) {
	query := r.db.WithContext(ctx).Table("shared.shipments").
		Where("tenant_id = ?", tenantID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	query.Count(&total)
	var shipments []model.Shipment
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&shipments).Error; err != nil {
		return nil, 0, fmt.Errorf("ShippingRepo.ListShipments: %w", err)
	}
	return shipments, total, nil
}

func (r *shippingRepo) UpdateShipment(ctx context.Context, shipmentID uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Table("shared.shipments").
		Where("id = ?", shipmentID).Updates(updates).Error
}

func (r *shippingRepo) GetAddresses(ctx context.Context, shipmentID uuid.UUID) ([]model.ShipmentAddress, error) {
	var addresses []model.ShipmentAddress
	if err := r.db.WithContext(ctx).Table("shared.shipment_addresses").
		Where("shipment_id = ?", shipmentID).Find(&addresses).Error; err != nil {
		return nil, fmt.Errorf("ShippingRepo.GetAddresses: %w", err)
	}
	return addresses, nil
}

func (r *shippingRepo) AddTrackingEvent(ctx context.Context, event *model.TrackingEvent) error {
	if err := r.db.WithContext(ctx).Table("shared.shipment_tracking_events").Create(event).Error; err != nil {
		return fmt.Errorf("ShippingRepo.AddTrackingEvent: %w", err)
	}
	return nil
}

func (r *shippingRepo) GetTrackingEvents(ctx context.Context, shipmentID uuid.UUID) ([]model.TrackingEvent, error) {
	var events []model.TrackingEvent
	if err := r.db.WithContext(ctx).Table("shared.shipment_tracking_events").
		Where("shipment_id = ?", shipmentID).
		Order("event_time ASC").Find(&events).Error; err != nil {
		return nil, fmt.Errorf("ShippingRepo.GetTrackingEvents: %w", err)
	}
	return events, nil
}
