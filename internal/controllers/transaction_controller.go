package controllers

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/services"
	"mini-project-evermos/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TransactionController struct {
	transactionService services.TransactionService
}

func NewTransactionController(transactionService services.TransactionService) *TransactionController {
	return &TransactionController{transactionService}
}

type CreateTransactionRequest struct {
	AddressID       uint                     `json:"address_id" validate:"required"`
	ShippingCost    float64                  `json:"shipping_cost" validate:"required,min=0"`
	ShippingService string                   `json:"shipping_service" validate:"required"`
	Items           []TransactionItemRequest `json:"items" validate:"required,min=1"`
}

type TransactionItemRequest struct {
	ProductID uint `json:"product_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required,min=1"`
}

type TransactionsResponse struct {
	Transactions []models.Transaction `json:"transactions"`
	Total        int64                `json:"total"`
	Page         int                  `json:"page"`
	Limit        int                  `json:"limit"`
	TotalPages   int                  `json:"total_pages"`
}

func (c *TransactionController) GetTransactions(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "10"))

	transactions, total, err := c.transactionService.GetUserTransactions(uint(userID), page, limit)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusInternalServerError, "Failed to get transactions")
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	response := TransactionsResponse{
		Transactions: transactions,
		Total:        total,
		Page:         page,
		Limit:        limit,
		TotalPages:   totalPages,
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Transactions retrieved successfully", response)
}

func (c *TransactionController) GetTransaction(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	transactionID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid transaction ID")
	}

	transaction, err := c.transactionService.GetTransactionByID(uint(userID), uint(transactionID))
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusNotFound, "Transaction not found")
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Transaction retrieved successfully", transaction)
}

func (c *TransactionController) CreateTransaction(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	var req CreateTransactionRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := utils.ValidateStruct(req); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	// Convert items to models
	items := make([]models.TransactionItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = models.TransactionItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	transaction := &models.Transaction{
		AddressID:       req.AddressID,
		ShippingCost:    req.ShippingCost,
		ShippingService: req.ShippingService,
	}

	if err := c.transactionService.CreateTransaction(uint(userID), transaction, items); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusCreated, "Transaction created successfully", transaction)
}

func (c *TransactionController) CancelTransaction(ctx *fiber.Ctx) error {
	userID, err := strconv.ParseUint(ctx.Locals("userID").(string), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusUnauthorized, "Invalid user ID")
	}

	transactionID, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, "Invalid transaction ID")
	}

	if err := c.transactionService.CancelTransaction(uint(userID), uint(transactionID)); err != nil {
		return utils.ErrorResponse(ctx, fiber.StatusBadRequest, err.Error())
	}

	return utils.SuccessResponse(ctx, fiber.StatusOK, "Transaction cancelled successfully", nil)
}
