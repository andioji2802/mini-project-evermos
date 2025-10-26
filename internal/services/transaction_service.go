package services

import (
	"errors"
	"fmt"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
	"time"
)

type TransactionService interface {
	GetUserTransactions(userID uint, page, limit int) ([]models.Transaction, int64, error)
	GetTransactionByID(userID, transactionID uint) (*models.Transaction, error)
	CreateTransaction(userID uint, transaction *models.Transaction, items []models.TransactionItem) error
	CancelTransaction(userID, transactionID uint) error
	UpdateTransactionStatus(transactionID uint, status string) error
}

type transactionService struct {
	transactionRepo repositories.TransactionRepository
	productRepo     repositories.ProductRepository
	addressRepo     repositories.AddressRepository
}

func NewTransactionService(transactionRepo repositories.TransactionRepository, productRepo repositories.ProductRepository, addressRepo repositories.AddressRepository) TransactionService {
	return &transactionService{
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
		addressRepo:     addressRepo,
	}
}

func (s *transactionService) GetUserTransactions(userID uint, page, limit int) ([]models.Transaction, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return s.transactionRepo.FindByUserID(userID, page, limit)
}

func (s *transactionService) GetTransactionByID(userID, transactionID uint) (*models.Transaction, error) {
	transaction, err := s.transactionRepo.FindByID(transactionID)
	if err != nil {
		return nil, errors.New("transaction not found")
	}

	// Verify transaction belongs to user
	if transaction.UserID != userID {
		return nil, errors.New("access denied")
	}

	return transaction, nil
}

func (s *transactionService) CreateTransaction(userID uint, transaction *models.Transaction, items []models.TransactionItem) error {
	// Verify address belongs to user
	address, err := s.addressRepo.FindByID(transaction.AddressID)
	if err != nil || address.UserID != userID {
		return errors.New("invalid address")
	}

	// Generate invoice number
	transaction.InvoiceNumber = generateInvoiceNumber()
	transaction.UserID = userID
	transaction.Status = "pending"

	// Calculate totals
	var totalAmount float64
	for i, item := range items {
		// Get product details
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return fmt.Errorf("product not found: %d", item.ProductID)
		}

		// Check stock
		if product.Stock < item.Quantity {
			return fmt.Errorf("insufficient stock for product: %s", product.Name)
		}

		// Set price from product
		items[i].Price = product.Price
		items[i].TotalPrice = product.Price * float64(item.Quantity)
		totalAmount += items[i].TotalPrice

		// Update product stock
		newStock := product.Stock - item.Quantity
		if err := s.productRepo.UpdateStock(item.ProductID, newStock); err != nil {
			return err
		}

		// Create product log
		productLog := &models.ProductLog{
			ProductID:     item.ProductID,
			TransactionID: transaction.ID,
			ProductName:   product.Name,
			Price:         product.Price,
			Quantity:      item.Quantity,
			CreatedAt:     time.Now(),
		}
		if err := s.transactionRepo.CreateProductLog(productLog); err != nil {
			return err
		}
	}

	transaction.TotalAmount = totalAmount
	transaction.GrandTotal = totalAmount + transaction.ShippingCost

	// Create transaction
	if err := s.transactionRepo.Create(transaction); err != nil {
		return err
	}

	// Create transaction items
	for i := range items {
		items[i].TransactionID = transaction.ID
		if err := s.transactionRepo.CreateTransactionItem(&items[i]); err != nil {
			return err
		}
	}

	return nil
}

func (s *transactionService) CancelTransaction(userID, transactionID uint) error {
	transaction, err := s.GetTransactionByID(userID, transactionID)
	if err != nil {
		return err
	}

	// Only pending transactions can be cancelled
	if transaction.Status != "pending" {
		return errors.New("only pending transactions can be cancelled")
	}

	transaction.Status = "cancelled"

	// Restore product stock
	items := transaction.TransactionItems
	for _, item := range items {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err == nil {
			newStock := product.Stock + item.Quantity
			s.productRepo.UpdateStock(item.ProductID, newStock)
		}
	}

	return s.transactionRepo.Update(transaction)
}

func (s *transactionService) UpdateTransactionStatus(transactionID uint, status string) error {
	transaction, err := s.transactionRepo.FindByID(transactionID)
	if err != nil {
		return err
	}

	transaction.Status = status
	return s.transactionRepo.Update(transaction)
}

func generateInvoiceNumber() string {
	return fmt.Sprintf("INV-%d-%06d", time.Now().Unix(), time.Now().Nanosecond()%1000000)
}
