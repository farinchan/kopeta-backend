package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// ===== Sale DTOs =====

type CreateSaleRequest struct {
	OutletID        uint            `json:"outlet_id" binding:"required" example:"1"`
	OutletStaffID   uint            `json:"outlet_staff_id" binding:"required" example:"1"`
	CustomerID      *uint           `json:"customer_id" binding:"omitempty" example:"1"`
	PaymentMethodID *uint           `json:"payment_method_id" binding:"omitempty" example:"1"`
	TableID         *uint           `json:"table_id" binding:"omitempty" example:"1"`
	Items           []SaleItemInput `json:"items" binding:"required,dive"`
	CouponCode      string          `json:"coupon_code" binding:"omitempty" example:"DISCOUNT10"`
	Tax             decimal.Decimal `json:"tax" binding:"omitempty" example:"10"`
}

type SaleItemInput struct {
	ProductID uint            `json:"product_id" binding:"required" example:"1"`
	Quantity  int             `json:"quantity" binding:"required,min=1" example:"2"`
	Discount  decimal.Decimal `json:"discount" binding:"omitempty" example:"0"`
}

type UpdateSaleRequest struct {
	CustomerID      *uint           `json:"customer_id" binding:"omitempty" example:"1"`
	PaymentMethodID *uint           `json:"payment_method_id" binding:"omitempty" example:"1"`
	TableID         *uint           `json:"table_id" binding:"omitempty" example:"1"`
	Status          string          `json:"status" binding:"omitempty,oneof=paid unpaid void hold" example:"paid"`
	Tax             decimal.Decimal `json:"tax" binding:"omitempty" example:"10"`
}

type AddSaleItemRequest struct {
	ProductID uint            `json:"product_id" binding:"required" example:"1"`
	Quantity  int             `json:"quantity" binding:"required,min=1" example:"2"`
	Discount  decimal.Decimal `json:"discount" binding:"omitempty" example:"0"`
}

type UpdateSaleItemRequest struct {
	Quantity int             `json:"quantity" binding:"omitempty,min=1" example:"3"`
	Discount decimal.Decimal `json:"discount" binding:"omitempty" example:"5000"`
}

type ApplyCouponRequest struct {
	CouponCode string `json:"coupon_code" binding:"required" example:"DISCOUNT10"`
}

type ProcessPaymentRequest struct {
	PaymentMethodID uint            `json:"payment_method_id" binding:"required" example:"1"`
	AmountPaid      decimal.Decimal `json:"amount_paid" binding:"required" example:"100000"`
}

type SaleResponse struct {
	ID              uint                   `json:"id" example:"1"`
	OutletID        uint                   `json:"outlet_id" example:"1"`
	OutletStaffID   uint                   `json:"outlet_staff_id" example:"1"`
	CustomerID      *uint                  `json:"customer_id" example:"1"`
	PaymentMethodID *uint                  `json:"payment_method_id" example:"1"`
	TableID         *uint                  `json:"table_id" example:"1"`
	InvoiceNumber   string                 `json:"invoice_number" example:"INV-2024-0001"`
	Total           decimal.Decimal        `json:"total" example:"100000"`
	Discount        decimal.Decimal        `json:"discount" example:"10000"`
	Tax             decimal.Decimal        `json:"tax" example:"9000"`
	GrandTotal      decimal.Decimal        `json:"grand_total" example:"99000"`
	Status          string                 `json:"status" example:"paid"`
	SaleDate        time.Time              `json:"sale_date" example:"2024-01-01T12:00:00Z"`
	Items           []SaleItemResponse     `json:"items,omitempty"`
	Coupons         []SaleCouponResponse   `json:"coupons,omitempty"`
	Outlet          *OutletResponse        `json:"outlet,omitempty"`
	Staff           *OutletStaffResponse   `json:"staff,omitempty"`
	Customer        *CustomerResponse      `json:"customer,omitempty"`
	PaymentMethod   *PaymentMethodResponse `json:"payment_method,omitempty"`
	Table           *TableResponse         `json:"table,omitempty"`
	CreatedAt       time.Time              `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt       time.Time              `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

type SaleItemResponse struct {
	ID        uint             `json:"id" example:"1"`
	SaleID    uint             `json:"sale_id" example:"1"`
	ProductID uint             `json:"product_id" example:"1"`
	Quantity  int              `json:"quantity" example:"2"`
	Price     decimal.Decimal  `json:"price" example:"25000"`
	Discount  decimal.Decimal  `json:"discount" example:"0"`
	Total     decimal.Decimal  `json:"total" example:"50000"`
	Product   *ProductResponse `json:"product,omitempty"`
	CreatedAt time.Time        `json:"created_at" example:"2024-01-01T00:00:00Z"`
}

type SaleCouponResponse struct {
	ID           uint            `json:"id" example:"1"`
	SaleID       uint            `json:"sale_id" example:"1"`
	CouponID     uint            `json:"coupon_id" example:"1"`
	AppliedValue decimal.Decimal `json:"applied_value" example:"10000"`
	Coupon       *CouponResponse `json:"coupon,omitempty"`
}

// Sales Summary/Report DTOs
type SalesSummaryRequest struct {
	OutletID  uint   `form:"outlet_id" binding:"required" example:"1"`
	StartDate string `form:"start_date" binding:"required" example:"2024-01-01"`
	EndDate   string `form:"end_date" binding:"required" example:"2024-01-31"`
}

type SalesSummaryResponse struct {
	TotalSales      int64                `json:"total_sales" example:"100"`
	TotalRevenue    decimal.Decimal      `json:"total_revenue" example:"10000000"`
	TotalDiscount   decimal.Decimal      `json:"total_discount" example:"500000"`
	TotalTax        decimal.Decimal      `json:"total_tax" example:"950000"`
	TotalGrandTotal decimal.Decimal      `json:"total_grand_total" example:"10450000"`
	AveragePerSale  decimal.Decimal      `json:"average_per_sale" example:"104500"`
	TopProducts     []TopProductResponse `json:"top_products"`
	SalesByStatus   map[string]int64     `json:"sales_by_status"`
	SalesByDate     []DailySalesResponse `json:"sales_by_date"`
}

type TopProductResponse struct {
	ProductID   uint            `json:"product_id" example:"1"`
	ProductName string          `json:"product_name" example:"Nasi Goreng"`
	Quantity    int64           `json:"quantity" example:"50"`
	Revenue     decimal.Decimal `json:"revenue" example:"1250000"`
}

type DailySalesResponse struct {
	Date       string          `json:"date" example:"2024-01-01"`
	TotalSales int64           `json:"total_sales" example:"10"`
	Revenue    decimal.Decimal `json:"revenue" example:"1000000"`
}
