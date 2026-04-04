package model

import (
	"time"
	"github.com/google/uuid"
)

type Store struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID  uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null"`
	Name      string     `json:"name" gorm:"not null"`
	Address   string     `json:"address"`
	City      string     `json:"city"`
	State     string     `json:"state"`
	PinCode   string     `json:"pin_code"`
	Phone     string     `json:"phone"`
	Email     string     `json:"email"`
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	IsActive  bool       `json:"is_active" gorm:"default:true"`
	Hours     string     `json:"hours"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
}

func (Store) TableName() string { return "shared.stores" }
