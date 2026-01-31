package entity

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SaleItem represents an item in a sale transaction
type SaleItem struct {
	ID        uint            `json:"id" gorm:"primaryKey"`
	SaleID    uint            `json:"sale_id" gorm:"not null;index"`
	ProductID uint            `json:"product_id" gorm:"not null;index"`
	Quantity  int             `json:"quantity" gorm:"not null;default:1"`
	Price     decimal.Decimal `json:"price" gorm:"type:decimal(15,2);default:0"`
	Discount  decimal.Decimal `json:"discount" gorm:"type:decimal(15,2);default:0"`
	Total     decimal.Decimal `json:"total" gorm:"type:decimal(15,2);default:0"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Sale    Sale    `json:"sale,omitempty" gorm:"foreignKey:SaleID"`
	Product Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

func (SaleItem) TableName() string {
	return "sale_items"
}

// CalculateTotal calculates the total for this sale item
func (si *SaleItem) CalculateTotal() {
	price := si.Price.Mul(decimal.NewFromInt(int64(si.Quantity)))
	si.Total = price.Sub(si.Discount)
}
