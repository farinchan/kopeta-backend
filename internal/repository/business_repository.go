package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
)

// BusinessRepository defines the business repository interface
type BusinessRepository interface {
	Create(ctx context.Context, business *entity.Business) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Business, error)
	FindByDomain(ctx context.Context, domain string) (*entity.Business, error)
	FindAll(ctx context.Context, page, limit int) ([]entity.Business, int64, error)
	Update(ctx context.Context, business *entity.Business) error
	Delete(ctx context.Context, id uuid.UUID) error
}
