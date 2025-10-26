package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type AddressController struct {
	addressService services.AddressService
}

func NewAddressController(addressService services.AddressService) *AddressController {
	return &AddressController{addressService}
}

type CreateAddressRequest struct {
	Label        string `json:"label" validate:"required"`
	ReceiverName string `json:"receiver_name" validate:"required"`
	Phone        string `json:"phone" validate:"required"`
	ProvinceID   string `json:"province_id" validate:"required"`
	ProvinceName string `json:"province_name" validate:"required"`
	CityID       string `json:"city_id" validate:"required"`
	CityName     string `json:"city_name" validate:"required"`
	DistrictID   string `json:"district_id"`
	DistrictName string `json:"district_name"`
	PostalCode   string `json:"postal_code"`
	Address      string `json:"address" validate:"required"`
	IsPrimary    bool   `json:"is_primary"`
}

type UpdateAddressRequest struct {
	Label        string `json:"label"`
	ReceiverName string `json:"receiver_name"`
	Phone        string `json:"phone"`
	ProvinceID   string `json:"province_id"`
	ProvinceName string `json:"province_name"`
	CityID       string `json:"city_id"`
	CityName     string `json:"city_name"`
	DistrictID   string `json:"district_id"`
	DistrictName string `json:"district_name"`
	PostalCode   string `json:"postal_code"`
	Address      string `json:"address"`
}

func (c *AddressController) GetAddresses(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	addresses, err := c.addressService.GetUserAddresses(uint(userID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to get addresses")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Addresses retrieved successfully", addresses)
}

func (c *AddressController) GetAddress(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	addressID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid address ID")
	}

	address, err := c.addressService.GetAddressByID(uint(userID), uint(addressID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "Address not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Address retrieved successfully", address)
}

func (c *AddressController) CreateAddress(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	var req CreateAddressRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	address := &models.Address{
		Label:        req.Label,
		ReceiverName: req.ReceiverName,
		Phone:        req.Phone,
		ProvinceID:   req.ProvinceID,
		ProvinceName: req.ProvinceName,
		CityID:       req.CityID,
		CityName:     req.CityName,
		DistrictID:   req.DistrictID,
		DistrictName: req.DistrictName,
		PostalCode:   req.PostalCode,
		Address:      req.Address,
		IsPrimary:    req.IsPrimary,
	}

	if err := c.addressService.CreateAddress(uint(userID), address); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusCreated, "Address created successfully", address)
}

func (c *AddressController) UpdateAddress(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	addressID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid address ID")
	}

	var req UpdateAddressRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updateData := &models.Address{
		Label:        req.Label,
		ReceiverName: req.ReceiverName,
		Phone:        req.Phone,
		ProvinceID:   req.ProvinceID,
		ProvinceName: req.ProvinceName,
		CityID:       req.CityID,
		CityName:     req.CityName,
		DistrictID:   req.DistrictID,
		DistrictName: req.DistrictName,
		PostalCode:   req.PostalCode,
		Address:      req.Address,
	}

	if err := c.addressService.UpdateAddress(uint(userID), uint(addressID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Address updated successfully", nil)
}

func (c *AddressController) DeleteAddress(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	addressID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid address ID")
	}

	if err := c.addressService.DeleteAddress(uint(userID), uint(addressID)); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Address deleted successfully", nil)
}

func (c *AddressController) SetPrimaryAddress(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	addressID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid address ID")
	}

	if err := c.addressService.SetPrimaryAddress(uint(userID), uint(addressID)); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Primary address set successfully", nil)
}
