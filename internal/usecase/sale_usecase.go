package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SaleUseCase interface {
	Create(ctx context.Context, req *dto.CreateSaleRequest) (*dto.SaleResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.SaleResponse, error)
	GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.SaleResponse, int64, error)
	GetByStatus(ctx context.Context, outletID uint, status string, page, limit int) ([]dto.SaleResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateSaleRequest) (*dto.SaleResponse, error)
	ProcessPayment(ctx context.Context, saleID uint, req *dto.ProcessPaymentRequest) (*dto.SaleResponse, error)
	VoidSale(ctx context.Context, id uint) error
	GetSummary(ctx context.Context, outletID uint, startDate, endDate time.Time) (*dto.SalesSummaryResponse, error)
}

type saleUseCase struct {
	saleRepo       repository.SaleRepository
	saleItemRepo   repository.SaleItemRepository
	saleCouponRepo repository.SaleCouponRepository
	productRepo    repository.ProductRepository
	couponRepo     repository.CouponRepository
	tableRepo      repository.TableRepository
}

func NewSaleUseCase(
	saleRepo repository.SaleRepository,
	saleItemRepo repository.SaleItemRepository,
	saleCouponRepo repository.SaleCouponRepository,
	productRepo repository.ProductRepository,
	couponRepo repository.CouponRepository,
	tableRepo repository.TableRepository,
) SaleUseCase {
	return &saleUseCase{
		saleRepo:       saleRepo,
		saleItemRepo:   saleItemRepo,
		saleCouponRepo: saleCouponRepo,
		productRepo:    productRepo,
		couponRepo:     couponRepo,
		tableRepo:      tableRepo,
	}
}

func (u *saleUseCase) Create(ctx context.Context, req *dto.CreateSaleRequest) (*dto.SaleResponse, error) {
	invoiceNumber, err := u.saleRepo.GenerateInvoiceNumber(ctx, req.OutletID)
	if err != nil {
		return nil, err
	}

	var total decimal.Decimal
	var saleItems []entity.SaleItem

	for _, item := range req.Items {
		product, err := u.productRepo.FindByID(ctx, item.ProductID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("product not found")
			}
			return nil, err
		}

		itemTotal := product.Price.Mul(decimal.NewFromInt(int64(item.Quantity))).Sub(item.Discount)
		total = total.Add(itemTotal)

		saleItems = append(saleItems, entity.SaleItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
			Discount:  item.Discount,
			Total:     itemTotal,
		})
	}

	var couponDiscount decimal.Decimal
	var coupon *entity.Coupon
	if req.CouponCode != "" {
		coupon, err = u.couponRepo.FindByCode(ctx, req.OutletID, req.CouponCode)
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		} else if coupon.IsValid() {
			if coupon.DiscountType == entity.DiscountTypePercentage {
				couponDiscount = total.Mul(coupon.DiscountValue).Div(decimal.NewFromInt(100))
			} else {
				couponDiscount = coupon.DiscountValue
			}
		}
	}

	taxAmount := total.Sub(couponDiscount).Mul(req.Tax).Div(decimal.NewFromInt(100))
	grandTotal := total.Sub(couponDiscount).Add(taxAmount)

	sale := &entity.Sale{
		OutletID:        req.OutletID,
		OutletStaffID:   req.OutletStaffID,
		CustomerID:      req.CustomerID,
		PaymentMethodID: req.PaymentMethodID,
		TableID:         req.TableID,
		InvoiceNumber:   invoiceNumber,
		Total:           total,
		Discount:        couponDiscount,
		Tax:             taxAmount,
		GrandTotal:      grandTotal,
		Status:          entity.SaleStatusUnpaid,
		SaleDate:        time.Now(),
	}

	if err := u.saleRepo.Create(ctx, sale); err != nil {
		return nil, err
	}

	for i := range saleItems {
		saleItems[i].SaleID = sale.ID
	}
	if err := u.saleItemRepo.CreateBatch(ctx, saleItems); err != nil {
		return nil, err
	}

	if coupon != nil && coupon.IsValid() {
		saleCoupon := &entity.SaleCoupon{
			SaleID:       sale.ID,
			CouponID:     coupon.ID,
			AppliedValue: couponDiscount,
		}
		if err := u.saleCouponRepo.Create(ctx, saleCoupon); err != nil {
			return nil, err
		}
		if err := u.couponRepo.IncrementUsage(ctx, coupon.ID); err != nil {
			return nil, err
		}
	}

	if req.TableID != nil {
		if err := u.tableRepo.UpdateStatus(ctx, *req.TableID, entity.TableStatusOccupied); err != nil {
			return nil, err
		}
	}

	return u.GetByID(ctx, sale.ID)
}

func (u *saleUseCase) GetByID(ctx context.Context, id uint) (*dto.SaleResponse, error) {
	sale, err := u.saleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("sale not found")
		}
		return nil, err
	}
	return u.toResponse(sale), nil
}

func (u *saleUseCase) GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.SaleResponse, int64, error) {
	sales, total, err := u.saleRepo.FindByOutletID(ctx, outletID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.SaleResponse
	for _, s := range sales {
		response = append(response, *u.toResponse(&s))
	}
	return response, total, nil
}

func (u *saleUseCase) GetByStatus(ctx context.Context, outletID uint, status string, page, limit int) ([]dto.SaleResponse, int64, error) {
	sales, total, err := u.saleRepo.FindByOutletIDAndStatus(ctx, outletID, entity.SaleStatus(status), page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.SaleResponse
	for _, s := range sales {
		response = append(response, *u.toResponse(&s))
	}
	return response, total, nil
}

func (u *saleUseCase) Update(ctx context.Context, id uint, req *dto.UpdateSaleRequest) (*dto.SaleResponse, error) {
	sale, err := u.saleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("sale not found")
		}
		return nil, err
	}

	if req.CustomerID != nil {
		sale.CustomerID = req.CustomerID
	}
	if req.PaymentMethodID != nil {
		sale.PaymentMethodID = req.PaymentMethodID
	}
	if req.TableID != nil {
		sale.TableID = req.TableID
	}
	if req.Status != "" {
		sale.Status = entity.SaleStatus(req.Status)
	}

	if err := u.saleRepo.Update(ctx, sale); err != nil {
		return nil, err
	}

	return u.GetByID(ctx, id)
}

func (u *saleUseCase) ProcessPayment(ctx context.Context, saleID uint, req *dto.ProcessPaymentRequest) (*dto.SaleResponse, error) {
	sale, err := u.saleRepo.FindByID(ctx, saleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("sale not found")
		}
		return nil, err
	}

	if sale.Status == entity.SaleStatusPaid {
		return nil, errors.New("sale already paid")
	}

	if req.AmountPaid.LessThan(sale.GrandTotal) {
		return nil, errors.New("insufficient payment amount")
	}

	sale.PaymentMethodID = &req.PaymentMethodID
	sale.Status = entity.SaleStatusPaid

	if err := u.saleRepo.Update(ctx, sale); err != nil {
		return nil, err
	}

	if sale.TableID != nil {
		if err := u.tableRepo.UpdateStatus(ctx, *sale.TableID, entity.TableStatusAvailable); err != nil {
			return nil, err
		}
	}

	return u.GetByID(ctx, saleID)
}

func (u *saleUseCase) VoidSale(ctx context.Context, id uint) error {
	sale, err := u.saleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("sale not found")
		}
		return err
	}

	sale.Status = entity.SaleStatusVoid
	if err := u.saleRepo.Update(ctx, sale); err != nil {
		return err
	}

	if sale.TableID != nil {
		return u.tableRepo.UpdateStatus(ctx, *sale.TableID, entity.TableStatusAvailable)
	}

	return nil
}

func (u *saleUseCase) GetSummary(ctx context.Context, outletID uint, startDate, endDate time.Time) (*dto.SalesSummaryResponse, error) {
	summary, err := u.saleRepo.GetSalesSummary(ctx, outletID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	topProducts, err := u.saleRepo.GetTopProducts(ctx, outletID, startDate, endDate, 10)
	if err != nil {
		return nil, err
	}

	dailySales, err := u.saleRepo.GetDailySales(ctx, outletID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	var avgPerSale decimal.Decimal
	if summary.TotalSales > 0 {
		avgPerSale = summary.TotalGrandTotal.Div(decimal.NewFromInt(summary.TotalSales))
	}

	var topProductsDTO []dto.TopProductResponse
	for _, tp := range topProducts {
		topProductsDTO = append(topProductsDTO, dto.TopProductResponse{
			ProductID:   tp.ProductID,
			ProductName: tp.ProductName,
			Quantity:    tp.Quantity,
			Revenue:     tp.Revenue,
		})
	}

	var dailySalesDTO []dto.DailySalesResponse
	for _, ds := range dailySales {
		dailySalesDTO = append(dailySalesDTO, dto.DailySalesResponse{
			Date:       ds.Date.Format("2006-01-02"),
			TotalSales: ds.TotalSales,
			Revenue:    ds.Revenue,
		})
	}

	return &dto.SalesSummaryResponse{
		TotalSales:      summary.TotalSales,
		TotalRevenue:    summary.TotalRevenue,
		TotalDiscount:   summary.TotalDiscount,
		TotalTax:        summary.TotalTax,
		TotalGrandTotal: summary.TotalGrandTotal,
		AveragePerSale:  avgPerSale,
		TopProducts:     topProductsDTO,
		SalesByStatus:   summary.SalesByStatus,
		SalesByDate:     dailySalesDTO,
	}, nil
}

func (u *saleUseCase) toResponse(sale *entity.Sale) *dto.SaleResponse {
	resp := &dto.SaleResponse{
		ID:              sale.ID,
		OutletID:        sale.OutletID,
		OutletStaffID:   sale.OutletStaffID,
		CustomerID:      sale.CustomerID,
		PaymentMethodID: sale.PaymentMethodID,
		TableID:         sale.TableID,
		InvoiceNumber:   sale.InvoiceNumber,
		Total:           sale.Total,
		Discount:        sale.Discount,
		Tax:             sale.Tax,
		GrandTotal:      sale.GrandTotal,
		Status:          string(sale.Status),
		SaleDate:        sale.SaleDate,
		CreatedAt:       sale.CreatedAt,
		UpdatedAt:       sale.UpdatedAt,
	}

	for _, item := range sale.SaleItems {
		itemResp := dto.SaleItemResponse{
			ID:        item.ID,
			SaleID:    item.SaleID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
			Discount:  item.Discount,
			Total:     item.Total,
			CreatedAt: item.CreatedAt,
		}
		if item.Product.ID != 0 {
			itemResp.Product = &dto.ProductResponse{
				ID:    item.Product.ID,
				Name:  item.Product.Name,
				Price: item.Product.Price,
			}
		}
		resp.Items = append(resp.Items, itemResp)
	}

	return resp
}
