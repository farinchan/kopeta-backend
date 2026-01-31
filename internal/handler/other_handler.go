package handler

import (
	"strconv"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/response"
	"github.com/farinchan/kopeta-backend/pkg/validator"
	"github.com/gin-gonic/gin"
)

// PaymentMethodHandler handles payment method requests
type PaymentMethodHandler struct {
	pmUseCase usecase.PaymentMethodUseCase
	validator *validator.Validator
}

func NewPaymentMethodHandler(pmUseCase usecase.PaymentMethodUseCase, validator *validator.Validator) *PaymentMethodHandler {
	return &PaymentMethodHandler{pmUseCase: pmUseCase, validator: validator}
}

func (h *PaymentMethodHandler) Create(c *gin.Context) {
	var req dto.CreatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.pmUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Payment method created successfully", result)
}

func (h *PaymentMethodHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid payment method ID", nil)
		return
	}

	result, err := h.pmUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Payment method retrieved successfully", result)
}

func (h *PaymentMethodHandler) GetByOutletID(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	results, err := h.pmUseCase.GetByOutletID(c.Request.Context(), uint(outletID))
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Payment methods retrieved successfully", results)
}

func (h *PaymentMethodHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid payment method ID", nil)
		return
	}

	var req dto.UpdatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.pmUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Payment method updated successfully", result)
}

func (h *PaymentMethodHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid payment method ID", nil)
		return
	}

	if err := h.pmUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}

// TableHandler handles table requests
type TableHandler struct {
	tableUseCase usecase.TableUseCase
	validator    *validator.Validator
}

func NewTableHandler(tableUseCase usecase.TableUseCase, validator *validator.Validator) *TableHandler {
	return &TableHandler{tableUseCase: tableUseCase, validator: validator}
}

func (h *TableHandler) Create(c *gin.Context) {
	var req dto.CreateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.tableUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Table created successfully", result)
}

func (h *TableHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid table ID", nil)
		return
	}

	result, err := h.tableUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Table retrieved successfully", result)
}

func (h *TableHandler) GetByOutletID(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	results, err := h.tableUseCase.GetByOutletID(c.Request.Context(), uint(outletID))
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Tables retrieved successfully", results)
}

func (h *TableHandler) GetAvailable(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	results, err := h.tableUseCase.GetAvailable(c.Request.Context(), uint(outletID))
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Available tables retrieved successfully", results)
}

func (h *TableHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid table ID", nil)
		return
	}

	status := c.Query("status")
	if status == "" {
		response.BadRequest(c, "status is required", nil)
		return
	}

	if err := h.tableUseCase.UpdateStatus(c.Request.Context(), uint(id), status); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Table status updated successfully", nil)
}

func (h *TableHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid table ID", nil)
		return
	}

	var req dto.UpdateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.tableUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Table updated successfully", result)
}

func (h *TableHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid table ID", nil)
		return
	}

	if err := h.tableUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
