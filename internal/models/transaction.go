package models

import (
	"time"
)

type Transaction struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"not null" json:"user_id"`
	AddressID       uint      `gorm:"not null" json:"address_id"`
	InvoiceNumber   string    `gorm:"size:100;uniqueIndex;not null" json:"invoice_number"`
	TotalAmount     float64   `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	ShippingCost    float64   `gorm:"type:decimal(10,2);not null" json:"shipping_cost"`
	GrandTotal      float64   `gorm:"type:decimal(10,2);not null" json:"grand_total"`
	Status          string    `gorm:"size:20;default:pending" json:"status"` // pending, paid, shipped, completed, cancelled
	ShippingService string    `gorm:"size:50" json:"shipping_service"`
	TrackingNumber  string    `gorm:"size:100" json:"tracking_number"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Relations (gunakan pointer)
	User             *User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Address          *Address          `gorm:"foreignKey:AddressID" json:"address,omitempty"`
	TransactionItems []TransactionItem `gorm:"foreignKey:TransactionID" json:"items,omitempty"`
}

type TransactionItem struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TransactionID uint      `gorm:"not null" json:"transaction_id"`
	ProductID     uint      `gorm:"not null" json:"product_id"`
	Quantity      int       `gorm:"not null" json:"quantity"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	TotalPrice    float64   `gorm:"type:decimal(10,2);not null" json:"total_price"`
	CreatedAt     time.Time `json:"created_at"`

	// Relations
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	Product     *Product     `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}
