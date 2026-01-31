package repository

import (
	"context"
	"time"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"gorm.io/gorm"
)

type couponRepository struct {
	db *gorm.DB
}

func NewCouponRepository(db *gorm.DB) CouponRepository {
	return &couponRepository{db: db}
}

func (r *couponRepository) Create(ctx context.Context, coupon *entity.Coupon) error {
	return r.db.WithContext(ctx).Create(coupon).Error
}

func (r *couponRepository) FindByID(ctx context.Context, id uint) (*entity.Coupon, error) {
	var coupon entity.Coupon
	if err := r.db.WithContext(ctx).Preload("Outlet").First(&coupon, id).Error; err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *couponRepository) FindByCode(ctx context.Context, outletID uint, code string) (*entity.Coupon, error) {
	var coupon entity.Coupon
	if err := r.db.WithContext(ctx).Where("outlet_id = ? AND code = ?", outletID, code).First(&coupon).Error; err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *couponRepository) FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.Coupon, int64, error) {
	var coupons []entity.Coupon
	var total int64
	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Coupon{}).Where("outlet_id = ?", outletID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Offset(offset).Limit(limit).Find(&coupons).Error; err != nil {
		return nil, 0, err
	}
	return coupons, total, nil
}

func (r *couponRepository) FindActive(ctx context.Context, outletID uint) ([]entity.Coupon, error) {
	var coupons []entity.Coupon
	now := time.Now()
	if err := r.db.WithContext(ctx).
		Where("outlet_id = ? AND is_active = ? AND valid_from <= ? AND valid_until >= ?", outletID, true, now, now).
		Find(&coupons).Error; err != nil {
		return nil, err
	}
	return coupons, nil
}

func (r *couponRepository) IncrementUsage(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&entity.Coupon{}).Where("id = ?", id).Update("usage_count", gorm.Expr("usage_count + 1")).Error
}

func (r *couponRepository) Update(ctx context.Context, coupon *entity.Coupon) error {
	return r.db.WithContext(ctx).Save(coupon).Error
}

func (r *couponRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Coupon{}, id).Error
}
