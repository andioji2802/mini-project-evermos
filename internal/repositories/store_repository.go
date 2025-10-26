package repositories

import (
	"mini-project-evermos/internal/models"

	"gorm.io/gorm"
)

type StoreRepository interface {
	Create(store *models.Store) error
	FindByUserID(userID uint) (*models.Store, error)
	FindByID(id uint) (*models.Store, error)
	Update(store *models.Store) error
}

type storeRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) StoreRepository {
	return &storeRepository{db}
}

func (r *storeRepository) Create(store *models.Store) error {
	return r.db.Create(store).Error
}

func (r *storeRepository) FindByUserID(userID uint) (*models.Store, error) {
	var store models.Store
	err := r.db.Where("user_id = ?", userID).First(&store).Error
	return &store, err
}

func (r *storeRepository) FindByID(id uint) (*models.Store, error) {
	var store models.Store
	err := r.db.Preload("User").First(&store, id).Error
	return &store, err
}

func (r *storeRepository) Update(store *models.Store) error {
	return r.db.Save(store).Error
}