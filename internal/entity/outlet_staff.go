package entity

import (
	"time"

	"gorm.io/gorm"
)

// OutletStaffRole represents the role of outlet staff
type OutletStaffRole string

const (
	OutletStaffRoleAdmin   OutletStaffRole = "admin"
	OutletStaffRoleKasir   OutletStaffRole = "kasir"
	OutletStaffRoleManager OutletStaffRole = "manager"
)

// OutletStaff represents staff members of an outlet
type OutletStaff struct {
	ID        uint            `json:"id" gorm:"primaryKey"`
	OutletID  uint            `json:"outlet_id" gorm:"not null;index"`
	Username  string          `json:"username" gorm:"size:100;not null;uniqueIndex:idx_outlet_username"`
	Password  string          `json:"-" gorm:"size:255;not null"`
	Name      string          `json:"name" gorm:"size:255;not null"`
	Role      OutletStaffRole `json:"role" gorm:"size:50;default:'kasir'"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt  `json:"-" gorm:"index"`

	// Relations
	Outlet Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
	Sales  []Sale `json:"sales,omitempty" gorm:"foreignKey:OutletStaffID"`
}

func (OutletStaff) TableName() string {
	return "outlet_staff"
}

// IsValidRole checks if the role is valid
func (r OutletStaffRole) IsValid() bool {
	switch r {
	case OutletStaffRoleAdmin, OutletStaffRoleKasir, OutletStaffRoleManager:
		return true
	}
	return false
}
