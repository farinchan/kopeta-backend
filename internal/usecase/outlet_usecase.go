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

type OutletUseCase interface {
	Create(ctx context.Context, req *dto.CreateOutletRequest) (*dto.OutletResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.OutletResponse, error)
	GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.OutletResponse, int64, error)
	GetAll(ctx context.Context, page, limit int) ([]dto.OutletResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateOutletRequest) (*dto.OutletResponse, error)
	Delete(ctx context.Context, id uint) error
}

type outletUseCase struct {
	outletRepo   repository.OutletRepository
	businessRepo repository.BusinessRepository
}

func NewOutletUseCase(outletRepo repository.OutletRepository, businessRepo repository.BusinessRepository) OutletUseCase {
	return &outletUseCase{outletRepo: outletRepo, businessRepo: businessRepo}
}

func (u *outletUseCase) Create(ctx context.Context, req *dto.CreateOutletRequest) (*dto.OutletResponse, error) {
	_, err := u.businessRepo.FindByID(ctx, req.BusinessID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	outlet := &entity.Outlet{
		BusinessID: req.BusinessID,
		Name:       req.Name,
		Address:    req.Address,
		Phone:      req.Phone,
		Email:      req.Email,
	}

	if err := u.outletRepo.Create(ctx, outlet); err != nil {
		return nil, err
	}

	return u.toResponse(outlet), nil
}

func (u *outletUseCase) GetByID(ctx context.Context, id uint) (*dto.OutletResponse, error) {
	outlet, err := u.outletRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("outlet not found")
		}
		return nil, err
	}
	return u.toResponse(outlet), nil
}

func (u *outletUseCase) GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.OutletResponse, int64, error) {
	outlets, total, err := u.outletRepo.FindByBusinessID(ctx, businessID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.OutletResponse
	for _, o := range outlets {
		response = append(response, *u.toResponse(&o))
	}
	return response, total, nil
}

func (u *outletUseCase) GetAll(ctx context.Context, page, limit int) ([]dto.OutletResponse, int64, error) {
	outlets, total, err := u.outletRepo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.OutletResponse
	for _, o := range outlets {
		response = append(response, *u.toResponse(&o))
	}
	return response, total, nil
}

func (u *outletUseCase) Update(ctx context.Context, id uint, req *dto.UpdateOutletRequest) (*dto.OutletResponse, error) {
	outlet, err := u.outletRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("outlet not found")
		}
		return nil, err
	}

	if req.Name != "" {
		outlet.Name = req.Name
	}
	if req.Address != "" {
		outlet.Address = req.Address
	}
	if req.Phone != "" {
		outlet.Phone = req.Phone
	}
	if req.Email != "" {
		outlet.Email = req.Email
	}

	if err := u.outletRepo.Update(ctx, outlet); err != nil {
		return nil, err
	}

	return u.toResponse(outlet), nil
}

func (u *outletUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.outletRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("outlet not found")
		}
		return err
	}
	return u.outletRepo.Delete(ctx, id)
}

func (u *outletUseCase) toResponse(outlet *entity.Outlet) *dto.OutletResponse {
	resp := &dto.OutletResponse{
		ID:         outlet.ID,
		BusinessID: outlet.BusinessID,
		Name:       outlet.Name,
		Address:    outlet.Address,
		Phone:      outlet.Phone,
		Email:      outlet.Email,
		CreatedAt:  outlet.CreatedAt,
		UpdatedAt:  outlet.UpdatedAt,
	}

	if outlet.Business.ID != uuid.Nil {
		resp.Business = &dto.BusinessResponse{
			ID:     outlet.Business.ID,
			Domain: outlet.Business.Domain,
			Name:   outlet.Business.Name,
		}
	}

	return resp
}
