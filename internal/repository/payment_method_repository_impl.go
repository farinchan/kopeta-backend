package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"gorm.io/gorm"
)

type paymentMethodRepository struct {
	db *gorm.DB
}

func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodRepository{db: db}
}

func (r *paymentMethodRepository) Create(ctx context.Context, pm *entity.PaymentMethod) error {
	return r.db.WithContext(ctx).Create(pm).Error
}

func (r *paymentMethodRepository) FindByID(ctx context.Context, id uint) (*entity.PaymentMethod, error) {
	var pm entity.PaymentMethod
	if err := r.db.WithContext(ctx).Preload("Outlet").First(&pm, id).Error; err != nil {
		return nil, err
	}
	return &pm, nil
}

func (r *paymentMethodRepository) FindByOutletID(ctx context.Context, outletID uint) ([]entity.PaymentMethod, error) {
	var pms []entity.PaymentMethod
	if err := r.db.WithContext(ctx).Where("outlet_id = ?", outletID).Find(&pms).Error; err != nil {
		return nil, err
	}
	return pms, nil
}

func (r *paymentMethodRepository) Update(ctx context.Context, pm *entity.PaymentMethod) error {
	return r.db.WithContext(ctx).Save(pm).Error
}

func (r *paymentMethodRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.PaymentMethod{}, id).Error
}
