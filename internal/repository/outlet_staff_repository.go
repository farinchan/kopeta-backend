package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
)

// OutletStaffRepository defines the outlet staff repository interface
type OutletStaffRepository interface {
	Create(ctx context.Context, staff *entity.OutletStaff) error
	FindByID(ctx context.Context, id uint) (*entity.OutletStaff, error)
	FindByUsername(ctx context.Context, outletID uint, username string) (*entity.OutletStaff, error)
	FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.OutletStaff, int64, error)
	FindAll(ctx context.Context, page, limit int) ([]entity.OutletStaff, int64, error)
	Update(ctx context.Context, staff *entity.OutletStaff) error
	Delete(ctx context.Context, id uint) error
}
