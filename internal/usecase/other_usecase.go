package usecase

import (
	"context"
	"errors"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"gorm.io/gorm"
)

// PaymentMethodUseCase interface
type PaymentMethodUseCase interface {
	Create(ctx context.Context, req *dto.CreatePaymentMethodRequest) (*dto.PaymentMethodResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.PaymentMethodResponse, error)
	GetByOutletID(ctx context.Context, outletID uint) ([]dto.PaymentMethodResponse, error)
	Update(ctx context.Context, id uint, req *dto.UpdatePaymentMethodRequest) (*dto.PaymentMethodResponse, error)
	Delete(ctx context.Context, id uint) error
}

type paymentMethodUseCase struct {
	pmRepo repository.PaymentMethodRepository
}

func NewPaymentMethodUseCase(pmRepo repository.PaymentMethodRepository) PaymentMethodUseCase {
	return &paymentMethodUseCase{pmRepo: pmRepo}
}

func (u *paymentMethodUseCase) Create(ctx context.Context, req *dto.CreatePaymentMethodRequest) (*dto.PaymentMethodResponse, error) {
	pm := &entity.PaymentMethod{
		OutletID: req.OutletID,
		Name:     req.Name,
		Type:     entity.PaymentMethodType(req.Type),
	}
	if err := u.pmRepo.Create(ctx, pm); err != nil {
		return nil, err
	}
	return u.toResponse(pm), nil
}

func (u *paymentMethodUseCase) GetByID(ctx context.Context, id uint) (*dto.PaymentMethodResponse, error) {
	pm, err := u.pmRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment method not found")
		}
		return nil, err
	}
	return u.toResponse(pm), nil
}

func (u *paymentMethodUseCase) GetByOutletID(ctx context.Context, outletID uint) ([]dto.PaymentMethodResponse, error) {
	pms, err := u.pmRepo.FindByOutletID(ctx, outletID)
	if err != nil {
		return nil, err
	}
	var response []dto.PaymentMethodResponse
	for _, pm := range pms {
		response = append(response, *u.toResponse(&pm))
	}
	return response, nil
}

func (u *paymentMethodUseCase) Update(ctx context.Context, id uint, req *dto.UpdatePaymentMethodRequest) (*dto.PaymentMethodResponse, error) {
	pm, err := u.pmRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment method not found")
		}
		return nil, err
	}
	if req.Name != "" {
		pm.Name = req.Name
	}
	if req.Type != "" {
		pm.Type = entity.PaymentMethodType(req.Type)
	}
	if err := u.pmRepo.Update(ctx, pm); err != nil {
		return nil, err
	}
	return u.toResponse(pm), nil
}

func (u *paymentMethodUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.pmRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("payment method not found")
		}
		return err
	}
	return u.pmRepo.Delete(ctx, id)
}

func (u *paymentMethodUseCase) toResponse(pm *entity.PaymentMethod) *dto.PaymentMethodResponse {
	return &dto.PaymentMethodResponse{
		ID:        pm.ID,
		OutletID:  pm.OutletID,
		Name:      pm.Name,
		Type:      string(pm.Type),
		CreatedAt: pm.CreatedAt,
		UpdatedAt: pm.UpdatedAt,
	}
}

// TableUseCase interface
type TableUseCase interface {
	Create(ctx context.Context, req *dto.CreateTableRequest) (*dto.TableResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.TableResponse, error)
	GetByOutletID(ctx context.Context, outletID uint) ([]dto.TableResponse, error)
	GetAvailable(ctx context.Context, outletID uint) ([]dto.TableResponse, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
	Update(ctx context.Context, id uint, req *dto.UpdateTableRequest) (*dto.TableResponse, error)
	Delete(ctx context.Context, id uint) error
}

type tableUseCase struct {
	tableRepo repository.TableRepository
}

func NewTableUseCase(tableRepo repository.TableRepository) TableUseCase {
	return &tableUseCase{tableRepo: tableRepo}
}

func (u *tableUseCase) Create(ctx context.Context, req *dto.CreateTableRequest) (*dto.TableResponse, error) {
	status := entity.TableStatusAvailable
	if req.Status != "" {
		status = entity.TableStatus(req.Status)
	}
	capacity := 4
	if req.Capacity > 0 {
		capacity = req.Capacity
	}
	table := &entity.Table{
		OutletID: req.OutletID,
		Name:     req.Name,
		Location: req.Location,
		Status:   status,
		Capacity: capacity,
	}
	if err := u.tableRepo.Create(ctx, table); err != nil {
		return nil, err
	}
	return u.toResponse(table), nil
}

func (u *tableUseCase) GetByID(ctx context.Context, id uint) (*dto.TableResponse, error) {
	table, err := u.tableRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("table not found")
		}
		return nil, err
	}
	return u.toResponse(table), nil
}

func (u *tableUseCase) GetByOutletID(ctx context.Context, outletID uint) ([]dto.TableResponse, error) {
	tables, err := u.tableRepo.FindByOutletID(ctx, outletID)
	if err != nil {
		return nil, err
	}
	var response []dto.TableResponse
	for _, t := range tables {
		response = append(response, *u.toResponse(&t))
	}
	return response, nil
}

func (u *tableUseCase) GetAvailable(ctx context.Context, outletID uint) ([]dto.TableResponse, error) {
	tables, err := u.tableRepo.FindAvailable(ctx, outletID)
	if err != nil {
		return nil, err
	}
	var response []dto.TableResponse
	for _, t := range tables {
		response = append(response, *u.toResponse(&t))
	}
	return response, nil
}

func (u *tableUseCase) UpdateStatus(ctx context.Context, id uint, status string) error {
	return u.tableRepo.UpdateStatus(ctx, id, entity.TableStatus(status))
}

func (u *tableUseCase) Update(ctx context.Context, id uint, req *dto.UpdateTableRequest) (*dto.TableResponse, error) {
	table, err := u.tableRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("table not found")
		}
		return nil, err
	}
	if req.Name != "" {
		table.Name = req.Name
	}
	if req.Location != "" {
		table.Location = req.Location
	}
	if req.Status != "" {
		table.Status = entity.TableStatus(req.Status)
	}
	if req.Capacity > 0 {
		table.Capacity = req.Capacity
	}
	if err := u.tableRepo.Update(ctx, table); err != nil {
		return nil, err
	}
	return u.toResponse(table), nil
}

func (u *tableUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.tableRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("table not found")
		}
		return err
	}
	return u.tableRepo.Delete(ctx, id)
}

func (u *tableUseCase) toResponse(table *entity.Table) *dto.TableResponse {
	return &dto.TableResponse{
		ID:        table.ID,
		OutletID:  table.OutletID,
		Name:      table.Name,
		Location:  table.Location,
		Status:    string(table.Status),
		Capacity:  table.Capacity,
		CreatedAt: table.CreatedAt,
		UpdatedAt: table.UpdatedAt,
	}
}
