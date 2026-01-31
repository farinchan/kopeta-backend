package entity

import (
	"time"

	"gorm.io/gorm"
)

// Printer represents a receipt printer configuration
type Printer struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	OutletID       uint           `json:"outlet_id" gorm:"not null;index"`
	Name           string         `json:"name" gorm:"size:255;not null"`
	ConnectionType string         `json:"connection_type" gorm:"size:50"`
	MACAddress     string         `json:"mac_address" gorm:"size:50"`
	IPAddress      string         `json:"ip_address" gorm:"size:50"`
	PaperWidth     int            `json:"paper_width" gorm:"default:58"`
	Default        bool           `json:"default" gorm:"default:false"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Outlet Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
}

func (Printer) TableName() string {
	return "printers"
}
