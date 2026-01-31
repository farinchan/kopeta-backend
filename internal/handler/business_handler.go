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

type BusinessHandler struct {
	businessUseCase usecase.BusinessUseCase
	validator       *validator.Validator
}

func NewBusinessHandler(businessUseCase usecase.BusinessUseCase, validator *validator.Validator) *BusinessHandler {
	return &BusinessHandler{businessUseCase: businessUseCase, validator: validator}
}

// Create godoc
// @Summary Create a new business
// @Tags Business
// @Accept json
// @Produce json
// @Param request body dto.CreateBusinessRequest true "Business data"
// @Success 201 {object} response.Response{data=dto.BusinessResponse}
// @Router /api/v1/businesses [post]
func (h *BusinessHandler) Create(c *gin.Context) {
	var req dto.CreateBusinessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.businessUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Business created successfully", result)
}

// GetByID godoc
// @Summary Get business by ID
// @Tags Business
// @Produce json
// @Param id path string true "Business ID"
// @Success 200 {object} response.Response{data=dto.BusinessResponse}
// @Router /api/v1/businesses/{id} [get]
func (h *BusinessHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid business ID", nil)
		return
	}

	result, err := h.businessUseCase.GetByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Business retrieved successfully", result)
}

// GetAll godoc
// @Summary Get all businesses
// @Tags Business
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.BusinessResponse}
// @Router /api/v1/businesses [get]
func (h *BusinessHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, total, err := h.businessUseCase.GetAll(c.Request.Context(), page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Businesses retrieved successfully", results, meta)
}

// Update godoc
// @Summary Update a business
// @Tags Business
// @Accept json
// @Produce json
// @Param id path string true "Business ID"
// @Param request body dto.UpdateBusinessRequest true "Business data"
// @Success 200 {object} response.Response{data=dto.BusinessResponse}
// @Router /api/v1/businesses/{id} [put]
func (h *BusinessHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid business ID", nil)
		return
	}

	var req dto.UpdateBusinessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.businessUseCase.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Business updated successfully", result)
}

// Delete godoc
// @Summary Delete a business
// @Tags Business
// @Param id path string true "Business ID"
// @Success 204
// @Router /api/v1/businesses/{id} [delete]
func (h *BusinessHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "Invalid business ID", nil)
		return
	}

	if err := h.businessUseCase.Delete(c.Request.Context(), id); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
