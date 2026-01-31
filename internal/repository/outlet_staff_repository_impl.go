package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"gorm.io/gorm"
)

type outletStaffRepository struct {
	db *gorm.DB
}

// NewOutletStaffRepository creates a new outlet staff repository
func NewOutletStaffRepository(db *gorm.DB) OutletStaffRepository {
	return &outletStaffRepository{db: db}
}

// Create creates a new outlet staff
func (r *outletStaffRepository) Create(ctx context.Context, staff *entity.OutletStaff) error {
	return r.db.WithContext(ctx).Create(staff).Error
}

// FindByID finds an outlet staff by ID
func (r *outletStaffRepository) FindByID(ctx context.Context, id uint) (*entity.OutletStaff, error) {
	var staff entity.OutletStaff
	if err := r.db.WithContext(ctx).Preload("Outlet").Preload("Outlet.Business").First(&staff, id).Error; err != nil {
		return nil, err
	}
	return &staff, nil
}

// FindByUsername finds an outlet staff by username within an outlet
func (r *outletStaffRepository) FindByUsername(ctx context.Context, outletID uint, username string) (*entity.OutletStaff, error) {
	var staff entity.OutletStaff
	if err := r.db.WithContext(ctx).
		Preload("Outlet").
		Preload("Outlet.Business").
		Where("outlet_id = ? AND username = ?", outletID, username).
		First(&staff).Error; err != nil {
		return nil, err
	}
	return &staff, nil
}

// FindByOutletID finds all outlet staff by outlet ID with pagination
func (r *outletStaffRepository) FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.OutletStaff, int64, error) {
	var staffs []entity.OutletStaff
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.OutletStaff{}).Where("outlet_id = ?", outletID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Outlet").Offset(offset).Limit(limit).Find(&staffs).Error; err != nil {
		return nil, 0, err
	}

	return staffs, total, nil
}

// FindAll finds all outlet staff with pagination
func (r *outletStaffRepository) FindAll(ctx context.Context, page, limit int) ([]entity.OutletStaff, int64, error) {
	var staffs []entity.OutletStaff
	var total int64

	offset := (page - 1) * limit

	if err := r.db.WithContext(ctx).Model(&entity.OutletStaff{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).Preload("Outlet").Offset(offset).Limit(limit).Find(&staffs).Error; err != nil {
		return nil, 0, err
	}

	return staffs, total, nil
}

// Update updates an outlet staff
func (r *outletStaffRepository) Update(ctx context.Context, staff *entity.OutletStaff) error {
	return r.db.WithContext(ctx).Save(staff).Error
}

// Delete deletes an outlet staff (soft delete)
func (r *outletStaffRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.OutletStaff{}, id).Error
}
