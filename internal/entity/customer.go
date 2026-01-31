package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Customer represents a customer entity
type Customer struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	BusinessID uuid.UUID      `json:"business_id" gorm:"type:uuid;not null;index"`
	Name       string         `json:"name" gorm:"size:255;not null"`
	Phone      string         `json:"phone" gorm:"size:50"`
	Email      string         `json:"email" gorm:"size:255"`
	Address    string         `json:"address" gorm:"type:text"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Business Business `json:"business,omitempty" gorm:"foreignKey:BusinessID"`
	Sales    []Sale   `json:"sales,omitempty" gorm:"foreignKey:CustomerID"`
}

func (Customer) TableName() string {
	return "customers"
}
