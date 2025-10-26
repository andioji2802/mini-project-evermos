package repositories

import (
	"mini-project-evermos/internal/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *models.Transaction) error
	FindByUserID(userID uint, page, limit int) ([]models.Transaction, int64, error)
	FindByID(id uint) (*models.Transaction, error)
	FindByInvoiceNumber(invoiceNumber string) (*models.Transaction, error)
	Update(transaction *models.Transaction) error
	CreateTransactionItem(item *models.TransactionItem) error
	CreateProductLog(log *models.ProductLog) error
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db}
}

func (r *transactionRepository) Create(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepository) FindByUserID(userID uint, page, limit int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	query := r.db.Model(&models.Transaction{}).Where("user_id = ?", userID).Preload("Address").Preload("TransactionItems.Product")
	query.Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&transactions).Error

	return transactions, total, err
}

func (r *transactionRepository) FindByID(id uint) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Preload("Address").Preload("TransactionItems.Product").Preload("User").First(&transaction, id).Error
	return &transaction, err
}

func (r *transactionRepository) FindByInvoiceNumber(invoiceNumber string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Where("invoice_number = ?", invoiceNumber).First(&transaction).Error
	return &transaction, err
}

func (r *transactionRepository) Update(transaction *models.Transaction) error {
	return r.db.Save(transaction).Error
}

func (r *transactionRepository) CreateTransactionItem(item *models.TransactionItem) error {
	return r.db.Create(item).Error
}

func (r *transactionRepository) CreateProductLog(log *models.ProductLog) error {
	return r.db.Create(log).Error
}
