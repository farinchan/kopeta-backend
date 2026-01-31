package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Outlet represents a store/outlet entity
type Outlet struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	BusinessID uuid.UUID      `json:"business_id" gorm:"type:uuid;not null;index"`
	Name       string         `json:"name" gorm:"size:255;not null"`
	Address    string         `json:"address" gorm:"type:text"`
	Phone      string         `json:"phone" gorm:"size:50"`
	Email      string         `json:"email" gorm:"size:255"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Business       Business        `json:"business,omitempty" gorm:"foreignKey:BusinessID"`
	OutletStaffs   []OutletStaff   `json:"outlet_staffs,omitempty" gorm:"foreignKey:OutletID"`
	PaymentMethods []PaymentMethod `json:"payment_methods,omitempty" gorm:"foreignKey:OutletID"`
	Tables         []Table         `json:"tables,omitempty" gorm:"foreignKey:OutletID"`
	Sales          []Sale          `json:"sales,omitempty" gorm:"foreignKey:OutletID"`
	Settings       []Setting       `json:"settings,omitempty" gorm:"foreignKey:OutletID"`
	Coupons        []Coupon        `json:"coupons,omitempty" gorm:"foreignKey:OutletID"`
	Printers       []Printer       `json:"printers,omitempty" gorm:"foreignKey:OutletID"`
}

func (Outlet) TableName() string {
	return "outlet"
}
