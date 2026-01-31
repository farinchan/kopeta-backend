package dto

import (
	"time"

	"github.com/google/uuid"
)

// ===== Customer DTOs =====

type CreateCustomerRequest struct {
	BusinessID uuid.UUID `json:"business_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name       string    `json:"name" binding:"required,min=2,max=255" example:"Budi Santoso"`
	Phone      string    `json:"phone" binding:"omitempty,max=50" example:"+6281234567890"`
	Email      string    `json:"email" binding:"omitempty,email" example:"budi@example.com"`
	Address    string    `json:"address" binding:"omitempty" example:"Jl. Sudirman No. 1"`
}

type UpdateCustomerRequest struct {
	Name    string `json:"name" binding:"omitempty,min=2,max=255" example:"Budi Santoso Updated"`
	Phone   string `json:"phone" binding:"omitempty,max=50" example:"+6281234567891"`
	Email   string `json:"email" binding:"omitempty,email" example:"budi.updated@example.com"`
	Address string `json:"address" binding:"omitempty" example:"Jl. Sudirman No. 2"`
}

type CustomerResponse struct {
	ID         uint              `json:"id" example:"1"`
	BusinessID uuid.UUID         `json:"business_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name       string            `json:"name" example:"Budi Santoso"`
	Phone      string            `json:"phone" example:"+6281234567890"`
	Email      string            `json:"email" example:"budi@example.com"`
	Address    string            `json:"address" example:"Jl. Sudirman No. 1"`
	Business   *BusinessResponse `json:"business,omitempty"`
	CreatedAt  time.Time         `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt  time.Time         `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ===== Payment Method DTOs =====

type CreatePaymentMethodRequest struct {
	OutletID uint   `json:"outlet_id" binding:"required" example:"1"`
	Name     string `json:"name" binding:"required,min=2,max=255" example:"Cash"`
	Type     string `json:"type" binding:"required,oneof=cash card transfer e-wallet" example:"cash"`
}

type UpdatePaymentMethodRequest struct {
	Name string `json:"name" binding:"omitempty,min=2,max=255" example:"Cash Updated"`
	Type string `json:"type" binding:"omitempty,oneof=cash card transfer e-wallet" example:"cash"`
}

type PaymentMethodResponse struct {
	ID        uint            `json:"id" example:"1"`
	OutletID  uint            `json:"outlet_id" example:"1"`
	Name      string          `json:"name" example:"Cash"`
	Type      string          `json:"type" example:"cash"`
	Outlet    *OutletResponse `json:"outlet,omitempty"`
	CreatedAt time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ===== Table DTOs =====

type CreateTableRequest struct {
	OutletID uint   `json:"outlet_id" binding:"required" example:"1"`
	Name     string `json:"name" binding:"required,min=1,max=100" example:"A1"`
	Location string `json:"location" binding:"omitempty,max=255" example:"Lantai 1"`
	Status   string `json:"status" binding:"omitempty,oneof=available occupied reserved" example:"available"`
	Capacity int    `json:"capacity" binding:"omitempty,min=1" example:"4"`
}

type UpdateTableRequest struct {
	Name     string `json:"name" binding:"omitempty,min=1,max=100" example:"A1 Updated"`
	Location string `json:"location" binding:"omitempty,max=255" example:"Lantai 2"`
	Status   string `json:"status" binding:"omitempty,oneof=available occupied reserved" example:"occupied"`
	Capacity int    `json:"capacity" binding:"omitempty,min=1" example:"6"`
}

type TableResponse struct {
	ID        uint            `json:"id" example:"1"`
	OutletID  uint            `json:"outlet_id" example:"1"`
	Name      string          `json:"name" example:"A1"`
	Location  string          `json:"location" example:"Lantai 1"`
	Status    string          `json:"status" example:"available"`
	Capacity  int             `json:"capacity" example:"4"`
	Outlet    *OutletResponse `json:"outlet,omitempty"`
	CreatedAt time.Time       `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time       `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
