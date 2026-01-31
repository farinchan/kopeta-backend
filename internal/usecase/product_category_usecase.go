package usecase

import (
	"context"
	"errors"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductCategoryUseCase interface {
	Create(ctx context.Context, req *dto.CreateProductCategoryRequest) (*dto.ProductCategoryResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.ProductCategoryResponse, error)
	GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.ProductCategoryResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateProductCategoryRequest) (*dto.ProductCategoryResponse, error)
	Delete(ctx context.Context, id uint) error
}

type productCategoryUseCase struct {
	categoryRepo repository.ProductCategoryRepository
	businessRepo repository.BusinessRepository
}

func NewProductCategoryUseCase(categoryRepo repository.ProductCategoryRepository, businessRepo repository.BusinessRepository) ProductCategoryUseCase {
	return &productCategoryUseCase{categoryRepo: categoryRepo, businessRepo: businessRepo}
}

func (u *productCategoryUseCase) Create(ctx context.Context, req *dto.CreateProductCategoryRequest) (*dto.ProductCategoryResponse, error) {
	_, err := u.businessRepo.FindByID(ctx, req.BusinessID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	category := &entity.ProductCategory{
		BusinessID:  req.BusinessID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := u.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return u.toResponse(category), nil
}

func (u *productCategoryUseCase) GetByID(ctx context.Context, id uint) (*dto.ProductCategoryResponse, error) {
	category, err := u.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return u.toResponse(category), nil
}

func (u *productCategoryUseCase) GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.ProductCategoryResponse, int64, error) {
	categories, total, err := u.categoryRepo.FindByBusinessID(ctx, businessID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.ProductCategoryResponse
	for _, c := range categories {
		response = append(response, *u.toResponse(&c))
	}
	return response, total, nil
}

func (u *productCategoryUseCase) Update(ctx context.Context, id uint, req *dto.UpdateProductCategoryRequest) (*dto.ProductCategoryResponse, error) {
	category, err := u.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	if req.Name != "" {
		category.Name = req.Name
	}
	if req.Description != "" {
		category.Description = req.Description
	}

	if err := u.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}

	return u.toResponse(category), nil
}

func (u *productCategoryUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}
		return err
	}
	return u.categoryRepo.Delete(ctx, id)
}

func (u *productCategoryUseCase) toResponse(category *entity.ProductCategory) *dto.ProductCategoryResponse {
	return &dto.ProductCategoryResponse{
		ID:          category.ID,
		BusinessID:  category.BusinessID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}
