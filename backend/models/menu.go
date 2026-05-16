package models

import "github.com/google/uuid"

type Menu struct {
	BaseModel
	CategoryID  uuid.UUID     `gorm:"type:uuid;not null" json:"category_id"`
	Name        string        `gorm:"type:varchar(150);not null" json:"name"`
	Description string        `gorm:"type:text" json:"description"`
	Price       float64       `gorm:"type:decimal(12,2);not null" json:"price"`
	Image       string        `gorm:"type:varchar(255)" json:"image"`
	Stock       int           `gorm:"default:0" json:"stock"`
	IsAvailable bool          `gorm:"default:true" json:"is_available"`
	IsActive    bool          `gorm:"default:true" json:"is_active"`
	SortOrder   int           `gorm:"default:0" json:"sort_order"`
	Category    Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Variants    []MenuVariant `gorm:"foreignKey:MenuID" json:"variants,omitempty"`
}

type MenuVariant struct {
	BaseModel
	MenuID     uuid.UUID `gorm:"type:uuid;not null" json:"menu_id"`
	GroupName  string    `gorm:"type:varchar(50);not null" json:"group_name"`
	Name       string    `gorm:"type:varchar(100);not null" json:"name"`
	PriceAdd   float64   `gorm:"type:decimal(12,2);default:0" json:"price_add"`
	IsDefault  bool      `gorm:"default:false" json:"is_default"`
	IsActive   bool      `gorm:"default:true" json:"is_active"`
}
