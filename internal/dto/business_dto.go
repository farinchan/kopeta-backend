package dto

import (
	"time"

	"github.com/google/uuid"
)

// ===== Business DTOs =====

type CreateBusinessRequest struct {
	Domain string `json:"domain" binding:"required,min=3,max=100" example:"mystore"`
	Name   string `json:"name" binding:"required,min=2,max=255" example:"My Store"`
}

type UpdateBusinessRequest struct {
	Domain string `json:"domain" binding:"omitempty,min=3,max=100" example:"mystore"`
	Name   string `json:"name" binding:"omitempty,min=2,max=255" example:"My Store Updated"`
}

type BusinessResponse struct {
	ID        uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Domain    string    `json:"domain" example:"mystore"`
	Name      string    `json:"name" example:"My Store"`
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ===== Outlet DTOs =====

type CreateOutletRequest struct {
	BusinessID uuid.UUID `json:"business_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name       string    `json:"name" binding:"required,min=2,max=255" example:"Outlet Pusat"`
	Address    string    `json:"address" binding:"omitempty" example:"Jl. Sudirman No. 1"`
	Phone      string    `json:"phone" binding:"omitempty,max=50" example:"+6281234567890"`
	Email      string    `json:"email" binding:"omitempty,email" example:"outlet@example.com"`
}

type UpdateOutletRequest struct {
	Name    string `json:"name" binding:"omitempty,min=2,max=255" example:"Outlet Pusat Updated"`
	Address string `json:"address" binding:"omitempty" example:"Jl. Sudirman No. 2"`
	Phone   string `json:"phone" binding:"omitempty,max=50" example:"+6281234567891"`
	Email   string `json:"email" binding:"omitempty,email" example:"outlet.updated@example.com"`
}

type OutletResponse struct {
	ID         uint              `json:"id" example:"1"`
	BusinessID uuid.UUID         `json:"business_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name       string            `json:"name" example:"Outlet Pusat"`
	Address    string            `json:"address" example:"Jl. Sudirman No. 1"`
	Phone      string            `json:"phone" example:"+6281234567890"`
	Email      string            `json:"email" example:"outlet@example.com"`
	Business   *BusinessResponse `json:"business,omitempty"`
	CreatedAt  time.Time         `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt  time.Time         `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ===== Outlet Staff DTOs =====

type CreateOutletStaffRequest struct {
	OutletID uint   `json:"outlet_id" binding:"required" example:"1"`
	Username string `json:"username" binding:"required,min=3,max=100" example:"kasir01"`
	Password string `json:"password" binding:"required,min=6" example:"password123"`
	Name     string `json:"name" binding:"required,min=2,max=255" example:"John Doe"`
	Role     string `json:"role" binding:"required,oneof=admin kasir manager" example:"kasir"`
}

type UpdateOutletStaffRequest struct {
	Username string `json:"username" binding:"omitempty,min=3,max=100" example:"kasir01_updated"`
	Password string `json:"password" binding:"omitempty,min=6" example:"newpassword123"`
	Name     string `json:"name" binding:"omitempty,min=2,max=255" example:"John Doe Updated"`
	Role     string `json:"role" binding:"omitempty,oneof=admin kasir manager" example:"manager"`
}

type OutletStaffLoginRequest struct {
	OutletID uint   `json:"outlet_id" binding:"required" example:"1"`
	Username string `json:"username" binding:"required" example:"kasir01"`
	Password string `json:"password" binding:"required" example:"password123"`
}

type OutletStaffResponse struct {
	ID        uint            `json:"id" example:"1"`
	OutletID  uint            `json:"outlet_id" example:"1"`
	Username  string          `json:"username" example:"kasir01"`
	Name      string          `json:"name" example:"John Doe"`
	Role      string          `json:"role" example:"kasir"`
	Outlet    *OutletResponse `json:"outlet,omitempty"`
	CreatedAt time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type OutletStaffLoginResponse struct {
	Token string              `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	Staff OutletStaffResponse `json:"staff"`
}
