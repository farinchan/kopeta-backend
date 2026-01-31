package entity

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SaleStatus represents the status of a sale
type SaleStatus string

const (
	SaleStatusPaid   SaleStatus = "paid"
	SaleStatusUnpaid SaleStatus = "unpaid"
	SaleStatusVoid   SaleStatus = "void"
	SaleStatusHold   SaleStatus = "hold"
)

// Sale represents a sales transaction
type Sale struct {
	ID              uint            `json:"id" gorm:"primaryKey"`
	OutletID        uint            `json:"outlet_id" gorm:"not null;index"`
	OutletStaffID   uint            `json:"outlet_staff_id" gorm:"not null;index"`
	CustomerID      *uint           `json:"customer_id" gorm:"index"`
	PaymentMethodID *uint           `json:"payment_method_id" gorm:"index"`
	TableID         *uint           `json:"table_id" gorm:"index"`
	InvoiceNumber   string          `json:"invoice_number" gorm:"size:100;uniqueIndex"`
	Total           decimal.Decimal `json:"total" gorm:"type:decimal(15,2);default:0"`
	Discount        decimal.Decimal `json:"discount" gorm:"type:decimal(15,2);default:0"`
	Tax             decimal.Decimal `json:"tax" gorm:"type:decimal(15,2);default:0"`
	GrandTotal      decimal.Decimal `json:"grand_total" gorm:"type:decimal(15,2);default:0"`
	Status          SaleStatus      `json:"status" gorm:"size:50;default:'unpaid'"`
	SaleDate        time.Time       `json:"sale_date"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Outlet        Outlet         `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
	OutletStaff   OutletStaff    `json:"outlet_staff,omitempty" gorm:"foreignKey:OutletStaffID"`
	Customer      *Customer      `json:"customer,omitempty" gorm:"foreignKey:CustomerID"`
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty" gorm:"foreignKey:PaymentMethodID"`
	Table         *Table         `json:"table,omitempty" gorm:"foreignKey:TableID"`
	SaleItems     []SaleItem     `json:"sale_items,omitempty" gorm:"foreignKey:SaleID"`
	SaleCoupons   []SaleCoupon   `json:"sale_coupons,omitempty" gorm:"foreignKey:SaleID"`
}

func (Sale) TableName() string {
	return "sales"
}

// IsValidStatus checks if the sale status is valid
func (s SaleStatus) IsValid() bool {
	switch s {
	case SaleStatusPaid, SaleStatusUnpaid, SaleStatusVoid, SaleStatusHold:
		return true
	}
	return false
}
