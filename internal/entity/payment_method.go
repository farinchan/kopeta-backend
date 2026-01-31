package entity

import (
	"time"

	"gorm.io/gorm"
)

// PaymentMethodType represents the type of payment method
type PaymentMethodType string

const (
	PaymentMethodTypeCash     PaymentMethodType = "cash"
	PaymentMethodTypeCard     PaymentMethodType = "card"
	PaymentMethodTypeTransfer PaymentMethodType = "transfer"
	PaymentMethodTypeEWallet  PaymentMethodType = "e-wallet"
)

// PaymentMethod represents a payment method entity
type PaymentMethod struct {
	ID        uint              `json:"id" gorm:"primaryKey"`
	OutletID  uint              `json:"outlet_id" gorm:"not null;index"`
	Name      string            `json:"name" gorm:"size:255;not null"`
	Type      PaymentMethodType `json:"type" gorm:"size:50;default:'cash'"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	DeletedAt gorm.DeletedAt    `json:"-" gorm:"index"`

	// Relations
	Outlet Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
	Sales  []Sale `json:"sales,omitempty" gorm:"foreignKey:PaymentMethodID"`
}

func (PaymentMethod) TableName() string {
	return "payment_methods"
}

// IsValidType checks if the payment method type is valid
func (t PaymentMethodType) IsValid() bool {
	switch t {
	case PaymentMethodTypeCash, PaymentMethodTypeCard, PaymentMethodTypeTransfer, PaymentMethodTypeEWallet:
		return true
	}
	return false
}
