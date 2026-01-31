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

type BusinessUseCase interface {
	Create(ctx context.Context, req *dto.CreateBusinessRequest) (*dto.BusinessResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.BusinessResponse, error)
	GetAll(ctx context.Context, page, limit int) ([]dto.BusinessResponse, int64, error)
	Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBusinessRequest) (*dto.BusinessResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type businessUseCase struct {
	businessRepo repository.BusinessRepository
}

func NewBusinessUseCase(businessRepo repository.BusinessRepository) BusinessUseCase {
	return &businessUseCase{businessRepo: businessRepo}
}

func (u *businessUseCase) Create(ctx context.Context, req *dto.CreateBusinessRequest) (*dto.BusinessResponse, error) {
	existing, err := u.businessRepo.FindByDomain(ctx, req.Domain)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("domain already exists")
	}

	business := &entity.Business{
		Domain: req.Domain,
		Name:   req.Name,
	}

	if err := u.businessRepo.Create(ctx, business); err != nil {
		return nil, err
	}

	return &dto.BusinessResponse{
		ID:        business.ID,
		Domain:    business.Domain,
		Name:      business.Name,
		CreatedAt: business.CreatedAt,
		UpdatedAt: business.UpdatedAt,
	}, nil
}

func (u *businessUseCase) GetByID(ctx context.Context, id uuid.UUID) (*dto.BusinessResponse, error) {
	business, err := u.businessRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	return &dto.BusinessResponse{
		ID:        business.ID,
		Domain:    business.Domain,
		Name:      business.Name,
		CreatedAt: business.CreatedAt,
		UpdatedAt: business.UpdatedAt,
	}, nil
}

func (u *businessUseCase) GetAll(ctx context.Context, page, limit int) ([]dto.BusinessResponse, int64, error) {
	businesses, total, err := u.businessRepo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.BusinessResponse
	for _, b := range businesses {
		response = append(response, dto.BusinessResponse{
			ID:        b.ID,
			Domain:    b.Domain,
			Name:      b.Name,
			CreatedAt: b.CreatedAt,
			UpdatedAt: b.UpdatedAt,
		})
	}

	return response, total, nil
}

func (u *businessUseCase) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateBusinessRequest) (*dto.BusinessResponse, error) {
	business, err := u.businessRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	if req.Domain != "" && req.Domain != business.Domain {
		existing, err := u.businessRepo.FindByDomain(ctx, req.Domain)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("domain already exists")
		}
		business.Domain = req.Domain
	}

	if req.Name != "" {
		business.Name = req.Name
	}

	if err := u.businessRepo.Update(ctx, business); err != nil {
		return nil, err
	}

	return &dto.BusinessResponse{
		ID:        business.ID,
		Domain:    business.Domain,
		Name:      business.Name,
		CreatedAt: business.CreatedAt,
		UpdatedAt: business.UpdatedAt,
	}, nil
}

func (u *businessUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := u.businessRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("business not found")
		}
		return err
	}
	return u.businessRepo.Delete(ctx, id)
}
