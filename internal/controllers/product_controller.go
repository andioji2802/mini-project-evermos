package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ProductController struct {
	productService services.ProductService
	storeService   services.StoreService
}

func NewProductController(productService services.ProductService, storeService services.StoreService) *ProductController {
	return &ProductController{
		productService: productService,
		storeService:   storeService,
	}
}

type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"required,min=0"`
	Stock       int     `json:"stock" validate:"required,min=0"`
	Weight      float64 `json:"weight" validate:"required,min=0"`
	CategoryID  uint    `json:"category_id" validate:"required"`
	IsActive    bool    `json:"is_active"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"min=0"`
	Stock       int     `json:"stock" validate:"min=0"`
	Weight      float64 `json:"weight" validate:"min=0"`
	CategoryID  uint    `json:"category_id"`
	IsActive    bool    `json:"is_active"`
}

type ProductsResponse struct {
	Products   []models.Product `json:"products"`
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	Limit      int              `json:"limit"`
	TotalPages int              `json:"total_pages"`
}

func (c *ProductController) GetProducts(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))

	filters := make(map[string]interface{})

	// Add filters
	if categoryID := ctx.Query("category_id"); categoryID != "" {
		if id, err := strconv.ParseUint(categoryID, 10, 32); err == nil {
			filters["category_id"] = uint(id)
		}
	}

	if storeID := ctx.Query("store_id"); storeID != "" {
		if id, err := strconv.ParseUint(storeID, 10, 32); err == nil {
			filters["store_id"] = uint(id)
		}
	}

	if isActive := ctx.Query("is_active"); isActive != "" {
		filters["is_active"] = isActive == "true"
	}

	if search := ctx.Query("search"); search != "" {
		filters["search"] = search
	}

	if minPrice := ctx.Query("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filters["min_price"] = price
		}
	}

	if maxPrice := ctx.Query("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filters["max_price"] = price
		}
	}

	products, total, err := c.productService.GetProducts(page, limit, filters)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to get products")
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	response := ProductsResponse{
		Products:   products,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Products retrieved successfully", response)
}

func (c *ProductController) GetProduct(ctx *fiber.Ctx) error {
	productID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid product ID")
	}

	product, err := c.productService.GetProductByID(uint(productID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "Product not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Product retrieved successfully", product)
}

func (c *ProductController) GetMyProducts(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))

	products, total, err := c.productService.GetUserProducts(uint(userID), page, limit)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to get products")
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	response := ProductsResponse{
		Products:   products,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Products retrieved successfully", response)
}

func (c *ProductController) CreateProduct(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	// Get user's store
	store, err := c.storeService.GetStoreByUserID(uint(userID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Store not found")
	}

	var req CreateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Weight:      req.Weight,
		CategoryID:  req.CategoryID,
		IsActive:    req.IsActive,
	}

	if err := c.productService.CreateProduct(uint(userID), store.ID, product); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusCreated, "Product created successfully", product)
}

func (c *ProductController) UpdateProduct(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	productID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid product ID")
	}

	var req UpdateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	updateData := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Weight:      req.Weight,
		CategoryID:  req.CategoryID,
		IsActive:    req.IsActive,
	}

	if err := c.productService.UpdateProduct(uint(userID), uint(productID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Product updated successfully", nil)
}

func (c *ProductController) DeleteProduct(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	productID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid product ID")
	}

	if err := c.productService.DeleteProduct(uint(userID), uint(productID)); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Product deleted successfully", nil)
}

// Upload product image
func (c *ProductController) UploadProductImage(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	productID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid product ID")
	}

	// Get the file from form data
	file, err := ctx.FormFile("image")
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Image file is required")
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "File size too large. Maximum 5MB allowed")
	}

	// Validate file type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
	}

	if !allowedTypes[file.Header["Content-Type"][0]] {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid file type. Only JPEG, JPG, PNG, GIF are allowed")
	}

	// Create uploads directory if not exists
	uploadsDir := "./uploads/products"

	// Generate unique filename
	filename := "product_" + ctx.Params("id") + "_" + file.Filename

	// Save file
	if err := ctx.SaveFile(file, uploadsDir+"/"+filename); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to save image")
	}

	// Update product with image URL
	imageURL := "/uploads/products/" + filename
	updateData := &models.Product{
		ImageURL: imageURL,
	}

	if err := c.productService.UpdateProduct(uint(userID), uint(productID), updateData); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Product image uploaded successfully", fiber.Map{
		"image_url": imageURL,
	})
}
