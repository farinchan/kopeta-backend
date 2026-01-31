package handler

import (
	"strconv"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/response"
	"github.com/farinchan/kopeta-backend/pkg/validator"
	"github.com/gin-gonic/gin"
)

type OutletStaffHandler struct {
	staffUseCase usecase.OutletStaffUseCase
	validator    *validator.Validator
}

func NewOutletStaffHandler(staffUseCase usecase.OutletStaffUseCase, validator *validator.Validator) *OutletStaffHandler {
	return &OutletStaffHandler{staffUseCase: staffUseCase, validator: validator}
}

// Create godoc
// @Summary Create a new outlet staff
// @Tags OutletStaff
// @Accept json
// @Produce json
// @Param request body dto.CreateOutletStaffRequest true "Staff data"
// @Success 201 {object} response.Response{data=dto.OutletStaffResponse}
// @Router /api/v1/outlet-staff [post]
func (h *OutletStaffHandler) Create(c *gin.Context) {
	var req dto.CreateOutletStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.staffUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Staff created successfully", result)
}

// Login godoc
// @Summary Login outlet staff
// @Tags OutletStaff
// @Accept json
// @Produce json
// @Param request body dto.OutletStaffLoginRequest true "Login credentials"
// @Success 200 {object} response.Response{data=dto.OutletStaffLoginResponse}
// @Router /api/v1/outlet-staff/login [post]
func (h *OutletStaffHandler) Login(c *gin.Context) {
	var req dto.OutletStaffLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.staffUseCase.Login(c.Request.Context(), &req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.Success(c, "Login successful", result)
}

// GetByID godoc
// @Summary Get outlet staff by ID
// @Tags OutletStaff
// @Produce json
// @Param id path int true "Staff ID"
// @Success 200 {object} response.Response{data=dto.OutletStaffResponse}
// @Router /api/v1/outlet-staff/{id} [get]
func (h *OutletStaffHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid staff ID", nil)
		return
	}

	result, err := h.staffUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Staff retrieved successfully", result)
}

// GetByOutletID godoc
// @Summary Get staff by outlet ID
// @Tags OutletStaff
// @Produce json
// @Param outlet_id query int true "Outlet ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.OutletStaffResponse}
// @Router /api/v1/outlet-staff [get]
func (h *OutletStaffHandler) GetByOutletID(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, total, err := h.staffUseCase.GetByOutletID(c.Request.Context(), uint(outletID), page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Staff retrieved successfully", results, meta)
}

// Update godoc
// @Summary Update an outlet staff
// @Tags OutletStaff
// @Accept json
// @Produce json
// @Param id path int true "Staff ID"
// @Param request body dto.UpdateOutletStaffRequest true "Staff data"
// @Success 200 {object} response.Response{data=dto.OutletStaffResponse}
// @Router /api/v1/outlet-staff/{id} [put]
func (h *OutletStaffHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid staff ID", nil)
		return
	}

	var req dto.UpdateOutletStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.staffUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Staff updated successfully", result)
}

// Delete godoc
// @Summary Delete an outlet staff
// @Tags OutletStaff
// @Param id path int true "Staff ID"
// @Success 204
// @Router /api/v1/outlet-staff/{id} [delete]
func (h *OutletStaffHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid staff ID", nil)
		return
	}

	if err := h.staffUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
