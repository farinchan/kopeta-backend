package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BusinessUser represents the relationship between business and user
type BusinessUser struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	BusinessID uuid.UUID      `json:"business_id" gorm:"type:uuid;not null;index"`
	UserID     uint           `json:"user_id" gorm:"not null;index"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Business Business `json:"business,omitempty" gorm:"foreignKey:BusinessID"`
	User     User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (BusinessUser) TableName() string {
	return "business_user"
}
