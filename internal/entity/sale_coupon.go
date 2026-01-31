package entity

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SaleCoupon represents the relationship between a sale and applied coupon
type SaleCoupon struct {
	ID           uint            `json:"id" gorm:"primaryKey"`
	SaleID       uint            `json:"sale_id" gorm:"not null;index"`
	CouponID     uint            `json:"coupon_id" gorm:"not null;index"`
	AppliedValue decimal.Decimal `json:"applied_value" gorm:"type:decimal(15,2);default:0"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Sale   Sale   `json:"sale,omitempty" gorm:"foreignKey:SaleID"`
	Coupon Coupon `json:"coupon,omitempty" gorm:"foreignKey:CouponID"`
}

func (SaleCoupon) TableName() string {
	return "sales_coupons"
}
