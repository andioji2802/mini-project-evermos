package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(userService services.UserService) *UserController {
	return &UserController{userService}
}

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

func (c *UserController) GetProfile(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	user, err := c.userService.GetProfile(uint(userID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "User not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Profile retrieved successfully", user)
}

func (c *UserController) UpdateProfile(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	var req UpdateProfileRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updateData := &models.User{
		Name:  req.Name,
		Email: req.Email,
		Phone: req.Phone,
	}

	if err := c.userService.UpdateProfile(uint(userID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Profile updated successfully", nil)
}

func (c *UserController) ChangePassword(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	var req ChangePasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	if err := c.userService.ChangePassword(uint(userID), req.OldPassword, req.NewPassword); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Password changed successfully", nil)
}