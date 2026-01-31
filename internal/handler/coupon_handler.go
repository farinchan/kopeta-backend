package handler

import (
	"strconv"

	"github.com/farinchan/kopeta-backend/internal/dto"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/response"
	"github.com/farinchan/kopeta-backend/pkg/validator"
	"github.com/gin-gonic/gin"
)

// CouponHandler handles coupon-related requests
type CouponHandler struct {
	couponUseCase usecase.CouponUseCase
	validator     *validator.Validator
}

func NewCouponHandler(couponUseCase usecase.CouponUseCase, validator *validator.Validator) *CouponHandler {
	return &CouponHandler{couponUseCase: couponUseCase, validator: validator}
}

func (h *CouponHandler) Create(c *gin.Context) {
	var req dto.CreateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.ValidationError(c, errs)
		return
	}

	result, err := h.couponUseCase.Create(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Created(c, "Coupon created successfully", result)
}

func (h *CouponHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid coupon ID", nil)
		return
	}

	result, err := h.couponUseCase.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, "Coupon retrieved successfully", result)
}

func (h *CouponHandler) GetByOutletID(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, total, err := h.couponUseCase.GetByOutletID(c.Request.Context(), uint(outletID), page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	meta := response.BuildMeta(page, limit, total)
	response.SuccessWithMeta(c, "Coupons retrieved successfully", results, meta)
}

func (h *CouponHandler) GetActive(c *gin.Context) {
	outletID, err := strconv.ParseUint(c.Query("outlet_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "outlet_id is required", nil)
		return
	}

	results, err := h.couponUseCase.GetActive(c.Request.Context(), uint(outletID))
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Active coupons retrieved successfully", results)
}

func (h *CouponHandler) Validate(c *gin.Context) {
	var req dto.ValidateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.couponUseCase.Validate(c.Request.Context(), &req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, "Coupon validation result", result)
}

func (h *CouponHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid coupon ID", nil)
		return
	}

	var req dto.UpdateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request", err.Error())
		return
	}

	result, err := h.couponUseCase.Update(c.Request.Context(), uint(id), &req)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.Success(c, "Coupon updated successfully", result)
}

func (h *CouponHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid coupon ID", nil)
		return
	}

	if err := h.couponUseCase.Delete(c.Request.Context(), uint(id)); err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}

	response.NoContent(c)
}
