package handler

import (
	"strconv"
	"time"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/response"
	"github.com/farinchan/kopeta-backend/pkg/validator"
	"github.com/gin-gonic/gin"
)

type SaleHandler struct {
	saleUseCase usecase.SaleUseCase
	validator   *validator.Validator
}

func NewSaleHandler(saleUseCase usecase.SaleUseCase, validator *validator.Validator) *SaleHandler {
	return &SaleHandler{saleUseCase: saleUseCase, validator: validator}
}

// Create godoc
// @Summary Create a new sale
// @Tags Sale
// @Accept json
// @Produce json
// @Param request body dto.CreateSaleRequest true "Sale data"
// @Success 201 {object} response.Response{data=dto.SaleResponse}
// @Router /api/v1/sales [post]
func (h *SaleHandler) Create(c *gin.Context) {
	var req dto.CreateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.saleUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Sale created successfully", result)
}

// GetByID godoc
// @Summary Get sale by ID
// @Tags Sale
// @Produce json
// @Param id path int true "Sale ID"
// @Success 200 {object} response.Response{data=dto.SaleResponse}
// @Router /api/v1/sales/{id} [get]
func (h *SaleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid sale ID", nil)
		return
	}

	result, err := h.saleUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Sale retrieved successfully", result)
}

// GetByOutletID godoc
// @Summary Get sales by outlet ID
// @Tags Sale
// @Produce json
// @Param outlet_id query int true "Outlet ID"
// @Param status query string false "Sale status"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=[]dto.SaleResponse}
// @Router /api/v1/sales [get]
func (h *SaleHandler) GetByOutletID(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	var results []dto.SaleResponse
	var total int64

	if status != "" {
		results, total, err = h.saleUseCase.GetByStatus(c.Request.Context(), uint(outletID), status, page, limit)
	} else {
		results, total, err = h.saleUseCase.GetByOutletID(c.Request.Context(), uint(outletID), page, limit)
	}

	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Sales retrieved successfully", results, meta)
}

// Update godoc
// @Summary Update a sale
// @Tags Sale
// @Accept json
// @Produce json
// @Param id path int true "Sale ID"
// @Param request body dto.UpdateSaleRequest true "Sale data"
// @Success 200 {object} response.Response{data=dto.SaleResponse}
// @Router /api/v1/sales/{id} [put]
func (h *SaleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid sale ID", nil)
		return
	}

	var req dto.UpdateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.saleUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Sale updated successfully", result)
}

// ProcessPayment godoc
// @Summary Process payment for a sale
// @Tags Sale
// @Accept json
// @Produce json
// @Param id path int true "Sale ID"
// @Param request body dto.ProcessPaymentRequest true "Payment data"
// @Success 200 {object} response.Response{data=dto.SaleResponse}
// @Router /api/v1/sales/{id}/pay [post]
func (h *SaleHandler) ProcessPayment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid sale ID", nil)
		return
	}

	var req dto.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.saleUseCase.ProcessPayment(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Payment processed successfully", result)
}

// VoidSale godoc
// @Summary Void a sale
// @Tags Sale
// @Param id path int true "Sale ID"
// @Success 200 {object} response.Response
// @Router /api/v1/sales/{id}/void [post]
func (h *SaleHandler) VoidSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid sale ID", nil)
		return
	}

	if err := h.saleUseCase.VoidSale(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Sale voided successfully", nil)
}

// GetSummary godoc
// @Summary Get sales summary
// @Tags Sale
// @Produce json
// @Param outlet_id query int true "Outlet ID"
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {object} response.Response{data=dto.SalesSummaryResponse}
// @Router /api/v1/sales/summary [get]
func (h *SaleHandler) GetSummary(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		response.BadRequest(c, "Invalid start_date format", nil)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		response.BadRequest(c, "Invalid end_date format", nil)
		return
	}

	endDate = endDate.Add(24*time.Hour - time.Second)

	result, err := h.saleUseCase.GetSummary(c.Request.Context(), uint(outletID), startDate, endDate)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Sales summary retrieved successfully", result)
}
