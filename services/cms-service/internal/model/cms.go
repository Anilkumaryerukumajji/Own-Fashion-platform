package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	ContentTypePage    = "page"
	ContentTypeBanner  = "banner"
	ContentTypeBlog    = "blog"
	ContentTypePopup   = "popup"
	ContentTypeEmail   = "email_template"

	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"

	PlacementHome     = "home"
	PlacementCategory = "category"
	PlacementProduct  = "product"
	PlacementCheckout = "checkout"
)

type Content struct {
	ID          bson.ObjectID          `bson:"_id,omitempty"  json:"id"`
	TenantID    string                 `bson:"tenant_id"      json:"tenant_id"`
	Type        string                 `bson:"type"           json:"type"`
	Slug        string                 `bson:"slug"           json:"slug"`
	Title       string                 `bson:"title"          json:"title"`
	Body        string                 `bson:"body"           json:"body"`
	Excerpt     string                 `bson:"excerpt"        json:"excerpt"`
	Status      string                 `bson:"status"         json:"status"`
	Tags        []string               `bson:"tags"           json:"tags"`
	Metadata    map[string]interface{} `bson:"metadata"       json:"metadata"`
	AuthorID    string                 `bson:"author_id"      json:"author_id"`
	PublishedAt *time.Time             `bson:"published_at"   json:"published_at,omitempty"`
	CreatedAt   time.Time              `bson:"created_at"     json:"created_at"`
	UpdatedAt   time.Time              `bson:"updated_at"     json:"updated_at"`
}

type Banner struct {
	ID          bson.ObjectID `bson:"_id,omitempty"  json:"id"`
	TenantID    string        `bson:"tenant_id"      json:"tenant_id"`
	Title       string        `bson:"title"          json:"title"`
	ImageURL    string        `bson:"image_url"      json:"image_url"`
	MobileURL   string        `bson:"mobile_url"     json:"mobile_url"`
	LinkURL     string        `bson:"link_url"       json:"link_url"`
	Placement   string        `bson:"placement"      json:"placement"`
	SortOrder   int           `bson:"sort_order"     json:"sort_order"`
	IsActive    bool          `bson:"is_active"      json:"is_active"`
	StartsAt    *time.Time    `bson:"starts_at"      json:"starts_at,omitempty"`
	EndsAt      *time.Time    `bson:"ends_at"        json:"ends_at,omitempty"`
	CreatedAt   time.Time     `bson:"created_at"     json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at"     json:"updated_at"`
}

type Menu struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	TenantID  string        `bson:"tenant_id"     json:"tenant_id"`
	Name      string        `bson:"name"          json:"name"`
	Slug      string        `bson:"slug"          json:"slug"`
	Items     []MenuItem    `bson:"items"         json:"items"`
	IsActive  bool          `bson:"is_active"     json:"is_active"`
	CreatedAt time.Time     `bson:"created_at"    json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"    json:"updated_at"`
}

type MenuItem struct {
	Label    string     `bson:"label"     json:"label"`
	URL      string     `bson:"url"       json:"url"`
	Icon     string     `bson:"icon"      json:"icon"`
	Children []MenuItem `bson:"children"  json:"children"`
}

// Requests
type CreateContentRequest struct {
	Type     string                 `json:"type"     binding:"required"`
	Slug     string                 `json:"slug"     binding:"required"`
	Title    string                 `json:"title"    binding:"required"`
	Body     string                 `json:"body"     binding:"omitempty"`
	Excerpt  string                 `json:"excerpt"  binding:"omitempty"`
	Tags     []string               `json:"tags"     binding:"omitempty"`
	Metadata map[string]interface{} `json:"metadata" binding:"omitempty"`
}

type UpdateContentRequest struct {
	Title    string                 `json:"title"    binding:"omitempty"`
	Body     string                 `json:"body"     binding:"omitempty"`
	Excerpt  string                 `json:"excerpt"  binding:"omitempty"`
	Tags     []string               `json:"tags"     binding:"omitempty"`
	Metadata map[string]interface{} `json:"metadata" binding:"omitempty"`
	Status   string                 `json:"status"   binding:"omitempty"`
}

type CreateBannerRequest struct {
	Title     string     `json:"title"      binding:"required"`
	ImageURL  string     `json:"image_url"  binding:"required"`
	MobileURL string     `json:"mobile_url" binding:"omitempty"`
	LinkURL   string     `json:"link_url"   binding:"omitempty"`
	Placement string     `json:"placement"  binding:"required"`
	SortOrder int        `json:"sort_order" binding:"omitempty"`
	StartsAt  *time.Time `json:"starts_at"  binding:"omitempty"`
	EndsAt    *time.Time `json:"ends_at"    binding:"omitempty"`
}

type CreateMenuRequest struct {
	Name  string     `json:"name"  binding:"required"`
	Slug  string     `json:"slug"  binding:"required"`
	Items []MenuItem `json:"items" binding:"omitempty"`
}
