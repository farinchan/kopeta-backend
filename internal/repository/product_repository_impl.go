package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create creates a new product
func (r *productRepository) Create(ctx context.Context, product *entity.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// FindByID finds a product by ID
func (r *productRepository) FindByID(ctx context.Context, id uint) (*entity.Product, error) {
	var product entity.Product
	if err := r.db.WithContext(ctx).Preload("Category").Preload("Business").First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByBusinessID finds all products by business ID with pagination
func (r *productRepository) FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Product{}).Where("business_id = ?", businessID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// FindByCategoryID finds all products by category ID with pagination
func (r *productRepository) FindByCategoryID(ctx context.Context, categoryID uint, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Product{}).Where("category_id = ?", categoryID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Search searches products by name or description
func (r *productRepository) Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	offset := (page - 1) * limit
	searchQuery := "%" + query + "%"

	dbQuery := r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("business_id = ?", businessID).
		Where("name ILIKE ? OR description ILIKE ?", searchQuery, searchQuery)

	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := dbQuery.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Update updates a product
func (r *productRepository) Update(ctx context.Context, product *entity.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// Delete deletes a product (soft delete)
func (r *productRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Product{}, id).Error
}

// Product Category Repository Implementation

type productCategoryRepository struct {
	db *gorm.DB
}

// NewProductCategoryRepository creates a new product category repository
func NewProductCategoryRepository(db *gorm.DB) ProductCategoryRepository {
	return &productCategoryRepository{db: db}
}

// Create creates a new product category
func (r *productCategoryRepository) Create(ctx context.Context, category *entity.ProductCategory) error {
	return r.db.WithContext(ctx).Create(category).Error
}

// FindByID finds a product category by ID
func (r *productCategoryRepository) FindByID(ctx context.Context, id uint) (*entity.ProductCategory, error) {
	var category entity.ProductCategory
	if err := r.db.WithContext(ctx).Preload("Business").First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByBusinessID finds all product categories by business ID with pagination
func (r *productCategoryRepository) FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.ProductCategory, int64, error) {
	var categories []entity.ProductCategory
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.ProductCategory{}).Where("business_id = ?", businessID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

// Update updates a product category
func (r *productCategoryRepository) Update(ctx context.Context, category *entity.ProductCategory) error {
	return r.db.WithContext(ctx).Save(category).Error
}

// Delete deletes a product category (soft delete)
func (r *productCategoryRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.ProductCategory{}, id).Error
}
