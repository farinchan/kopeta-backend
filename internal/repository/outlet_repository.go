package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
)

// OutletRepository defines the outlet repository interface
type OutletRepository interface {
	Create(ctx context.Context, outlet *entity.Outlet) error
	FindByID(ctx context.Context, id uint) (*entity.Outlet, error)
	FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Outlet, int64, error)
	FindAll(ctx context.Context, page, limit int) ([]entity.Outlet, int64, error)
	Update(ctx context.Context, outlet *entity.Outlet) error
	Delete(ctx context.Context, id uint) error
}
