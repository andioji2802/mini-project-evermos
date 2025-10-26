package services

import (
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
)

type StoreService interface {
	GetStoreByUserID(userID uint) (*models.Store, error)
	UpdateStore(userID uint, updateData *models.Store) error
}

type storeService struct {
	storeRepo repositories.StoreRepository
}

func NewStoreService(storeRepo repositories.StoreRepository) StoreService {
	return &storeService{storeRepo}
}

func (s *storeService) GetStoreByUserID(userID uint) (*models.Store, error) {
	return s.storeRepo.FindByUserID(userID)
}

func (s *storeService) UpdateStore(userID uint, updateData *models.Store) error {
	store, err := s.storeRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	if updateData.Name != "" {
		store.Name = updateData.Name
	}
	if updateData.Description != "" {
		store.Description = updateData.Description
	}

	return s.storeRepo.Update(store)
}
