package model

import (
	"time"
	"github.com/google/uuid"
)

type DashboardStats struct {
	TotalTenants  int64   `json:"total_tenants"`
	TotalUsers    int64   `json:"total_users"`
	TotalProducts int64   `json:"total_products"`
	TotalOrders   int64   `json:"total_orders"`
	TotalRevenue  float64 `json:"total_revenue"`
	ActiveTenants int64   `json:"active_tenants"`
}

type Tenant struct {
	ID         uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BrandName  string     `json:"brand_name" gorm:"column:brand_name"`
	Domain     string     `json:"domain"`
	SchemaName string     `json:"schema_name" gorm:"column:schema_name"`
	PlanType   string     `json:"plan_type" gorm:"column:plan_type;default:starter"`
	Status     string     `json:"status" gorm:"default:active"`
	Config     []byte     `json:"config" gorm:"type:jsonb;default:'{}'"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty" gorm:"index"`
}

func (Tenant) TableName() string { return "shared.tenants" }
