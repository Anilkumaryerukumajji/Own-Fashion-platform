package model

import (
	"time"

	"github.com/google/uuid"
)

// ── DB Models ─────────────────────────────────────────────────────────────────

type User struct {
	ID          uuid.UUID  `json:"id"            db:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"     db:"tenant_id"`
	AuthID      uuid.UUID  `json:"auth_id"       db:"auth_id"`
	FirstName   string     `json:"first_name"    db:"first_name"`
	LastName    string     `json:"last_name"     db:"last_name"`
	Phone       *string    `json:"phone"         db:"phone"`
	DateOfBirth *time.Time `json:"date_of_birth" db:"date_of_birth"`
	Gender      *string    `json:"gender"        db:"gender"`
	AvatarURL   *string    `json:"avatar_url"    db:"avatar_url"`
	Preferences []byte     `json:"preferences"   db:"preferences"`
	CreatedAt   time.Time  `json:"created_at"    db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"    db:"updated_at"`
	DeletedAt   *time.Time `json:"-"             db:"deleted_at"`
}

type Address struct {
	ID        uuid.UUID `json:"id"         db:"id"`
	UserID    uuid.UUID `json:"user_id"    db:"user_id"`
	TenantID  uuid.UUID `json:"tenant_id"  db:"tenant_id"`
	Label     string    `json:"label"      db:"label"`
	Line1     string    `json:"line1"      db:"line1"`
	Line2     *string   `json:"line2"      db:"line2"`
	City      string    `json:"city"       db:"city"`
	State     string    `json:"state"      db:"state"`
	Pincode   string    `json:"pincode"    db:"pincode"`
	Country   string    `json:"country"    db:"country"`
	IsDefault bool      `json:"is_default" db:"is_default"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ── Requests ──────────────────────────────────────────────────────────────────

type CreateProfileRequest struct {
	FirstName   string  `json:"first_name" binding:"required,min=1,max=80"`
	LastName    string  `json:"last_name"  binding:"required,min=1,max=80"`
	Phone       *string `json:"phone"      binding:"omitempty,min=7,max=20"`
	Gender      *string `json:"gender"     binding:"omitempty,oneof=male female other prefer_not_to_say"`
	AvatarURL   *string `json:"avatar_url" binding:"omitempty,url"`
}

type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name" binding:"omitempty,min=1,max=80"`
	LastName    *string `json:"last_name"  binding:"omitempty,min=1,max=80"`
	Phone       *string `json:"phone"      binding:"omitempty,min=7,max=20"`
	Gender      *string `json:"gender"     binding:"omitempty,oneof=male female other prefer_not_to_say"`
	AvatarURL   *string `json:"avatar_url" binding:"omitempty"`
}

type CreateAddressRequest struct {
	Label   string  `json:"label"   binding:"omitempty,max=40"`
	Line1   string  `json:"line1"   binding:"required,min=5,max=255"`
	Line2   *string `json:"line2"   binding:"omitempty,max=255"`
	City    string  `json:"city"    binding:"required,min=2,max=100"`
	State   string  `json:"state"   binding:"required,min=2,max=100"`
	Pincode string  `json:"pincode" binding:"required,min=4,max=12"`
	Country string  `json:"country" binding:"omitempty,max=60"`
}

type UpdateAddressRequest struct {
	Label   *string `json:"label"   binding:"omitempty,max=40"`
	Line1   *string `json:"line1"   binding:"omitempty,min=5,max=255"`
	Line2   *string `json:"line2"   binding:"omitempty,max=255"`
	City    *string `json:"city"    binding:"omitempty,min=2,max=100"`
	State   *string `json:"state"   binding:"omitempty,min=2,max=100"`
	Pincode *string `json:"pincode" binding:"omitempty,min=4,max=12"`
	Country *string `json:"country" binding:"omitempty,max=60"`
}