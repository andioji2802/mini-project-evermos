package services

import (
	"errors"
	"mini-project-evermos/internal/models"
	"mini-project-evermos/internal/repositories"
	"mini-project-evermos/internal/utils"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(user *models.User) error
	Login(email, password string) (string, *models.User, error)
	GenerateToken(user *models.User) (string, error)
}

type authService struct {
	userRepo  repositories.UserRepository
	storeRepo repositories.StoreRepository
	config    *utils.Config
}

func NewAuthService(userRepo repositories.UserRepository, storeRepo repositories.StoreRepository, config *utils.Config) AuthService {
	return &authService{
		userRepo:  userRepo,
		storeRepo: storeRepo,
		config:    config,
	}
}

func (s *authService) Register(user *models.User) error {
	// Check if email already exists
	emailExists, err := s.userRepo.EmailExists(user.Email)
	if err != nil {
		return err
	}
	if emailExists {
		return errors.New("email already exists")
	}

	// Check if phone already exists
	phoneExists, err := s.userRepo.PhoneExists(user.Phone)
	if err != nil {
		return err
	}
	if phoneExists {
		return errors.New("phone number already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	// Create user
	err = s.userRepo.Create(user)
	if err != nil {
		return err
	}

	// Create store for user
	store := &models.Store{
		UserID:      user.ID,
		Name:        "Toko " + user.Name,
		Description: "Toko milik " + user.Name,
	}
	err = s.storeRepo.Create(store)
	if err != nil {
		return err
	}

	return nil
}

func (s *authService) Login(email, password string) (string, *models.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	token, err := s.GenerateToken(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *authService) GenerateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"email":    user.Email,
		"is_admin": user.IsAdmin,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}
