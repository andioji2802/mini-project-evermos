package services

import (
	"errors"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	GetProfile(userID uint) (*models.User, error)
	UpdateProfile(userID uint, updateData *models.User) error
	ChangePassword(userID uint, oldPassword, newPassword string) error
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo}
}

func (s *userService) GetProfile(userID uint) (*models.User, error) {
	return s.userRepo.FindByID(userID)
}

func (s *userService) UpdateProfile(userID uint, updateData *models.User) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	// Check if email is being changed and if it already exists
	if updateData.Email != "" && updateData.Email != user.Email {
		emailExists, err := s.userRepo.EmailExists(updateData.Email)
		if err != nil {
			return err
		}
		if emailExists {
			return errors.New("email already exists")
		}
		user.Email = updateData.Email
	}

	// Check if phone is being changed and if it already exists
	if updateData.Phone != "" && updateData.Phone != user.Phone {
		phoneExists, err := s.userRepo.PhoneExists(updateData.Phone)
		if err != nil {
			return err
		}
		if phoneExists {
			return errors.New("phone number already exists")
		}
		user.Phone = updateData.Phone
	}

	if updateData.Name != "" {
		user.Name = updateData.Name
	}

	return s.userRepo.Update(user)
}

func (s *userService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword))
	if err != nil {
		return errors.New("current password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	return s.userRepo.Update(user)
}