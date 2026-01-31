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

type ProductHandler struct {
	productUseCase usecase.ProductUseCase
	validator      *validator.Validator
}

func NewProductHandler(productUseCase usecase.ProductUseCase, validator *validator.Validator) *ProductHandler {
	return &ProductHandler{productUseCase: productUseCase, validator: validator}
}

// Create godoc
// @Summary Create a new product
// @Tags Product
// @Accept json
// @Produce json
// @Param request body dto.CreateProductRequest true "Product data"
// @Success 201 {object} response.Response{data=dto.ProductResponse}
// @Router /api/v1/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.productUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Product created successfully", result)
}

// GetByID godoc
// @Summary Get product by ID
// @Tags Product
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response{data=dto.ProductResponse}
// @Router /api/v1/products/{id} [get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	result, err := h.productUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Product retrieved successfully", result)
}

// GetByBusinessID godoc
// @Summary Get products by business ID
// @Tags Product
// @Produce json
// @Param business_id query string true "Business ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.ProductResponse}
// @Router /api/v1/products [get]
func (h *ProductHandler) GetByBusinessID(c *gin.Context) {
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

	results, total, err := h.productUseCase.GetByBusinessID(c.Request.Context(), businessID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Products retrieved successfully", results, meta)
}

// Search godoc
// @Summary Search products
// @Tags Product
// @Produce json
// @Param business_id query string true "Business ID"
// @Param q query string true "Search query"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.ProductResponse}
// @Router /api/v1/products/search [get]
func (h *ProductHandler) Search(c *gin.Context) {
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

	results, total, err := h.productUseCase.Search(c.Request.Context(), businessID, query, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Products retrieved successfully", results, meta)
}

// Update godoc
// @Summary Update a product
// @Tags Product
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body dto.UpdateProductRequest true "Product data"
// @Success 200 {object} response.Response{data=dto.ProductResponse}
// @Router /api/v1/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.productUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Product updated successfully", result)
}

// Delete godoc
// @Summary Delete a product
// @Tags Product
// @Param id path int true "Product ID"
// @Success 204
// @Router /api/v1/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid product ID", nil)
		return
	}

	if err := h.productUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
