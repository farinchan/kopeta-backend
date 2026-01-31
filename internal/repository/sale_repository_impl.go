package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type saleRepository struct {
	db *gorm.DB
}

// NewSaleRepository creates a new sale repository
func NewSaleRepository(db *gorm.DB) SaleRepository {
	return &saleRepository{db: db}
}

// Create creates a new sale
func (r *saleRepository) Create(ctx context.Context, sale *entity.Sale) error {
	return r.db.WithContext(ctx).Create(sale).Error
}

// FindByID finds a sale by ID with all related data
func (r *saleRepository) FindByID(ctx context.Context, id uint) (*entity.Sale, error) {
	var sale entity.Sale
	if err := r.db.WithContext(ctx).
		Preload("Outlet").
		Preload("OutletStaff").
		Preload("Customer").
		Preload("PaymentMethod").
		Preload("Table").
		Preload("SaleItems").
		Preload("SaleItems.Product").
		Preload("SaleCoupons").
		Preload("SaleCoupons.Coupon").
		First(&sale, id).Error; err != nil {
		return nil, err
	}
	return &sale, nil
}

// FindByInvoiceNumber finds a sale by invoice number
func (r *saleRepository) FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*entity.Sale, error) {
	var sale entity.Sale
	if err := r.db.WithContext(ctx).
		Preload("Outlet").
		Preload("OutletStaff").
		Preload("Customer").
		Preload("PaymentMethod").
		Preload("Table").
		Preload("SaleItems").
		Preload("SaleItems.Product").
		Preload("SaleCoupons").
		Preload("SaleCoupons.Coupon").
		Where("invoice_number = ?", invoiceNumber).
		First(&sale).Error; err != nil {
		return nil, err
	}
	return &sale, nil
}

// FindByOutletID finds all sales by outlet ID with pagination
func (r *saleRepository) FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.Sale, int64, error) {
	var sales []entity.Sale
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Sale{}).Where("outlet_id = ?", outletID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Preload("OutletStaff").
		Preload("Customer").
		Preload("PaymentMethod").
		Preload("Table").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&sales).Error; err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

// FindByOutletIDAndStatus finds sales by outlet ID and status
func (r *saleRepository) FindByOutletIDAndStatus(ctx context.Context, outletID uint, status entity.SaleStatus, page, limit int) ([]entity.Sale, int64, error) {
	var sales []entity.Sale
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Where("outlet_id = ? AND status = ?", outletID, status)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Preload("OutletStaff").
		Preload("Customer").
		Preload("PaymentMethod").
		Preload("Table").
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&sales).Error; err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

// FindByOutletIDAndDateRange finds sales within a date range
func (r *saleRepository) FindByOutletIDAndDateRange(ctx context.Context, outletID uint, startDate, endDate time.Time, page, limit int) ([]entity.Sale, int64, error) {
	var sales []entity.Sale
	var total int64

	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Where("outlet_id = ? AND sale_date BETWEEN ? AND ?", outletID, startDate, endDate)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Preload("OutletStaff").
		Preload("Customer").
		Preload("PaymentMethod").
		Preload("Table").
		Order("sale_date DESC").
		Offset(offset).Limit(limit).
		Find(&sales).Error; err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

// Update updates a sale
func (r *saleRepository) Update(ctx context.Context, sale *entity.Sale) error {
	return r.db.WithContext(ctx).Save(sale).Error
}

// Delete deletes a sale (soft delete)
func (r *saleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Sale{}, id).Error
}

// GetSalesSummary gets aggregated sales data
func (r *saleRepository) GetSalesSummary(ctx context.Context, outletID uint, startDate, endDate time.Time) (*SalesSummary, error) {
	var summary SalesSummary
	summary.SalesByStatus = make(map[string]int64)

	// Get totals
	var result struct {
		TotalSales      int64
		TotalRevenue    decimal.Decimal
		TotalDiscount   decimal.Decimal
		TotalTax        decimal.Decimal
		TotalGrandTotal decimal.Decimal
	}

	if err := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Select("COUNT(*) as total_sales, COALESCE(SUM(total), 0) as total_revenue, COALESCE(SUM(discount), 0) as total_discount, COALESCE(SUM(tax), 0) as total_tax, COALESCE(SUM(grand_total), 0) as total_grand_total").
		Where("outlet_id = ? AND sale_date BETWEEN ? AND ? AND status != ?", outletID, startDate, endDate, entity.SaleStatusVoid).
		Scan(&result).Error; err != nil {
		return nil, err
	}

	summary.TotalSales = result.TotalSales
	summary.TotalRevenue = result.TotalRevenue
	summary.TotalDiscount = result.TotalDiscount
	summary.TotalTax = result.TotalTax
	summary.TotalGrandTotal = result.TotalGrandTotal

	// Get sales by status
	var statusResults []struct {
		Status string
		Count  int64
	}

	if err := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Select("status, COUNT(*) as count").
		Where("outlet_id = ? AND sale_date BETWEEN ? AND ?", outletID, startDate, endDate).
		Group("status").
		Scan(&statusResults).Error; err != nil {
		return nil, err
	}

	for _, sr := range statusResults {
		summary.SalesByStatus[sr.Status] = sr.Count
	}

	return &summary, nil
}

// GetTopProducts gets top selling products
func (r *saleRepository) GetTopProducts(ctx context.Context, outletID uint, startDate, endDate time.Time, limit int) ([]TopProduct, error) {
	var topProducts []TopProduct

	if err := r.db.WithContext(ctx).
		Table("sale_items si").
		Select("si.product_id, p.name as product_name, SUM(si.quantity) as quantity, SUM(si.total) as revenue").
		Joins("JOIN sales s ON s.id = si.sale_id").
		Joins("JOIN products p ON p.id = si.product_id").
		Where("s.outlet_id = ? AND s.sale_date BETWEEN ? AND ? AND s.status = ?", outletID, startDate, endDate, entity.SaleStatusPaid).
		Group("si.product_id, p.name").
		Order("quantity DESC").
		Limit(limit).
		Scan(&topProducts).Error; err != nil {
		return nil, err
	}

	return topProducts, nil
}

// GetDailySales gets daily sales data
func (r *saleRepository) GetDailySales(ctx context.Context, outletID uint, startDate, endDate time.Time) ([]DailySales, error) {
	var dailySales []DailySales

	if err := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Select("DATE(sale_date) as date, COUNT(*) as total_sales, COALESCE(SUM(grand_total), 0) as revenue").
		Where("outlet_id = ? AND sale_date BETWEEN ? AND ? AND status = ?", outletID, startDate, endDate, entity.SaleStatusPaid).
		Group("DATE(sale_date)").
		Order("date").
		Scan(&dailySales).Error; err != nil {
		return nil, err
	}

	return dailySales, nil
}

// GenerateInvoiceNumber generates a unique invoice number
func (r *saleRepository) GenerateInvoiceNumber(ctx context.Context, outletID uint) (string, error) {
	var count int64
	today := time.Now().Format("20060102")

	if err := r.db.WithContext(ctx).Model(&entity.Sale{}).
		Where("outlet_id = ? AND DATE(created_at) = DATE(NOW())", outletID).
		Count(&count).Error; err != nil {
		return "", err
	}

	invoiceNumber := fmt.Sprintf("INV-%d-%s-%04d", outletID, today, count+1)
	return invoiceNumber, nil
}

// SaleItem Repository Implementation

type saleItemRepository struct {
	db *gorm.DB
}

// NewSaleItemRepository creates a new sale item repository
func NewSaleItemRepository(db *gorm.DB) SaleItemRepository {
	return &saleItemRepository{db: db}
}

// Create creates a new sale item
func (r *saleItemRepository) Create(ctx context.Context, item *entity.SaleItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

// CreateBatch creates multiple sale items
func (r *saleItemRepository) CreateBatch(ctx context.Context, items []entity.SaleItem) error {
	return r.db.WithContext(ctx).Create(&items).Error
}

// FindByID finds a sale item by ID
func (r *saleItemRepository) FindByID(ctx context.Context, id uint) (*entity.SaleItem, error) {
	var item entity.SaleItem
	if err := r.db.WithContext(ctx).Preload("Product").First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// FindBySaleID finds all sale items by sale ID
func (r *saleItemRepository) FindBySaleID(ctx context.Context, saleID uint) ([]entity.SaleItem, error) {
	var items []entity.SaleItem
	if err := r.db.WithContext(ctx).Preload("Product").Where("sale_id = ?", saleID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// Update updates a sale item
func (r *saleItemRepository) Update(ctx context.Context, item *entity.SaleItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

// Delete deletes a sale item
func (r *saleItemRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.SaleItem{}, id).Error
}

// DeleteBySaleID deletes all sale items by sale ID
func (r *saleItemRepository) DeleteBySaleID(ctx context.Context, saleID uint) error {
	return r.db.WithContext(ctx).Where("sale_id = ?", saleID).Delete(&entity.SaleItem{}).Error
}

// SaleCoupon Repository Implementation

type saleCouponRepository struct {
	db *gorm.DB
}

// NewSaleCouponRepository creates a new sale coupon repository
func NewSaleCouponRepository(db *gorm.DB) SaleCouponRepository {
	return &saleCouponRepository{db: db}
}

// Create creates a new sale coupon
func (r *saleCouponRepository) Create(ctx context.Context, saleCoupon *entity.SaleCoupon) error {
	return r.db.WithContext(ctx).Create(saleCoupon).Error
}

// FindBySaleID finds all sale coupons by sale ID
func (r *saleCouponRepository) FindBySaleID(ctx context.Context, saleID uint) ([]entity.SaleCoupon, error) {
	var coupons []entity.SaleCoupon
	if err := r.db.WithContext(ctx).Preload("Coupon").Where("sale_id = ?", saleID).Find(&coupons).Error; err != nil {
		return nil, err
	}
	return coupons, nil
}

// Delete deletes a sale coupon
func (r *saleCouponRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.SaleCoupon{}, id).Error
}
