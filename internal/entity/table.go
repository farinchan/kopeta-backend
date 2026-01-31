package entity

import (
	"time"

	"gorm.io/gorm"
)

// TableStatus represents the status of a table
type TableStatus string

const (
	TableStatusAvailable TableStatus = "available"
	TableStatusOccupied  TableStatus = "occupied"
	TableStatusReserved  TableStatus = "reserved"
)

// Table represents a dining table entity
type Table struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	OutletID  uint           `json:"outlet_id" gorm:"not null;index"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	Location  string         `json:"location" gorm:"size:255"`
	Status    TableStatus    `json:"status" gorm:"size:50;default:'available'"`
	Capacity  int            `json:"capacity" gorm:"default:4"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Outlet Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
	Sales  []Sale `json:"sales,omitempty" gorm:"foreignKey:TableID"`
}

func (Table) TableName() string {
	return "tables"
}

// IsValidStatus checks if the table status is valid
func (s TableStatus) IsValid() bool {
	switch s {
	case TableStatusAvailable, TableStatusOccupied, TableStatusReserved:
		return true
	}
	return false
}
