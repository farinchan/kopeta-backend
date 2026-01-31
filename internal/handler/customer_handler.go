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

// CustomerHandler handles customer-related requests
type CustomerHandler struct {
	customerUseCase usecase.CustomerUseCase
	validator       *validator.Validator
}

func NewCustomerHandler(customerUseCase usecase.CustomerUseCase, validator *validator.Validator) *CustomerHandler {
	return &CustomerHandler{customerUseCase: customerUseCase, validator: validator}
}

func (h *CustomerHandler) Create(c *gin.Context) {
	var req dto.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.customerUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Customer created successfully", result)
}

func (h *CustomerHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid customer ID", nil)
		return
	}

	result, err := h.customerUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Customer retrieved successfully", result)
}

func (h *CustomerHandler) GetByBusinessID(c *gin.Context) {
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

	results, total, err := h.customerUseCase.GetByBusinessID(c.Request.Context(), businessID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Customers retrieved successfully", results, meta)
}

func (h *CustomerHandler) Search(c *gin.Context) {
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

	query := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, total, err := h.customerUseCase.Search(c.Request.Context(), businessID, query, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Customers retrieved successfully", results, meta)
}

func (h *CustomerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid customer ID", nil)
		return
	}

	var req dto.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.customerUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Customer updated successfully", result)
}

func (h *CustomerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid customer ID", nil)
		return
	}

	if err := h.customerUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
