package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ===== Product Category DTOs =====

type CreateProductCategoryRequest struct {
	BusinessID  uuid.UUID `json:"business_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string    `json:"name" binding:"required,min=2,max=255" example:"Makanan"`
	Description string    `json:"description" binding:"omitempty" example:"Kategori makanan"`
}

type UpdateProductCategoryRequest struct {
	Name        string `json:"name" binding:"omitempty,min=2,max=255" example:"Makanan Updated"`
	Description string `json:"description" binding:"omitempty" example:"Kategori makanan updated"`
}

type ProductCategoryResponse struct {
	ID          uint              `json:"id" example:"1"`
	BusinessID  uuid.UUID         `json:"business_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string            `json:"name" example:"Makanan"`
	Description string            `json:"description" example:"Kategori makanan"`
	Business    *BusinessResponse `json:"business,omitempty"`
	CreatedAt   time.Time         `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time         `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// ===== Product DTOs =====

type CreateProductRequest struct {
	BusinessID  uuid.UUID       `json:"business_id" binding:"required" example:"550e8400-e29b-41d4-a716-446655440000"`
	CategoryID  *uint           `json:"category_id" binding:"omitempty" example:"1"`
	Image       string          `json:"image" binding:"omitempty,max=500" example:"https://example.com/image.jpg"`
	Name        string          `json:"name" binding:"required,min=2,max=255" example:"Nasi Goreng"`
	Description string          `json:"description" binding:"omitempty" example:"Nasi goreng spesial"`
	Price       decimal.Decimal `json:"price" binding:"required" example:"25000"`
}

type UpdateProductRequest struct {
	CategoryID  *uint           `json:"category_id" binding:"omitempty" example:"1"`
	Image       string          `json:"image" binding:"omitempty,max=500" example:"https://example.com/image.jpg"`
	Name        string          `json:"name" binding:"omitempty,min=2,max=255" example:"Nasi Goreng Updated"`
	Description string          `json:"description" binding:"omitempty" example:"Nasi goreng spesial updated"`
	Price       decimal.Decimal `json:"price" binding:"omitempty" example:"30000"`
}

type ProductResponse struct {
	ID          uint                     `json:"id" example:"1"`
	BusinessID  uuid.UUID                `json:"business_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	CategoryID  *uint                    `json:"category_id" example:"1"`
	Image       string                   `json:"image" example:"https://example.com/image.jpg"`
	Name        string                   `json:"name" example:"Nasi Goreng"`
	Description string                   `json:"description" example:"Nasi goreng spesial"`
	Price       decimal.Decimal          `json:"price" example:"25000"`
	Category    *ProductCategoryResponse `json:"category,omitempty"`
	CreatedAt   time.Time                `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time                `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}
