package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type CategoryController struct {
	categoryService services.CategoryService
}

func NewCategoryController(categoryService services.CategoryService) *CategoryController {
	return &CategoryController{categoryService}
}

type CreateCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
}

type UpdateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CategoriesResponse struct {
	Categories []models.Category `json:"categories"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	TotalPages int               `json:"total_pages"`
}

func (c *CategoryController) GetCategories(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))
	search := ctx.Query("search", "")

	categories, total, err := c.categoryService.GetCategories(page, limit, search)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to get categories")
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	response := CategoriesResponse{
		Categories: categories,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Categories retrieved successfully", response)
}

func (c *CategoryController) GetCategory(ctx *fiber.Ctx) error {
	categoryID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid category ID")
	}

	category, err := c.categoryService.GetCategoryByID(uint(categoryID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "Category not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Category retrieved successfully", category)
}

func (c *CategoryController) CreateCategory(ctx *fiber.Ctx) error {
	var req CreateCategoryRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	category := &models.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := c.categoryService.CreateCategory(category); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusCreated, "Category created successfully", category)
}

func (c *CategoryController) UpdateCategory(ctx *fiber.Ctx) error {
	categoryID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid category ID")
	}

	var req UpdateCategoryRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updateData := &models.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := c.categoryService.UpdateCategory(uint(categoryID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Category updated successfully", nil)
}

func (c *CategoryController) DeleteCategory(ctx *fiber.Ctx) error {
	categoryID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid category ID")
	}

	if err := c.categoryService.DeleteCategory(uint(categoryID)); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Category deleted successfully", nil)
}
