package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type StoreController struct {
	storeService services.StoreService
}

func NewStoreController(storeService services.StoreService) *StoreController {
	return &StoreController{storeService}
}

type UpdateStoreRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (c *StoreController) GetMyStore(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	store, err := c.storeService.GetStoreByUserID(uint(userID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "Store not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Store retrieved successfully", store)
}

func (c *StoreController) UpdateMyStore(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	var req UpdateStoreRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updateData := &models.Store{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := c.storeService.UpdateStore(uint(userID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Store updated successfully", nil)
}
