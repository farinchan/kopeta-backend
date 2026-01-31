package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
)

// PaymentMethodRepository defines the payment method repository interface
type PaymentMethodRepository interface {
	Create(ctx context.Context, pm *entity.PaymentMethod) error
	FindByID(ctx context.Context, id uint) (*entity.PaymentMethod, error)
	FindByOutletID(ctx context.Context, outletID uint) ([]entity.PaymentMethod, error)
	Update(ctx context.Context, pm *entity.PaymentMethod) error
	Delete(ctx context.Context, id uint) error
}

// TableRepository defines the table repository interface
type TableRepository interface {
	Create(ctx context.Context, table *entity.Table) error
	FindByID(ctx context.Context, id uint) (*entity.Table, error)
	FindByOutletID(ctx context.Context, outletID uint) ([]entity.Table, error)
	FindAvailable(ctx context.Context, outletID uint) ([]entity.Table, error)
	UpdateStatus(ctx context.Context, id uint, status entity.TableStatus) error
	Update(ctx context.Context, table *entity.Table) error
	Delete(ctx context.Context, id uint) error
}

// CouponRepository defines the coupon repository interface
type CouponRepository interface {
	Create(ctx context.Context, coupon *entity.Coupon) error
	FindByID(ctx context.Context, id uint) (*entity.Coupon, error)
	FindByCode(ctx context.Context, outletID uint, code string) (*entity.Coupon, error)
	FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.Coupon, int64, error)
	FindActive(ctx context.Context, outletID uint) ([]entity.Coupon, error)
	IncrementUsage(ctx context.Context, id uint) error
	Update(ctx context.Context, coupon *entity.Coupon) error
	Delete(ctx context.Context, id uint) error
}

// SettingRepository defines the setting repository interface
type SettingRepository interface {
	Create(ctx context.Context, setting *entity.Setting) error
	FindByID(ctx context.Context, id uint) (*entity.Setting, error)
	FindByKey(ctx context.Context, outletID uint, key string) (*entity.Setting, error)
	FindByOutletID(ctx context.Context, outletID uint) ([]entity.Setting, error)
	Upsert(ctx context.Context, setting *entity.Setting) error
	Update(ctx context.Context, setting *entity.Setting) error
	Delete(ctx context.Context, id uint) error
}

// PrinterRepository defines the printer repository interface
type PrinterRepository interface {
	Create(ctx context.Context, printer *entity.Printer) error
	FindByID(ctx context.Context, id uint) (*entity.Printer, error)
	FindByOutletID(ctx context.Context, outletID uint) ([]entity.Printer, error)
	FindDefault(ctx context.Context, outletID uint) (*entity.Printer, error)
	SetDefault(ctx context.Context, outletID, printerID uint) error
	Update(ctx context.Context, printer *entity.Printer) error
	Delete(ctx context.Context, id uint) error
}
