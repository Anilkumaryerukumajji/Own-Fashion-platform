package model

import "time"

type PageView struct {
	TenantID  string    `json:"tenant_id" ch:"tenant_id"`
	UserID    string    `json:"user_id" ch:"user_id"`
	Page      string    `json:"page" ch:"page"`
	UserAgent string    `json:"user_agent" ch:"user_agent"`
	IP        string    `json:"ip" ch:"ip"`
	CreatedAt time.Time `json:"created_at" ch:"created_at"`
}

type OrderEvent struct {
	TenantID    string    `json:"tenant_id" ch:"tenant_id"`
	OrderID     string    `json:"order_id" ch:"order_id"`
	UserID      string    `json:"user_id" ch:"user_id"`
	TotalAmount float64   `json:"total_amount" ch:"total_amount"`
	Status      string    `json:"status" ch:"status"`
	CreatedAt   time.Time `json:"created_at" ch:"created_at"`
}

type AnalyticsSummary struct {
	TotalPageViews  uint64  `json:"total_page_views"`
	TotalOrders     uint64  `json:"total_orders"`
	TotalRevenue    float64 `json:"total_revenue"`
	UniqueVisitors  uint64  `json:"unique_visitors"`
}
