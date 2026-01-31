package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type businessRepository struct {
	db *gorm.DB
}

// NewBusinessRepository creates a new business repository
func NewBusinessRepository(db *gorm.DB) BusinessRepository {
	return &businessRepository{db: db}
}

// Create creates a new business
func (r *businessRepository) Create(ctx context.Context, business *entity.Business) error {
	return r.db.WithContext(ctx).Create(business).Error
}

// FindByID finds a business by ID
func (r *businessRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Business, error) {
	var business entity.Business
	if err := r.db.WithContext(ctx).First(&business, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &business, nil
}

// FindByDomain finds a business by domain
func (r *businessRepository) FindByDomain(ctx context.Context, domain string) (*entity.Business, error) {
	var business entity.Business
	if err := r.db.WithContext(ctx).Where("domain = ?", domain).First(&business).Error; err != nil {
		return nil, err
	}
	return &business, nil
}

// FindAll finds all businesses with pagination
func (r *businessRepository) FindAll(ctx context.Context, page, limit int) ([]entity.Business, int64, error) {
	var businesses []entity.Business
	var total int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).Model(&entity.Business{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&businesses).Error; err != nil {
		return nil, 0, err
	}

	return businesses, total, nil
}

// Update updates a business
func (r *businessRepository) Update(ctx context.Context, business *entity.Business) error {
	return r.db.WithContext(ctx).Save(business).Error
}

// Delete deletes a business (soft delete)
func (r *businessRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.Business{}, "id = ?", id).Error
}
