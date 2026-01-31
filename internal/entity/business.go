package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Business represents a business/company entity
type Business struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Domain    string         `json:"domain" gorm:"size:255;uniqueIndex"`
	Name      string         `json:"name" gorm:"size:255;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Outlets           []Outlet          `json:"outlets,omitempty" gorm:"foreignKey:BusinessID"`
	BusinessUsers     []BusinessUser    `json:"business_users,omitempty" gorm:"foreignKey:BusinessID"`
	Products          []Product         `json:"products,omitempty" gorm:"foreignKey:BusinessID"`
	ProductCategories []ProductCategory `json:"product_categories,omitempty" gorm:"foreignKey:BusinessID"`
}

func (Business) TableName() string {
	return "business"
}

// BeforeCreate hook to generate UUID
func (b *Business) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}
