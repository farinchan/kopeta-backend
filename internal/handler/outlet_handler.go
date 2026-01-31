package handler

import (
	"strconv"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/response"
	"github.com/farinchan/kopeta-backend/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OutletHandler struct {
	outletUseCase usecase.OutletUseCase
	validator     *validator.Validator
}

func NewOutletHandler(outletUseCase usecase.OutletUseCase, validator *validator.Validator) *OutletHandler {
	return &OutletHandler{outletUseCase: outletUseCase, validator: validator}
}

// Create godoc
// @Summary Create a new outlet
// @Tags Outlet
// @Accept json
// @Produce json
// @Param request body dto.CreateOutletRequest true "Outlet data"
// @Success 201 {object} response.Response{data=dto.OutletResponse}
// @Router /api/v1/outlets [post]
func (h *OutletHandler) Create(c *gin.Context) {
	var req dto.CreateOutletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.outletUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Outlet created successfully", result)
}

// GetByID godoc
// @Summary Get outlet by ID
// @Tags Outlet
// @Produce json
// @Param id path int true "Outlet ID"
// @Success 200 {object} response.Response{data=dto.OutletResponse}
// @Router /api/v1/outlets/{id} [get]
func (h *OutletHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid outlet ID", nil)
		return
	}

	result, err := h.outletUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Outlet retrieved successfully", result)
}

// GetByBusinessID godoc
// @Summary Get outlets by business ID
// @Tags Outlet
// @Produce json
// @Param business_id query string true "Business ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.OutletResponse}
// @Router /api/v1/outlets [get]
func (h *OutletHandler) GetByBusinessID(c *gin.Context) {
	businessIDStr := c.Query("business_id")
	if businessIDStr == "" {
		response.BadRequest(c, "business_id is required", nil)
		return
	}

	businessID, err := uuid.Parse(businessIDStr)
	if err != nil {
		response.BadRequest(c, "Invalid business ID", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, total, err := h.outletUseCase.GetByBusinessID(c.Request.Context(), businessID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Outlets retrieved successfully", results, meta)
}

// Update godoc
// @Summary Update an outlet
// @Tags Outlet
// @Accept json
// @Produce json
// @Param id path int true "Outlet ID"
// @Param request body dto.UpdateOutletRequest true "Outlet data"
// @Success 200 {object} response.Response{data=dto.OutletResponse}
// @Router /api/v1/outlets/{id} [put]
func (h *OutletHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid outlet ID", nil)
		return
	}

	var req dto.UpdateOutletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.outletUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Outlet updated successfully", result)
}

// Delete godoc
// @Summary Delete an outlet
// @Tags Outlet
// @Param id path int true "Outlet ID"
// @Success 204
// @Router /api/v1/outlets/{id} [delete]
func (h *OutletHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid outlet ID", nil)
		return
	}

	if err := h.outletUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
