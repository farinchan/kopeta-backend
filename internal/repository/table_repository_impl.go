package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"gorm.io/gorm"
)

type tableRepository struct {
	db *gorm.DB
}

func NewTableRepository(db *gorm.DB) TableRepository {
	return &tableRepository{db: db}
}

func (r *tableRepository) Create(ctx context.Context, table *entity.Table) error {
	return r.db.WithContext(ctx).Create(table).Error
}

func (r *tableRepository) FindByID(ctx context.Context, id uint) (*entity.Table, error) {
	var table entity.Table
	if err := r.db.WithContext(ctx).Preload("Outlet").First(&table, id).Error; err != nil {
		return nil, err
	}
	return &table, nil
}

func (r *tableRepository) FindByOutletID(ctx context.Context, outletID uint) ([]entity.Table, error) {
	var tables []entity.Table
	if err := r.db.WithContext(ctx).Where("outlet_id = ?", outletID).Find(&tables).Error; err != nil {
		return nil, err
	}
	return tables, nil
}

func (r *tableRepository) FindAvailable(ctx context.Context, outletID uint) ([]entity.Table, error) {
	var tables []entity.Table
	if err := r.db.WithContext(ctx).Where("outlet_id = ? AND status = ?", outletID, entity.TableStatusAvailable).Find(&tables).Error; err != nil {
		return nil, err
	}
	return tables, nil
}

func (r *tableRepository) UpdateStatus(ctx context.Context, id uint, status entity.TableStatus) error {
	return r.db.WithContext(ctx).Model(&entity.Table{}).Where("id = ?", id).Update("status", status).Error
}

func (r *tableRepository) Update(ctx context.Context, table *entity.Table) error {
	return r.db.WithContext(ctx).Save(table).Error
}

func (r *tableRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Table{}, id).Error
}
