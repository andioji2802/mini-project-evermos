package database

import (
	"mini-project-evermos/internal/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Store{},
		&models.Address{},
		&models.Category{},
		&models.Product{},
		&models.ProductLog{},
		&models.Transaction{},
		&models.TransactionItem{},
	)
}