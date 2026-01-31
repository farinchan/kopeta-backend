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

// ProductCategoryHandler handles product category requests
type ProductCategoryHandler struct {
	categoryUseCase usecase.ProductCategoryUseCase
	validator       *validator.Validator
}

func NewProductCategoryHandler(categoryUseCase usecase.ProductCategoryUseCase, validator *validator.Validator) *ProductCategoryHandler {
	return &ProductCategoryHandler{categoryUseCase: categoryUseCase, validator: validator}
}

func (h *ProductCategoryHandler) Create(c *gin.Context) {
	var req dto.CreateProductCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.categoryUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Category created successfully", result)
}

func (h *ProductCategoryHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid category ID", nil)
		return
	}

	result, err := h.categoryUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Category retrieved successfully", result)
}

func (h *ProductCategoryHandler) GetByBusinessID(c *gin.Context) {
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

	results, total, err := h.categoryUseCase.GetByBusinessID(c.Request.Context(), businessID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Categories retrieved successfully", results, meta)
}

func (h *ProductCategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid category ID", nil)
		return
	}

	var req dto.UpdateProductCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.categoryUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Category updated successfully", result)
}

func (h *ProductCategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid category ID", nil)
		return
	}

	if err := h.categoryUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
