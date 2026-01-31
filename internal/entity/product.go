package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Product represents a product entity
type Product struct {
	ID          uint            `json:"id" gorm:"primaryKey"`
	BusinessID  uuid.UUID       `json:"business_id" gorm:"type:uuid;not null;index"`
	CategoryID  *uint           `json:"category_id" gorm:"index"`
	Image       string          `json:"image" gorm:"size:500"`
	Name        string          `json:"name" gorm:"size:255;not null"`
	Description string          `json:"description" gorm:"type:text"`
	Price       decimal.Decimal `json:"price" gorm:"type:decimal(15,2);default:0"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Business  Business         `json:"business,omitempty" gorm:"foreignKey:BusinessID"`
	Category  *ProductCategory `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	SaleItems []SaleItem       `json:"sale_items,omitempty" gorm:"foreignKey:ProductID"`
}

func (Product) TableName() string {
	return "products"
}
