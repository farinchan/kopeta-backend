package entity

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// DiscountType represents the type of discount
type DiscountType string

const (
	DiscountTypePercentage DiscountType = "percentage"
	DiscountTypeNominal    DiscountType = "nominal"
)

// Coupon represents a discount coupon
type Coupon struct {
	ID            uint            `json:"id" gorm:"primaryKey"`
	OutletID      uint            `json:"outlet_id" gorm:"not null;index"`
	Code          string          `json:"code" gorm:"size:100;uniqueIndex;not null"`
	Description   string          `json:"description" gorm:"type:text"`
	DiscountType  DiscountType    `json:"discount_type" gorm:"size:50;default:'percentage'"`
	DiscountValue decimal.Decimal `json:"discount_value" gorm:"type:decimal(15,2);default:0"`
	MaxUsage      int             `json:"max_usage" gorm:"default:0"`
	UsageCount    int             `json:"usage_count" gorm:"default:0"`
	ValidFrom     time.Time       `json:"valid_from"`
	ValidUntil    time.Time       `json:"valid_until"`
	IsActive      bool            `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	DeletedAt     gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Outlet      Outlet       `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
	SaleCoupons []SaleCoupon `json:"sale_coupons,omitempty" gorm:"foreignKey:CouponID"`
}

func (Coupon) TableName() string {
	return "coupons"
}

// IsValid checks if the coupon is valid for use
func (c *Coupon) IsValid() bool {
	now := time.Now()
	return c.IsActive &&
		now.After(c.ValidFrom) &&
		now.Before(c.ValidUntil) &&
		(c.MaxUsage == 0 || c.UsageCount < c.MaxUsage)
}

// IsValidDiscountType checks if the discount type is valid
func (d DiscountType) IsValid() bool {
	switch d {
	case DiscountTypePercentage, DiscountTypeNominal:
		return true
	}
	return false
}
