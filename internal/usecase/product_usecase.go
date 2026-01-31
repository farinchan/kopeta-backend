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

type ProductUseCase interface {
	Create(ctx context.Context, req *dto.CreateProductRequest) (*dto.ProductResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.ProductResponse, error)
	GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.ProductResponse, int64, error)
	GetByCategoryID(ctx context.Context, categoryID uint, page, limit int) ([]dto.ProductResponse, int64, error)
	Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]dto.ProductResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error)
	Delete(ctx context.Context, id uint) error
}

type productUseCase struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.ProductCategoryRepository
	businessRepo repository.BusinessRepository
}

func NewProductUseCase(productRepo repository.ProductRepository, categoryRepo repository.ProductCategoryRepository, businessRepo repository.BusinessRepository) ProductUseCase {
	return &productUseCase{productRepo: productRepo, categoryRepo: categoryRepo, businessRepo: businessRepo}
}

func (u *productUseCase) Create(ctx context.Context, req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	_, err := u.businessRepo.FindByID(ctx, req.BusinessID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	if req.CategoryID != nil {
		_, err := u.categoryRepo.FindByID(ctx, *req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, err
		}
	}

	product := &entity.Product{
		BusinessID:  req.BusinessID,
		CategoryID:  req.CategoryID,
		Image:       req.Image,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	if err := u.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}

	return u.toResponse(product), nil
}

func (u *productUseCase) GetByID(ctx context.Context, id uint) (*dto.ProductResponse, error) {
	product, err := u.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return u.toResponse(product), nil
}

func (u *productUseCase) GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.ProductResponse, int64, error) {
	products, total, err := u.productRepo.FindByBusinessID(ctx, businessID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.ProductResponse
	for _, p := range products {
		response = append(response, *u.toResponse(&p))
	}
	return response, total, nil
}

func (u *productUseCase) GetByCategoryID(ctx context.Context, categoryID uint, page, limit int) ([]dto.ProductResponse, int64, error) {
	products, total, err := u.productRepo.FindByCategoryID(ctx, categoryID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.ProductResponse
	for _, p := range products {
		response = append(response, *u.toResponse(&p))
	}
	return response, total, nil
}

func (u *productUseCase) Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]dto.ProductResponse, int64, error) {
	products, total, err := u.productRepo.Search(ctx, businessID, query, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.ProductResponse
	for _, p := range products {
		response = append(response, *u.toResponse(&p))
	}
	return response, total, nil
}

func (u *productUseCase) Update(ctx context.Context, id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	product, err := u.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if req.CategoryID != nil {
		_, err := u.categoryRepo.FindByID(ctx, *req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, err
		}
		product.CategoryID = req.CategoryID
	}

	if req.Image != "" {
		product.Image = req.Image
	}
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if !req.Price.IsZero() {
		product.Price = req.Price
	}

	if err := u.productRepo.Update(ctx, product); err != nil {
		return nil, err
	}

	return u.toResponse(product), nil
}

func (u *productUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}
	return u.productRepo.Delete(ctx, id)
}

func (u *productUseCase) toResponse(product *entity.Product) *dto.ProductResponse {
	resp := &dto.ProductResponse{
		ID:          product.ID,
		BusinessID:  product.BusinessID,
		CategoryID:  product.CategoryID,
		Image:       product.Image,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}

	if product.Category != nil {
		resp.Category = &dto.ProductCategoryResponse{
			ID:   product.Category.ID,
			Name: product.Category.Name,
		}
	}

	return resp
}
