package entity

import (
	"time"

	"gorm.io/gorm"
)

// Setting represents outlet settings as key-value pairs
type Setting struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	OutletID  uint           `json:"outlet_id" gorm:"not null;index"`
	Key       string         `json:"key" gorm:"size:255;not null;uniqueIndex:idx_outlet_key"`
	Value     string         `json:"value" gorm:"type:text"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Outlet Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
}

func (Setting) TableName() string {
	return "settings"
}
