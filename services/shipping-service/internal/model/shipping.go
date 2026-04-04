package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	ShipmentStatusPending   = "pending"
	ShipmentStatusProcessing = "processing"
	ShipmentStatusShipped   = "shipped"
	ShipmentStatusInTransit = "in_transit"
	ShipmentStatusOutForDel = "out_for_delivery"
	ShipmentStatusDelivered = "delivered"
	ShipmentStatusFailed    = "failed"
	ShipmentStatusReturned  = "returned"
	ShipmentStatusCancelled = "cancelled"
)

const (
	CarrierBlueDart  = "bluedart"
	CarrierDTDC      = "dtdc"
	CarrierDelhivery = "delhivery"
	CarrierEkart     = "ekart"
	CarrierSelfShip  = "self_ship"
)

type Shipment struct {
	ID                uuid.UUID  `json:"id"                 db:"id"`
	TenantID          uuid.UUID  `json:"tenant_id"          db:"tenant_id"`
	OrderID           uuid.UUID  `json:"order_id"           db:"order_id"`
	UserID            uuid.UUID  `json:"user_id"            db:"user_id"`
	Status            string     `json:"status"             db:"status"`
	Carrier           string     `json:"carrier"            db:"carrier"`
	TrackingNumber    string     `json:"tracking_number"    db:"tracking_number"`
	TrackingURL       string     `json:"tracking_url"       db:"tracking_url"`
	EstimatedDelivery *time.Time `json:"estimated_delivery" db:"estimated_delivery"`
	ShippedAt         *time.Time `json:"shipped_at"         db:"shipped_at"`
	DeliveredAt       *time.Time `json:"delivered_at"       db:"delivered_at"`
	Weight            float64    `json:"weight"             db:"weight"`
	Notes             string     `json:"notes"              db:"notes"`
	CreatedAt         time.Time  `json:"created_at"         db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"         db:"updated_at"`
}

type ShipmentAddress struct {
	ID           uuid.UUID `json:"id"            db:"id"`
	ShipmentID   uuid.UUID `json:"shipment_id"   db:"shipment_id"`
	Type         string    `json:"type"          db:"type"`
	FullName     string    `json:"full_name"     db:"full_name"`
	Phone        string    `json:"phone"         db:"phone"`
	AddressLine1 string    `json:"address_line1" db:"address_line1"`
	AddressLine2 string    `json:"address_line2" db:"address_line2"`
	City         string    `json:"city"          db:"city"`
	State        string    `json:"state"         db:"state"`
	PostalCode   string    `json:"postal_code"   db:"postal_code"`
	Country      string    `json:"country"       db:"country"`
}

type TrackingEvent struct {
	ID          uuid.UUID `json:"id"          db:"id"`
	ShipmentID  uuid.UUID `json:"shipment_id" db:"shipment_id"`
	Status      string    `json:"status"      db:"status"`
	Location    string    `json:"location"    db:"location"`
	Description string    `json:"description" db:"description"`
	EventTime   time.Time `json:"event_time"  db:"event_time"`
	CreatedAt   time.Time `json:"created_at"  db:"created_at"`
}

type AddressInput struct {
	FullName     string `json:"full_name"     binding:"required"`
	Phone        string `json:"phone"         binding:"required"`
	AddressLine1 string `json:"address_line1" binding:"required"`
	AddressLine2 string `json:"address_line2" binding:"omitempty"`
	City         string `json:"city"          binding:"required"`
	State        string `json:"state"         binding:"required"`
	PostalCode   string `json:"postal_code"   binding:"required"`
	Country      string `json:"country"       binding:"omitempty"`
}

type CreateShipmentRequest struct {
	OrderID            string       `json:"order_id"            binding:"required,uuid"`
	Carrier            string       `json:"carrier"             binding:"required,oneof=bluedart dtdc delhivery ekart self_ship"`
	Weight             float64      `json:"weight"              binding:"omitempty,min=0"`
	Notes              string       `json:"notes"               binding:"omitempty"`
	EstimatedDelivery  string       `json:"estimated_delivery"  binding:"omitempty"`
	DestinationAddress AddressInput `json:"destination_address" binding:"required"`
}

type UpdateShipmentRequest struct {
	TrackingNumber    string `json:"tracking_number"    binding:"omitempty"`
	TrackingURL       string `json:"tracking_url"       binding:"omitempty"`
	EstimatedDelivery string `json:"estimated_delivery" binding:"omitempty"`
	Notes             string `json:"notes"              binding:"omitempty"`
}

type UpdateStatusRequest struct {
	Status      string `json:"status"      binding:"required"`
	Location    string `json:"location"    binding:"omitempty"`
	Description string `json:"description" binding:"omitempty"`
}

type AddTrackingEventRequest struct {
	Status      string `json:"status"      binding:"required"`
	Location    string `json:"location"    binding:"omitempty"`
	Description string `json:"description" binding:"required"`
	EventTime   string `json:"event_time"  binding:"omitempty"`
}

type ShipmentResponse struct {
	ID                 uuid.UUID        `json:"id"`
	TenantID           uuid.UUID        `json:"tenant_id"`
	OrderID            uuid.UUID        `json:"order_id"`
	UserID             uuid.UUID        `json:"user_id"`
	Status             string           `json:"status"`
	Carrier            string           `json:"carrier"`
	TrackingNumber     string           `json:"tracking_number"`
	TrackingURL        string           `json:"tracking_url"`
	EstimatedDelivery  *time.Time       `json:"estimated_delivery"`
	ShippedAt          *time.Time       `json:"shipped_at"`
	DeliveredAt        *time.Time       `json:"delivered_at"`
	Weight             float64          `json:"weight"`
	Notes              string           `json:"notes"`
	DestinationAddress *ShipmentAddress `json:"destination_address"`
	TrackingEvents     []TrackingEvent  `json:"tracking_events"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}
