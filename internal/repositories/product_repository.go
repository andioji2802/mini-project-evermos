package repositories

import (
	"mini-project-evermos/internal/models"

	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *models.Product) error
	FindAll(page, limit int, filters map[string]interface{}) ([]models.Product, int64, error)
	FindByID(id uint) (*models.Product, error)
	FindByStoreID(storeID uint, page, limit int, filters map[string]interface{}) ([]models.Product, int64, error)
	FindByUserID(userID uint, page, limit int) ([]models.Product, int64, error)
	Update(product *models.Product) error
	UpdateStock(productID uint, stock int) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindAll(page, limit int, filters map[string]interface{}) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Preload("Store").Preload("Category").Preload("User")

	// Apply filters
	if categoryID, ok := filters["category_id"]; ok {
		query = query.Where("category_id = ?", categoryID)
	}
	if storeID, ok := filters["store_id"]; ok {
		query = query.Where("store_id = ?", storeID)
	}
	if isActive, ok := filters["is_active"]; ok {
		query = query.Where("is_active = ?", isActive)
	}
	if search, ok := filters["search"]; ok {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+search.(string)+"%", "%"+search.(string)+"%")
	}
	if minPrice, ok := filters["min_price"]; ok {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice, ok := filters["max_price"]; ok {
		query = query.Where("price <= ?", maxPrice)
	}

	// Count total
	query.Count(&total)

	// Apply pagination
	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&products).Error

	return products, total, err
}

func (r *productRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Store").Preload("Category").Preload("User").First(&product, id).Error
	return &product, err
}

func (r *productRepository) FindByStoreID(storeID uint, page, limit int, filters map[string]interface{}) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Where("store_id = ?", storeID).Preload("Category")

	// Apply filters
	if categoryID, ok := filters["category_id"]; ok {
		query = query.Where("category_id = ?", categoryID)
	}
	if isActive, ok := filters["is_active"]; ok {
		query = query.Where("is_active = ?", isActive)
	}
	if search, ok := filters["search"]; ok {
		query = query.Where("name LIKE ?", "%"+search.(string)+"%")
	}

	query.Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&products).Error

	return products, total, err
}

func (r *productRepository) FindByUserID(userID uint, page, limit int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Where("user_id = ?", userID).Preload("Category").Preload("Store")
	query.Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&products).Error

	return products, total, err
}

func (r *productRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) UpdateStock(productID uint, stock int) error {
	return r.db.Model(&models.Product{}).Where("id = ?", productID).Update("stock", stock).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}
