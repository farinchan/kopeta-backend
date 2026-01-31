package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// ===== Coupon DTOs =====

type CreateCouponRequest struct {
	OutletID      uint            `json:"outlet_id" binding:"required" example:"1"`
	Code          string          `json:"code" binding:"required,min=3,max=100" example:"DISCOUNT10"`
	Description   string          `json:"description" binding:"omitempty" example:"Diskon 10%"`
	DiscountType  string          `json:"discount_type" binding:"required,oneof=percentage nominal" example:"percentage"`
	DiscountValue decimal.Decimal `json:"discount_value" binding:"required" example:"10"`
	MaxUsage      int             `json:"max_usage" binding:"omitempty,min=0" example:"100"`
	ValidFrom     time.Time       `json:"valid_from" binding:"required" example:"2024-01-01T00:00:00Z"`
	ValidUntil    time.Time       `json:"valid_until" binding:"required" example:"2024-12-31T23:59:59Z"`
	IsActive      bool            `json:"is_active" example:"true"`
}

type UpdateCouponRequest struct {
	Code          string          `json:"code" binding:"omitempty,min=3,max=100" example:"DISCOUNT10_UPDATED"`
	Description   string          `json:"description" binding:"omitempty" example:"Diskon 10% Updated"`
	DiscountType  string          `json:"discount_type" binding:"omitempty,oneof=percentage nominal" example:"percentage"`
	DiscountValue decimal.Decimal `json:"discount_value" binding:"omitempty" example:"15"`
	MaxUsage      int             `json:"max_usage" binding:"omitempty,min=0" example:"200"`
	ValidFrom     *time.Time      `json:"valid_from" binding:"omitempty" example:"2024-01-01T00:00:00Z"`
	ValidUntil    *time.Time      `json:"valid_until" binding:"omitempty" example:"2024-12-31T23:59:59Z"`
	IsActive      *bool           `json:"is_active" example:"true"`
}

type CouponResponse struct {
	ID            uint            `json:"id" example:"1"`
	OutletID      uint            `json:"outlet_id" example:"1"`
	Code          string          `json:"code" example:"DISCOUNT10"`
	Description   string          `json:"description" example:"Diskon 10%"`
	DiscountType  string          `json:"discount_type" example:"percentage"`
	DiscountValue decimal.Decimal `json:"discount_value" example:"10"`
	MaxUsage      int             `json:"max_usage" example:"100"`
	UsageCount    int             `json:"usage_count" example:"25"`
	ValidFrom     time.Time       `json:"valid_from" example:"2024-01-01T00:00:00Z"`
	ValidUntil    time.Time       `json:"valid_until" example:"2024-12-31T23:59:59Z"`
	IsActive      bool            `json:"is_active" example:"true"`
	IsValid       bool            `json:"is_valid" example:"true"`
	Outlet        *OutletResponse `json:"outlet,omitempty"`
	CreatedAt     time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt     time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type ValidateCouponRequest struct {
	OutletID   uint            `json:"outlet_id" binding:"required" example:"1"`
	CouponCode string          `json:"coupon_code" binding:"required" example:"DISCOUNT10"`
	Total      decimal.Decimal `json:"total" binding:"required" example:"100000"`
}

type ValidateCouponResponse struct {
	Valid          bool            `json:"valid" example:"true"`
	Message        string          `json:"message" example:"Coupon is valid"`
	DiscountType   string          `json:"discount_type" example:"percentage"`
	DiscountValue  decimal.Decimal `json:"discount_value" example:"10"`
	DiscountAmount decimal.Decimal `json:"discount_amount" example:"10000"`
}
