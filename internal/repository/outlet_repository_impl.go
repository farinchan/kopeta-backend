package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type outletRepository struct {
	db *gorm.DB
}

// NewOutletRepository creates a new outlet repository
func NewOutletRepository(db *gorm.DB) OutletRepository {
	return &outletRepository{db: db}
}

// Create creates a new outlet
func (r *outletRepository) Create(ctx context.Context, outlet *entity.Outlet) error {
	return r.db.WithContext(ctx).Create(outlet).Error
}

// FindByID finds an outlet by ID with preloaded relations
func (r *outletRepository) FindByID(ctx context.Context, id uint) (*entity.Outlet, error) {
	var outlet entity.Outlet
	if err := r.db.WithContext(ctx).Preload("Business").First(&outlet, id).Error; err != nil {
		return nil, err
	}
	return &outlet, nil
}

// FindByBusinessID finds all outlets by business ID with pagination
func (r *outletRepository) FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Outlet, int64, error) {
	var outlets []entity.Outlet
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Outlet{}).Where("business_id = ?", businessID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Business").Offset(offset).Limit(limit).Find(&outlets).Error; err != nil {
		return nil, 0, err
	}

	return outlets, total, nil
}

// FindAll finds all outlets with pagination
func (r *outletRepository) FindAll(ctx context.Context, page, limit int) ([]entity.Outlet, int64, error) {
	var outlets []entity.Outlet
	var total int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).Model(&entity.Outlet{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).Preload("Business").Offset(offset).Limit(limit).Find(&outlets).Error; err != nil {
		return nil, 0, err
	}

	return outlets, total, nil
}

// Update updates an outlet
func (r *outletRepository) Update(ctx context.Context, outlet *entity.Outlet) error {
	return r.db.WithContext(ctx).Save(outlet).Error
}

// Delete deletes an outlet (soft delete)
func (r *outletRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Outlet{}, id).Error
}
