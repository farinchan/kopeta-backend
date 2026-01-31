package usecase

import (
	"context"
	"errors"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CouponUseCase interface {
	Create(ctx context.Context, req *dto.CreateCouponRequest) (*dto.CouponResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.CouponResponse, error)
	GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.CouponResponse, int64, error)
	GetActive(ctx context.Context, outletID uint) ([]dto.CouponResponse, error)
	Validate(ctx context.Context, req *dto.ValidateCouponRequest) (*dto.ValidateCouponResponse, error)
	Update(ctx context.Context, id uint, req *dto.UpdateCouponRequest) (*dto.CouponResponse, error)
	Delete(ctx context.Context, id uint) error
}

type couponUseCase struct {
	couponRepo repository.CouponRepository
}

func NewCouponUseCase(couponRepo repository.CouponRepository) CouponUseCase {
	return &couponUseCase{couponRepo: couponRepo}
}

func (u *couponUseCase) Create(ctx context.Context, req *dto.CreateCouponRequest) (*dto.CouponResponse, error) {
	existing, err := u.couponRepo.FindByCode(ctx, req.OutletID, req.Code)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("coupon code already exists")
	}

	coupon := &entity.Coupon{
		OutletID:      req.OutletID,
		Code:          req.Code,
		Description:   req.Description,
		DiscountType:  entity.DiscountType(req.DiscountType),
		DiscountValue: req.DiscountValue,
		MaxUsage:      req.MaxUsage,
		ValidFrom:     req.ValidFrom,
		ValidUntil:    req.ValidUntil,
		IsActive:      req.IsActive,
	}

	if err := u.couponRepo.Create(ctx, coupon); err != nil {
		return nil, err
	}

	return u.toResponse(coupon), nil
}

func (u *couponUseCase) GetByID(ctx context.Context, id uint) (*dto.CouponResponse, error) {
	coupon, err := u.couponRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("coupon not found")
		}
		return nil, err
	}
	return u.toResponse(coupon), nil
}

func (u *couponUseCase) GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.CouponResponse, int64, error) {
	coupons, total, err := u.couponRepo.FindByOutletID(ctx, outletID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.CouponResponse
	for _, c := range coupons {
		response = append(response, *u.toResponse(&c))
	}
	return response, total, nil
}

func (u *couponUseCase) GetActive(ctx context.Context, outletID uint) ([]dto.CouponResponse, error) {
	coupons, err := u.couponRepo.FindActive(ctx, outletID)
	if err != nil {
		return nil, err
	}

	var response []dto.CouponResponse
	for _, c := range coupons {
		response = append(response, *u.toResponse(&c))
	}
	return response, nil
}

func (u *couponUseCase) Validate(ctx context.Context, req *dto.ValidateCouponRequest) (*dto.ValidateCouponResponse, error) {
	coupon, err := u.couponRepo.FindByCode(ctx, req.OutletID, req.CouponCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.ValidateCouponResponse{Valid: false, Message: "Coupon not found"}, nil
		}
		return nil, err
	}

	if !coupon.IsValid() {
		return &dto.ValidateCouponResponse{Valid: false, Message: "Coupon is not valid or expired"}, nil
	}

	var discountAmount decimal.Decimal
	if coupon.DiscountType == entity.DiscountTypePercentage {
		discountAmount = req.Total.Mul(coupon.DiscountValue).Div(decimal.NewFromInt(100))
	} else {
		discountAmount = coupon.DiscountValue
	}

	return &dto.ValidateCouponResponse{
		Valid:          true,
		Message:        "Coupon is valid",
		DiscountType:   string(coupon.DiscountType),
		DiscountValue:  coupon.DiscountValue,
		DiscountAmount: discountAmount,
	}, nil
}

func (u *couponUseCase) Update(ctx context.Context, id uint, req *dto.UpdateCouponRequest) (*dto.CouponResponse, error) {
	coupon, err := u.couponRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("coupon not found")
		}
		return nil, err
	}

	if req.Code != "" {
		coupon.Code = req.Code
	}
	if req.Description != "" {
		coupon.Description = req.Description
	}
	if req.DiscountType != "" {
		coupon.DiscountType = entity.DiscountType(req.DiscountType)
	}
	if !req.DiscountValue.IsZero() {
		coupon.DiscountValue = req.DiscountValue
	}
	if req.MaxUsage != 0 {
		coupon.MaxUsage = req.MaxUsage
	}
	if req.ValidFrom != nil {
		coupon.ValidFrom = *req.ValidFrom
	}
	if req.ValidUntil != nil {
		coupon.ValidUntil = *req.ValidUntil
	}
	if req.IsActive != nil {
		coupon.IsActive = *req.IsActive
	}

	if err := u.couponRepo.Update(ctx, coupon); err != nil {
		return nil, err
	}

	return u.toResponse(coupon), nil
}

func (u *couponUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.couponRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("coupon not found")
		}
		return err
	}
	return u.couponRepo.Delete(ctx, id)
}

func (u *couponUseCase) toResponse(coupon *entity.Coupon) *dto.CouponResponse {
	return &dto.CouponResponse{
		ID:            coupon.ID,
		OutletID:      coupon.OutletID,
		Code:          coupon.Code,
		Description:   coupon.Description,
		DiscountType:  string(coupon.DiscountType),
		DiscountValue: coupon.DiscountValue,
		MaxUsage:      coupon.MaxUsage,
		UsageCount:    coupon.UsageCount,
		ValidFrom:     coupon.ValidFrom,
		ValidUntil:    coupon.ValidUntil,
		IsActive:      coupon.IsActive,
		IsValid:       coupon.IsValid(),
		CreatedAt:     coupon.CreatedAt,
		UpdatedAt:     coupon.UpdatedAt,
	}
}
