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

type CustomerUseCase interface {
	Create(ctx context.Context, req *dto.CreateCustomerRequest) (*dto.CustomerResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.CustomerResponse, error)
	GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.CustomerResponse, int64, error)
	Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]dto.CustomerResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateCustomerRequest) (*dto.CustomerResponse, error)
	Delete(ctx context.Context, id uint) error
}

type customerUseCase struct {
	customerRepo repository.CustomerRepository
	businessRepo repository.BusinessRepository
}

func NewCustomerUseCase(customerRepo repository.CustomerRepository, businessRepo repository.BusinessRepository) CustomerUseCase {
	return &customerUseCase{customerRepo: customerRepo, businessRepo: businessRepo}
}

func (u *customerUseCase) Create(ctx context.Context, req *dto.CreateCustomerRequest) (*dto.CustomerResponse, error) {
	_, err := u.businessRepo.FindByID(ctx, req.BusinessID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("business not found")
		}
		return nil, err
	}

	customer := &entity.Customer{
		BusinessID: req.BusinessID,
		Name:       req.Name,
		Phone:      req.Phone,
		Email:      req.Email,
		Address:    req.Address,
	}

	if err := u.customerRepo.Create(ctx, customer); err != nil {
		return nil, err
	}

	return u.toResponse(customer), nil
}

func (u *customerUseCase) GetByID(ctx context.Context, id uint) (*dto.CustomerResponse, error) {
	customer, err := u.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}
	return u.toResponse(customer), nil
}

func (u *customerUseCase) GetByBusinessID(ctx context.Context, businessID uuid.UUID, page, limit int) ([]dto.CustomerResponse, int64, error) {
	customers, total, err := u.customerRepo.FindByBusinessID(ctx, businessID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.CustomerResponse
	for _, c := range customers {
		response = append(response, *u.toResponse(&c))
	}
	return response, total, nil
}

func (u *customerUseCase) Search(ctx context.Context, businessID uuid.UUID, query string, page, limit int) ([]dto.CustomerResponse, int64, error) {
	customers, total, err := u.customerRepo.Search(ctx, businessID, query, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.CustomerResponse
	for _, c := range customers {
		response = append(response, *u.toResponse(&c))
	}
	return response, total, nil
}

func (u *customerUseCase) Update(ctx context.Context, id uint, req *dto.UpdateCustomerRequest) (*dto.CustomerResponse, error) {
	customer, err := u.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	if req.Name != "" {
		customer.Name = req.Name
	}
	if req.Phone != "" {
		customer.Phone = req.Phone
	}
	if req.Email != "" {
		customer.Email = req.Email
	}
	if req.Address != "" {
		customer.Address = req.Address
	}

	if err := u.customerRepo.Update(ctx, customer); err != nil {
		return nil, err
	}

	return u.toResponse(customer), nil
}

func (u *customerUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("customer not found")
		}
		return err
	}
	return u.customerRepo.Delete(ctx, id)
}

func (u *customerUseCase) toResponse(customer *entity.Customer) *dto.CustomerResponse {
	return &dto.CustomerResponse{
		ID:         customer.ID,
		BusinessID: customer.BusinessID,
		Name:       customer.Name,
		Phone:      customer.Phone,
		Email:      customer.Email,
		Address:    customer.Address,
		CreatedAt:  customer.CreatedAt,
		UpdatedAt:  customer.UpdatedAt,
	}
}
