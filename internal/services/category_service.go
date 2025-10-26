package services

import (
	"errors"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
)

type CategoryService interface {
	GetCategories(page, limit int, search string) ([]models.Category, int64, error)
	GetCategoryByID(id uint) (*models.Category, error)
	CreateCategory(category *models.Category) error
	UpdateCategory(id uint, updateData *models.Category) error
	DeleteCategory(id uint) error
}

type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo}
}

func (s *categoryService) GetCategories(page, limit int, search string) ([]models.Category, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return s.categoryRepo.FindAll(page, limit, search)
}

func (s *categoryService) GetCategoryByID(id uint) (*models.Category, error) {
	return s.categoryRepo.FindByID(id)
}

func (s *categoryService) CreateCategory(category *models.Category) error {
	// Check if category name already exists
	existing, _ := s.categoryRepo.FindByName(category.Name)
	if existing != nil {
		return errors.New("category name already exists")
	}

	return s.categoryRepo.Create(category)
}

func (s *categoryService) UpdateCategory(id uint, updateData *models.Category) error {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return err
	}

	// Check if new name conflicts with existing category
	if updateData.Name != "" && updateData.Name != category.Name {
		existing, _ := s.categoryRepo.FindByName(updateData.Name)
		if existing != nil {
			return errors.New("category name already exists")
		}
		category.Name = updateData.Name
	}

	if updateData.Description != "" {
		category.Description = updateData.Description
	}

	return s.categoryRepo.Update(category)
}

func (s *categoryService) DeleteCategory(id uint) error {
	return s.categoryRepo.Delete(id)
}
