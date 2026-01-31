package usecase

import (
	"context"
	"errors"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/entity"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"github.com/farinchan/kopeta-backend/pkg/utils"
	"gorm.io/gorm"
)

type OutletStaffUseCase interface {
	Create(ctx context.Context, req *dto.CreateOutletStaffRequest) (*dto.OutletStaffResponse, error)
	Login(ctx context.Context, req *dto.OutletStaffLoginRequest) (*dto.OutletStaffLoginResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.OutletStaffResponse, error)
	GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.OutletStaffResponse, int64, error)
	Update(ctx context.Context, id uint, req *dto.UpdateOutletStaffRequest) (*dto.OutletStaffResponse, error)
	Delete(ctx context.Context, id uint) error
}

type outletStaffUseCase struct {
	staffRepo  repository.OutletStaffRepository
	outletRepo repository.OutletRepository
	jwtManager *utils.JWTManager
}

func NewOutletStaffUseCase(staffRepo repository.OutletStaffRepository, outletRepo repository.OutletRepository, jwtManager *utils.JWTManager) OutletStaffUseCase {
	return &outletStaffUseCase{staffRepo: staffRepo, outletRepo: outletRepo, jwtManager: jwtManager}
}

func (u *outletStaffUseCase) Create(ctx context.Context, req *dto.CreateOutletStaffRequest) (*dto.OutletStaffResponse, error) {
	_, err := u.outletRepo.FindByID(ctx, req.OutletID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("outlet not found")
		}
		return nil, err
	}

	existing, err := u.staffRepo.FindByUsername(ctx, req.OutletID, req.Username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("username already exists in this outlet")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	staff := &entity.OutletStaff{
		OutletID: req.OutletID,
		Username: req.Username,
		Password: hashedPassword,
		Name:     req.Name,
		Role:     entity.OutletStaffRole(req.Role),
	}

	if err := u.staffRepo.Create(ctx, staff); err != nil {
		return nil, err
	}

	return u.toResponse(staff), nil
}

func (u *outletStaffUseCase) Login(ctx context.Context, req *dto.OutletStaffLoginRequest) (*dto.OutletStaffLoginResponse, error) {
	staff, err := u.staffRepo.FindByUsername(ctx, req.OutletID, req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if !utils.CheckPassword(req.Password, staff.Password) {
		return nil, errors.New("invalid credentials")
	}

	token, err := u.jwtManager.GenerateToken(staff.ID, staff.Username, string(staff.Role))
	if err != nil {
		return nil, err
	}

	return &dto.OutletStaffLoginResponse{
		Token: token,
		Staff: *u.toResponse(staff),
	}, nil
}

func (u *outletStaffUseCase) GetByID(ctx context.Context, id uint) (*dto.OutletStaffResponse, error) {
	staff, err := u.staffRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("staff not found")
		}
		return nil, err
	}
	return u.toResponse(staff), nil
}

func (u *outletStaffUseCase) GetByOutletID(ctx context.Context, outletID uint, page, limit int) ([]dto.OutletStaffResponse, int64, error) {
	staffs, total, err := u.staffRepo.FindByOutletID(ctx, outletID, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.OutletStaffResponse
	for _, s := range staffs {
		response = append(response, *u.toResponse(&s))
	}
	return response, total, nil
}

func (u *outletStaffUseCase) Update(ctx context.Context, id uint, req *dto.UpdateOutletStaffRequest) (*dto.OutletStaffResponse, error) {
	staff, err := u.staffRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("staff not found")
		}
		return nil, err
	}

	if req.Username != "" && req.Username != staff.Username {
		existing, err := u.staffRepo.FindByUsername(ctx, staff.OutletID, req.Username)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("username already exists")
		}
		staff.Username = req.Username
	}

	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		staff.Password = hashedPassword
	}

	if req.Name != "" {
		staff.Name = req.Name
	}

	if req.Role != "" {
		staff.Role = entity.OutletStaffRole(req.Role)
	}

	if err := u.staffRepo.Update(ctx, staff); err != nil {
		return nil, err
	}

	return u.toResponse(staff), nil
}

func (u *outletStaffUseCase) Delete(ctx context.Context, id uint) error {
	_, err := u.staffRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("staff not found")
		}
		return err
	}
	return u.staffRepo.Delete(ctx, id)
}

func (u *outletStaffUseCase) toResponse(staff *entity.OutletStaff) *dto.OutletStaffResponse {
	resp := &dto.OutletStaffResponse{
		ID:        staff.ID,
		OutletID:  staff.OutletID,
		Username:  staff.Username,
		Name:      staff.Name,
		Role:      string(staff.Role),
		CreatedAt: staff.CreatedAt,
		UpdatedAt: staff.UpdatedAt,
	}

	if staff.Outlet.ID != 0 {
		resp.Outlet = &dto.OutletResponse{
			ID:   staff.Outlet.ID,
			Name: staff.Outlet.Name,
		}
	}

	return resp
}
