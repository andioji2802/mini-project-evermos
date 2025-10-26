package models

import (
	"time"
)

type Address struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	Label        string    `gorm:"size:50;not null" json:"label"`
	ReceiverName string    `gorm:"size:100;not null" json:"receiver_name"`
	Phone        string    `gorm:"size:20;not null" json:"phone"`
	ProvinceID   string    `gorm:"size:10;not null" json:"province_id"`
	ProvinceName string    `gorm:"size:100;not null" json:"province_name"`
	CityID       string    `gorm:"size:10;not null" json:"city_id"`
	CityName     string    `gorm:"size:100;not null" json:"city_name"`
	DistrictID   string    `gorm:"size:10" json:"district_id"`
	DistrictName string    `gorm:"size:100" json:"district_name"`
	PostalCode   string    `gorm:"size:10" json:"postal_code"`
	Address      string    `gorm:"type:text;not null" json:"address"`
	IsPrimary    bool      `gorm:"default:false" json:"is_primary"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
