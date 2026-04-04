package service

import (
	"context"
	"fmt"
	"time"

	"github.com/fashion-platform/shipping-service/internal/model"
	"github.com/fashion-platform/shipping-service/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ShippingService interface {
	CreateShipment(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateShipmentRequest) (*model.ShipmentResponse, error)
	GetShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*model.ShipmentResponse, error)
	GetShipmentByOrder(ctx context.Context, tenantID, orderID uuid.UUID) (*model.ShipmentResponse, error)
	GetShipmentByTracking(ctx context.Context, trackingNumber string) (*model.ShipmentResponse, error)
	ListShipments(ctx context.Context, tenantID uuid.UUID, status string, limit, offset int) ([]model.Shipment, int64, error)
	UpdateShipment(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.UpdateShipmentRequest) (*model.ShipmentResponse, error)
	UpdateStatus(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.UpdateStatusRequest) (*model.ShipmentResponse, error)
	AddTrackingEvent(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.AddTrackingEventRequest) (*model.ShipmentResponse, error)
	CancelShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*model.ShipmentResponse, error)
}

type shippingService struct {
	repo repository.ShippingRepository
	log  *zap.Logger
}

func NewShippingService(repo repository.ShippingRepository, log *zap.Logger) ShippingService {
	return &shippingService{repo: repo, log: log}
}

func (s *shippingService) CreateShipment(ctx context.Context, tenantID, userID uuid.UUID, req *model.CreateShipmentRequest) (*model.ShipmentResponse, error) {
	orderID, _ := uuid.Parse(req.OrderID)
	var estimatedDelivery *time.Time
	if req.EstimatedDelivery != "" {
		if t, err := time.Parse(time.RFC3339, req.EstimatedDelivery); err == nil {
			estimatedDelivery = &t
		}
	} else {
		t := time.Now().Add(5 * 24 * time.Hour)
		estimatedDelivery = &t
	}
	trackingNumber := generateTrackingNumber(req.Carrier)
	trackingURL := generateTrackingURL(req.Carrier, trackingNumber)
	shipment := &model.Shipment{
		ID:                uuid.New(),
		TenantID:          tenantID,
		OrderID:           orderID,
		UserID:            userID,
		Status:            model.ShipmentStatusPending,
		Carrier:           req.Carrier,
		TrackingNumber:    trackingNumber,
		TrackingURL:       trackingURL,
		EstimatedDelivery: estimatedDelivery,
		Weight:            req.Weight,
		Notes:             req.Notes,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	dest := buildAddress(shipment.ID, "destination", &req.DestinationAddress)
	if err := s.repo.CreateShipment(ctx, shipment, dest); err != nil {
		return nil, fmt.Errorf("ShippingService.CreateShipment: %w", err)
	}
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) GetShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.GetShipment: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) GetShipmentByOrder(ctx context.Context, tenantID, orderID uuid.UUID) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.GetShipmentByOrder: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, nil
	}
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) GetShipmentByTracking(ctx context.Context, trackingNumber string) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByTracking(ctx, trackingNumber)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.GetShipmentByTracking: %w", err)
	}
	if shipment == nil {
		return nil, nil
	}
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) ListShipments(ctx context.Context, tenantID uuid.UUID, status string, limit, offset int) ([]model.Shipment, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListShipments(ctx, tenantID, status, limit, offset)
}

func (s *shippingService) UpdateShipment(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.UpdateShipmentRequest) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.UpdateShipment: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, fmt.Errorf("shipment not found")
	}
	updates := map[string]interface{}{}
	if req.TrackingNumber != "" {
		updates["tracking_number"] = req.TrackingNumber
	}
	if req.TrackingURL != "" {
		updates["tracking_url"] = req.TrackingURL
	}
	if req.Notes != "" {
		updates["notes"] = req.Notes
	}
	if req.EstimatedDelivery != "" {
		if t, err := time.Parse(time.RFC3339, req.EstimatedDelivery); err == nil {
			updates["estimated_delivery"] = t
		}
	}
	if err := s.repo.UpdateShipment(ctx, shipmentID, updates); err != nil {
		return nil, fmt.Errorf("ShippingService.UpdateShipment: %w", err)
	}
	return s.GetShipment(ctx, tenantID, shipmentID)
}

func (s *shippingService) UpdateStatus(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.UpdateStatusRequest) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.UpdateStatus: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, fmt.Errorf("shipment not found")
	}
	updates := map[string]interface{}{"status": req.Status}
	now := time.Now()
	switch req.Status {
	case model.ShipmentStatusShipped:
		updates["shipped_at"] = now
	case model.ShipmentStatusDelivered:
		updates["delivered_at"] = now
	}
	if err := s.repo.UpdateShipment(ctx, shipmentID, updates); err != nil {
		return nil, fmt.Errorf("ShippingService.UpdateStatus: %w", err)
	}
	desc := req.Description
	if desc == "" {
		desc = fmt.Sprintf("Shipment status updated to %s", req.Status)
	}
	event := &model.TrackingEvent{
		ID:          uuid.New(),
		ShipmentID:  shipmentID,
		Status:      req.Status,
		Location:    req.Location,
		Description: desc,
		EventTime:   now,
		CreatedAt:   now,
	}
	_ = s.repo.AddTrackingEvent(ctx, event)
	return s.GetShipment(ctx, tenantID, shipmentID)
}

func (s *shippingService) AddTrackingEvent(ctx context.Context, tenantID, shipmentID uuid.UUID, req *model.AddTrackingEventRequest) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.AddTrackingEvent: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, fmt.Errorf("shipment not found")
	}
	eventTime := time.Now()
	if req.EventTime != "" {
		if t, err := time.Parse(time.RFC3339, req.EventTime); err == nil {
			eventTime = t
		}
	}
	event := &model.TrackingEvent{
		ID:          uuid.New(),
		ShipmentID:  shipmentID,
		Status:      req.Status,
		Location:    req.Location,
		Description: req.Description,
		EventTime:   eventTime,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.AddTrackingEvent(ctx, event); err != nil {
		return nil, fmt.Errorf("ShippingService.AddTrackingEvent: %w", err)
	}
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) CancelShipment(ctx context.Context, tenantID, shipmentID uuid.UUID) (*model.ShipmentResponse, error) {
	shipment, err := s.repo.GetShipmentByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("ShippingService.CancelShipment: %w", err)
	}
	if shipment == nil || shipment.TenantID != tenantID {
		return nil, fmt.Errorf("shipment not found")
	}
	if shipment.Status == model.ShipmentStatusDelivered {
		return nil, fmt.Errorf("cannot cancel a delivered shipment")
	}
	if shipment.Status == model.ShipmentStatusCancelled {
		return nil, fmt.Errorf("shipment is already cancelled")
	}
	now := time.Now()
	if err := s.repo.UpdateShipment(ctx, shipmentID, map[string]interface{}{"status": model.ShipmentStatusCancelled}); err != nil {
		return nil, fmt.Errorf("ShippingService.CancelShipment: %w", err)
	}
	event := &model.TrackingEvent{
		ID:          uuid.New(),
		ShipmentID:  shipmentID,
		Status:      model.ShipmentStatusCancelled,
		Description: "Shipment cancelled",
		EventTime:   now,
		CreatedAt:   now,
	}
	_ = s.repo.AddTrackingEvent(ctx, event)
	shipment.Status = model.ShipmentStatusCancelled
	return s.buildResponse(ctx, shipment)
}

func (s *shippingService) buildResponse(ctx context.Context, shipment *model.Shipment) (*model.ShipmentResponse, error) {
	addresses, _ := s.repo.GetAddresses(ctx, shipment.ID)
	events, _ := s.repo.GetTrackingEvents(ctx, shipment.ID)
	resp := &model.ShipmentResponse{
		ID:                shipment.ID,
		TenantID:          shipment.TenantID,
		OrderID:           shipment.OrderID,
		UserID:            shipment.UserID,
		Status:            shipment.Status,
		Carrier:           shipment.Carrier,
		TrackingNumber:    shipment.TrackingNumber,
		TrackingURL:       shipment.TrackingURL,
		EstimatedDelivery: shipment.EstimatedDelivery,
		ShippedAt:         shipment.ShippedAt,
		DeliveredAt:       shipment.DeliveredAt,
		Weight:            shipment.Weight,
		Notes:             shipment.Notes,
		TrackingEvents:    events,
		CreatedAt:         shipment.CreatedAt,
		UpdatedAt:         shipment.UpdatedAt,
	}
	for i := range addresses {
		if addresses[i].Type == "destination" {
			resp.DestinationAddress = &addresses[i]
		}
	}
	return resp, nil
}

func buildAddress(shipmentID uuid.UUID, addrType string, input *model.AddressInput) model.ShipmentAddress {
	country := input.Country
	if country == "" {
		country = "IN"
	}
	return model.ShipmentAddress{
		ID:           uuid.New(),
		ShipmentID:   shipmentID,
		Type:         addrType,
		FullName:     input.FullName,
		Phone:        input.Phone,
		AddressLine1: input.AddressLine1,
		AddressLine2: input.AddressLine2,
		City:         input.City,
		State:        input.State,
		PostalCode:   input.PostalCode,
		Country:      country,
	}
}

func generateTrackingNumber(carrier string) string {
	prefix := map[string]string{
		"bluedart":  "BD",
		"dtdc":      "DT",
		"delhivery": "DL",
		"ekart":     "EK",
		"self_ship": "SS",
	}
	p := prefix[carrier]
	if p == "" {
		p = "SH"
	}
	return fmt.Sprintf("%s%d", p, time.Now().UnixMilli())
}

func generateTrackingURL(carrier, trackingNumber string) string {
	urls := map[string]string{
		"bluedart":  "https://www.bluedart.com/tracking/",
		"dtdc":      "https://www.dtdc.in/trace.asp?",
		"delhivery": "https://www.delhivery.com/track/package/",
		"ekart":     "https://ekartlogistics.com/track/",
	}
	if base, ok := urls[carrier]; ok {
		return base + trackingNumber
	}
	return ""
}
