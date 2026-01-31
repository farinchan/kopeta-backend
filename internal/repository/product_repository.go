package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
)

// ProductRepository defines the product repository interface
type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	FindByID(ctx context.Context, id uint) (*entity.Product, error)
	FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Product, int64, error)
	FindByCategoryID(ctx context.Context, categoryID uint, page, limit int) ([]entity.Product, int64, error)
	Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]entity.Product, int64, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id uint) error
}

// ProductCategoryRepository defines the product category repository interface
type ProductCategoryRepository interface {
	Create(ctx context.Context, category *entity.ProductCategory) error
	FindByID(ctx context.Context, id uint) (*entity.ProductCategory, error)
	FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.ProductCategory, int64, error)
	Update(ctx context.Context, category *entity.ProductCategory) error
	Delete(ctx context.Context, id uint) error
}
