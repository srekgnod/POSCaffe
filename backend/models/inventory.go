package models

import "github.com/google/uuid"

type Supplier struct {
	BaseModel
	Name    string `gorm:"type:varchar(100);not null" json:"name"`
	Phone   string `gorm:"type:varchar(20)" json:"phone"`
	Email   string `gorm:"type:varchar(100)" json:"email"`
	Address string `gorm:"type:text" json:"address"`
}

type Inventory struct {
	BaseModel
	Name         string    `gorm:"type:varchar(150);not null" json:"name"`
	SKU          string    `gorm:"type:varchar(50);uniqueIndex" json:"sku"`
	Unit         string    `gorm:"type:varchar(20)" json:"unit"`
	Stock        float64   `gorm:"type:decimal(12,2);default:0" json:"stock"`
	MinStock     float64   `gorm:"type:decimal(12,2);default:0" json:"min_stock"`
	CostPrice    float64   `gorm:"type:decimal(12,2);default:0" json:"cost_price"`
	SupplierID   *uuid.UUID `gorm:"type:uuid" json:"supplier_id,omitempty"`
	Supplier     *Supplier  `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
}

type Recipe struct {
	BaseModel
	MenuID      uuid.UUID `gorm:"type:uuid;not null" json:"menu_id"`
	InventoryID uuid.UUID `gorm:"type:uuid;not null" json:"inventory_id"`
	Quantity    float64   `gorm:"type:decimal(12,4);not null" json:"quantity"`
	Menu        Menu      `gorm:"foreignKey:MenuID" json:"menu,omitempty"`
	Inventory   Inventory `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
}

type StockMovement struct {
	BaseModel
	InventoryID uuid.UUID `gorm:"type:uuid;not null" json:"inventory_id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	Type        string    `gorm:"type:varchar(20);not null" json:"type"`
	Quantity    float64   `gorm:"type:decimal(12,2);not null" json:"quantity"`
	Notes       string    `gorm:"type:text" json:"notes"`
	Reference   string    `gorm:"type:varchar(100)" json:"reference"`
	Inventory   Inventory `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
	User        User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
