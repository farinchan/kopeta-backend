package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ProductCategory represents a product category
type ProductCategory struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	BusinessID  uuid.UUID      `json:"business_id" gorm:"type:uuid;not null;index"`
	Name        string         `json:"name" gorm:"size:255;not null"`
	Description string         `json:"description" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Business Business  `json:"business,omitempty" gorm:"foreignKey:BusinessID"`
	Products []Product `json:"products,omitempty" gorm:"foreignKey:CategoryID"`
}

func (ProductCategory) TableName() string {
	return "product_categories"
}
