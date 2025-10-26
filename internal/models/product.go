package models

import (
	"time"
)

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	StoreID     uint      `gorm:"not null" json:"store_id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	CategoryID  uint      `gorm:"not null" json:"category_id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock       int       `gorm:"not null" json:"stock"`
	Weight      float64   `gorm:"type:decimal(10,2);not null" json:"weight"`
	ImageURL    string    `gorm:"type:text" json:"image_url"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relations (gunakan pointer)
	Store    *Store    `gorm:"foreignKey:StoreID" json:"store,omitempty"`
	User     *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

type ProductLog struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProductID     uint      `gorm:"not null" json:"product_id"`
	TransactionID uint      `gorm:"not null" json:"transaction_id"`
	ProductName   string    `gorm:"size:255;not null" json:"product_name"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Quantity      int       `gorm:"not null" json:"quantity"`
	CreatedAt     time.Time `json:"created_at"`

	// Relations
	Product     *Product     `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
}
