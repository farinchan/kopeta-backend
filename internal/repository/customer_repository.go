package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
)

// CustomerRepository defines the customer repository interface
type CustomerRepository interface {
	Create(ctx context.Context, customer *entity.Customer) error
	FindByID(ctx context.Context, id uint) (*entity.Customer, error)
	FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Customer, int64, error)
	FindByPhone(ctx context.Context, businessID uuid.UUID, phone string) (*entity.Customer, error)
	Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]entity.Customer, int64, error)
	Update(ctx context.Context, customer *entity.Customer) error
	Delete(ctx context.Context, id uint) error
}
