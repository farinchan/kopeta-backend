package repository

import (
	"context"
	"time"

	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/shopspring/decimal"
)

// SaleRepository defines the sale repository interface
type SaleRepository interface {
	Create(ctx context.Context, sale *entity.Sale) error
	FindByID(ctx context.Context, id uint) (*entity.Sale, error)
	FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*entity.Sale, error)
	FindByOutletID(ctx context.Context, outletID uint, page, limit int) ([]entity.Sale, int64, error)
	FindByOutletIDAndStatus(ctx context.Context, outletID uint, status entity.SaleStatus, page, limit int) ([]entity.Sale, int64, error)
	FindByOutletIDAndDateRange(ctx context.Context, outletID uint, startDate, endDate time.Time, page, limit int) ([]entity.Sale, int64, error)
	Update(ctx context.Context, sale *entity.Sale) error
	Delete(ctx context.Context, id uint) error

	// Reporting methods
	GetSalesSummary(ctx context.Context, outletID uint, startDate, endDate time.Time) (*SalesSummary, error)
	GetTopProducts(ctx context.Context, outletID uint, startDate, endDate time.Time, limit int) ([]TopProduct, error)
	GetDailySales(ctx context.Context, outletID uint, startDate, endDate time.Time) ([]DailySales, error)
	GenerateInvoiceNumber(ctx context.Context, outletID uint) (string, error)
}

// SalesSummary represents aggregated sales data
type SalesSummary struct {
	TotalSales      int64
	TotalRevenue    decimal.Decimal
	TotalDiscount   decimal.Decimal
	TotalTax        decimal.Decimal
	TotalGrandTotal decimal.Decimal
	SalesByStatus   map[string]int64
}

// TopProduct represents a top selling product
type TopProduct struct {
	ProductID   uint
	ProductName string
	Quantity    int64
	Revenue     decimal.Decimal
}

// DailySales represents daily sales data
type DailySales struct {
	Date       time.Time
	TotalSales int64
	Revenue    decimal.Decimal
}

// SaleItemRepository defines the sale item repository interface
type SaleItemRepository interface {
	Create(ctx context.Context, item *entity.SaleItem) error
	CreateBatch(ctx context.Context, items []entity.SaleItem) error
	FindByID(ctx context.Context, id uint) (*entity.SaleItem, error)
	FindBySaleID(ctx context.Context, saleID uint) ([]entity.SaleItem, error)
	Update(ctx context.Context, item *entity.SaleItem) error
	Delete(ctx context.Context, id uint) error
	DeleteBySaleID(ctx context.Context, saleID uint) error
}

// SaleCouponRepository defines the sale coupon repository interface
type SaleCouponRepository interface {
	Create(ctx context.Context, saleCoupon *entity.SaleCoupon) error
	FindBySaleID(ctx context.Context, saleID uint) ([]entity.SaleCoupon, error)
	Delete(ctx context.Context, id uint) error
}
