package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"gorm.io/gorm"
)

type printerRepository struct {
	db *gorm.DB
}

func NewPrinterRepository(db *gorm.DB) PrinterRepository {
	return &printerRepository{db: db}
}

func (r *printerRepository) Create(ctx context.Context, printer *entity.Printer) error {
	return r.db.WithContext(ctx).Create(printer).Error
}

func (r *printerRepository) FindByID(ctx context.Context, id uint) (*entity.Printer, error) {
	var printer entity.Printer
	if err := r.db.WithContext(ctx).Preload("Outlet").First(&printer, id).Error; err != nil {
		return nil, err
	}
	return &printer, nil
}

func (r *printerRepository) FindByOutletID(ctx context.Context, outletID uint) ([]entity.Printer, error) {
	var printers []entity.Printer
	if err := r.db.WithContext(ctx).Where("outlet_id = ?", outletID).Find(&printers).Error; err != nil {
		return nil, err
	}
	return printers, nil
}

func (r *printerRepository) FindDefault(ctx context.Context, outletID uint) (*entity.Printer, error) {
	var printer entity.Printer
	if err := r.db.WithContext(ctx).Where("outlet_id = ? AND \"default\" = ?", outletID, true).First(&printer).Error; err != nil {
		return nil, err
	}
	return &printer, nil
}

func (r *printerRepository) SetDefault(ctx context.Context, outletID, printerID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.Printer{}).Where("outlet_id = ?", outletID).Update("default", false).Error; err != nil {
			return err
		}
		return tx.Model(&entity.Printer{}).Where("id = ?", printerID).Update("default", true).Error
	})
}

func (r *printerRepository) Update(ctx context.Context, printer *entity.Printer) error {
	return r.db.WithContext(ctx).Save(printer).Error
}

func (r *printerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Printer{}, id).Error
}
