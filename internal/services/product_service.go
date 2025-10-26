package services

import (
	"errors"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
)

type ProductService interface {
	GetProducts(page, limit int, filters map[string]interface{}) ([]models.Product, int64, error)
	GetProductByID(id uint) (*models.Product, error)
	GetUserProducts(userID uint, page, limit int) ([]models.Product, int64, error)
	GetStoreProducts(storeID, userID uint, page, limit int, filters map[string]interface{}) ([]models.Product, int64, error)
	CreateProduct(userID, storeID uint, product *models.Product) error
	UpdateProduct(userID, productID uint, updateData *models.Product) error
	DeleteProduct(userID, productID uint) error
	UpdateProductStock(userID, productID uint, stock int) error
}

type productService struct {
	productRepo repositories.ProductRepository
	storeRepo   repositories.StoreRepository
}

func NewProductService(productRepo repositories.ProductRepository, storeRepo repositories.StoreRepository) ProductService {
	return &productService{
		productRepo: productRepo,
		storeRepo:   storeRepo,
	}
}

func (s *productService) GetProducts(page, limit int, filters map[string]interface{}) ([]models.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return s.productRepo.FindAll(page, limit, filters)
}

func (s *productService) GetProductByID(id uint) (*models.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) GetUserProducts(userID uint, page, limit int) ([]models.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return s.productRepo.FindByUserID(userID, page, limit)
}

func (s *productService) GetStoreProducts(storeID, userID uint, page, limit int, filters map[string]interface{}) ([]models.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	// Verify store belongs to user
	store, err := s.storeRepo.FindByID(storeID)
	if err != nil {
		return nil, 0, errors.New("store not found")
	}

	if store.UserID != userID {
		return nil, 0, errors.New("access denied")
	}

	return s.productRepo.FindByStoreID(storeID, page, limit, filters)
}

func (s *productService) CreateProduct(userID, storeID uint, product *models.Product) error {
	// Verify store belongs to user
	store, err := s.storeRepo.FindByID(storeID)
	if err != nil {
		return errors.New("store not found")
	}

	if store.UserID != userID {
		return errors.New("access denied")
	}

	product.StoreID = storeID
	product.UserID = userID

	return s.productRepo.Create(product)
}

func (s *productService) UpdateProduct(userID, productID uint, updateData *models.Product) error {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	// Verify product belongs to user
	if product.UserID != userID {
		return errors.New("access denied")
	}

	// Update fields
	if updateData.Name != "" {
		product.Name = updateData.Name
	}
	if updateData.Description != "" {
		product.Description = updateData.Description
	}
	if updateData.Price > 0 {
		product.Price = updateData.Price
	}
	if updateData.Stock >= 0 {
		product.Stock = updateData.Stock
	}
	if updateData.Weight > 0 {
		product.Weight = updateData.Weight
	}
	if updateData.ImageURL != "" {
		product.ImageURL = updateData.ImageURL
	}
	if updateData.CategoryID > 0 {
		product.CategoryID = updateData.CategoryID
	}

	// Handle is_active update
	product.IsActive = updateData.IsActive

	return s.productRepo.Update(product)
}

func (s *productService) DeleteProduct(userID, productID uint) error {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	// Verify product belongs to user
	if product.UserID != userID {
		return errors.New("access denied")
	}

	return s.productRepo.Delete(productID)
}

func (s *productService) UpdateProductStock(userID, productID uint, stock int) error {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	// Verify product belongs to user
	if product.UserID != userID {
		return errors.New("access denied")
	}

	return s.productRepo.UpdateStock(productID, stock)
}
