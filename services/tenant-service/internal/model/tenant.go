package model

import (
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID         uuid.UUID  `json:"id"          db:"id"`
	BrandName  string     `json:"brand_name"  db:"brand_name"`
	Domain     string     `json:"domain"      db:"domain"`
	SchemaName string     `json:"schema_name" db:"schema_name"`
	PlanType   string     `json:"plan_type"   db:"plan_type"`
	Status     string     `json:"status"      db:"status"`
	Config     []byte     `json:"config"      db:"config"`
	CreatedAt  time.Time  `json:"created_at"  db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"  db:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"  db:"deleted_at"`
}

type CreateTenantRequest struct {
	BrandName  string `json:"brand_name"  binding:"required,min=2,max=120"`
	Domain     string `json:"domain"      binding:"required,min=3,max=255"`
	SchemaName string `json:"schema_name" binding:"required,min=2,max=63"`
	PlanType   string `json:"plan_type"   binding:"omitempty,oneof=starter growth enterprise"`
}

type UpdateTenantRequest struct {
	BrandName string `json:"brand_name" binding:"omitempty,min=2,max=120"`
	PlanType  string `json:"plan_type"  binding:"omitempty,oneof=starter growth enterprise"`
	Status    string `json:"status"     binding:"omitempty,oneof=active inactive suspended"`
}

type TenantResponse struct {
	ID         uuid.UUID `json:"id"`
	BrandName  string    `json:"brand_name"`
	Domain     string    `json:"domain"`
	SchemaName string    `json:"schema_name"`
	PlanType   string    `json:"plan_type"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func ToResponse(t *Tenant) *TenantResponse {
	return &TenantResponse{
		ID:         t.ID,
		BrandName:  t.BrandName,
		Domain:     t.Domain,
		SchemaName: t.SchemaName,
		PlanType:   t.PlanType,
		Status:     t.Status,
		CreatedAt:  t.CreatedAt,
	}
}