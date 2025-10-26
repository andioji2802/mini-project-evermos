package repositories

import (
	"mini-project-evermos/internal/models"

	"gorm.io/gorm"
)

type AddressRepository interface {
	Create(address *models.Address) error
	FindByUserID(userID uint) ([]models.Address, error)
	FindByID(id uint) (*models.Address, error)
	Update(address *models.Address) error
	Delete(id uint) error
	SetPrimaryAddress(userID, addressID uint) error
}

type addressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{db}
}

func (r *addressRepository) Create(address *models.Address) error {
	return r.db.Create(address).Error
}

func (r *addressRepository) FindByUserID(userID uint) ([]models.Address, error) {
	var addresses []models.Address
	err := r.db.Where("user_id = ?", userID).Order("is_primary DESC, created_at DESC").Find(&addresses).Error
	return addresses, err
}

func (r *addressRepository) FindByID(id uint) (*models.Address, error) {
	var address models.Address
	err := r.db.First(&address, id).Error
	return &address, err
}

func (r *addressRepository) Update(address *models.Address) error {
	return r.db.Save(address).Error
}

func (r *addressRepository) Delete(id uint) error {
	return r.db.Delete(&models.Address{}, id).Error
}

func (r *addressRepository) SetPrimaryAddress(userID, addressID uint) error {
	// Reset all addresses to non-primary
	if err := r.db.Model(&models.Address{}).Where("user_id = ?", userID).Update("is_primary", false).Error; err != nil {
		return err
	}

	// Set the specified address as primary
	return r.db.Model(&models.Address{}).Where("id = ? AND user_id = ?", addressID, userID).Update("is_primary", true).Error
}
