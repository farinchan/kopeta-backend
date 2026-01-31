package repository

import (
	"context"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type customerRepository struct {
	db *gorm.DB
}

// NewCustomerRepository creates a new customer repository
func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &customerRepository{db: db}
}

// Create creates a new customer
func (r *customerRepository) Create(ctx context.Context, customer *entity.Customer) error {
	return r.db.WithContext(ctx).Create(customer).Error
}

// FindByID finds a customer by ID
func (r *customerRepository) FindByID(ctx context.Context, id uint) (*entity.Customer, error) {
	var customer entity.Customer
	if err := r.db.WithContext(ctx).First(&customer, id).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

// FindByBusinessID finds all customers by business ID with pagination
func (r *customerRepository) FindByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]entity.Customer, int64, error) {
	var customers []entity.Customer
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Customer{}).Where("business_id = ?", businessID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Find(&customers).Error; err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// FindByPhone finds a customer by phone within a business
func (r *customerRepository) FindByPhone(ctx context.Context, businessID uuid.UUID, phone string) (*entity.Customer, error) {
	var customer entity.Customer
	if err := r.db.WithContext(ctx).
		Where("business_id = ? AND phone = ?", businessID, phone).
		First(&customer).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

// Search searches customers by name, phone, or email
func (r *customerRepository) Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]entity.Customer, int64, error) {
	var customers []entity.Customer
	var total int64

	offset := (page - 1) * limit
	searchQuery := "%" + query + "%"

	dbQuery := r.db.WithContext(ctx).Model(&entity.Customer{}).
		Where("business_id = ?", businessID).
		Where("name ILIKE ? OR phone ILIKE ? OR email ILIKE ?", searchQuery, searchQuery, searchQuery)

	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := dbQuery.Offset(offset).Limit(limit).Find(&customers).Error; err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// Update updates a customer
func (r *customerRepository) Update(ctx context.Context, customer *entity.Customer) error {
	return r.db.WithContext(ctx).Save(customer).Error
}

// Delete deletes a customer (soft delete)
func (r *customerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Customer{}, id).Error
}
