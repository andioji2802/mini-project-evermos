package services

import (
	"errors"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
)

type AddressService interface {
	GetUserAddresses(userID uint) ([]models.Address, error)
	GetAddressByID(userID, addressID uint) (*models.Address, error)
	CreateAddress(userID uint, address *models.Address) error
	UpdateAddress(userID, addressID uint, updateData *models.Address) error
	DeleteAddress(userID, addressID uint) error
	SetPrimaryAddress(userID, addressID uint) error
}

type addressService struct {
	addressRepo repositories.AddressRepository
}

func NewAddressService(addressRepo repositories.AddressRepository) AddressService {
	return &addressService{addressRepo}
}

func (s *addressService) GetUserAddresses(userID uint) ([]models.Address, error) {
	return s.addressRepo.FindByUserID(userID)
}

func (s *addressService) GetAddressByID(userID, addressID uint) (*models.Address, error) {
	address, err := s.addressRepo.FindByID(addressID)
	if err != nil {
		return nil, err
	}

	// Check if address belongs to user
	if address.UserID != userID {
		return nil, errors.New("address not found")
	}

	return address, nil
}

func (s *addressService) CreateAddress(userID uint, address *models.Address) error {
	address.UserID = userID

	// If this is the first address, set as primary
	addresses, err := s.addressRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	if len(addresses) == 0 {
		address.IsPrimary = true
	}

	return s.addressRepo.Create(address)
}

func (s *addressService) UpdateAddress(userID, addressID uint, updateData *models.Address) error {
	address, err := s.GetAddressByID(userID, addressID)
	if err != nil {
		return err
	}

	// Update fields
	if updateData.Label != "" {
		address.Label = updateData.Label
	}
	if updateData.ReceiverName != "" {
		address.ReceiverName = updateData.ReceiverName
	}
	if updateData.Phone != "" {
		address.Phone = updateData.Phone
	}
	if updateData.ProvinceID != "" {
		address.ProvinceID = updateData.ProvinceID
		address.ProvinceName = updateData.ProvinceName
	}
	if updateData.CityID != "" {
		address.CityID = updateData.CityID
		address.CityName = updateData.CityName
	}
	if updateData.DistrictID != "" {
		address.DistrictID = updateData.DistrictID
		address.DistrictName = updateData.DistrictName
	}
	if updateData.PostalCode != "" {
		address.PostalCode = updateData.PostalCode
	}
	if updateData.Address != "" {
		address.Address = updateData.Address
	}

	return s.addressRepo.Update(address)
}

func (s *addressService) DeleteAddress(userID, addressID uint) error {
	// Verify address belongs to user
	_, err := s.GetAddressByID(userID, addressID)
	if err != nil {
		return err
	}

	return s.addressRepo.Delete(addressID)
}

func (s *addressService) SetPrimaryAddress(userID, addressID uint) error {
	// Verify address belongs to user
	_, err := s.GetAddressByID(userID, addressID)
	if err != nil {
		return err
	}

	return s.addressRepo.SetPrimaryAddress(userID, addressID)
}
