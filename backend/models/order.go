package models

import "github.com/google/uuid"

type OrderType string
type OrderStatus string

const (
	OrderTypeDineIn   OrderType = "dine_in"
	OrderTypeTakeAway OrderType = "take_away"
	OrderTypeDelivery OrderType = "delivery"

	OrderStatusPending  OrderStatus = "pending"
	OrderStatusCooking  OrderStatus = "cooking"
	OrderStatusReady    OrderStatus = "ready"
	OrderStatusServed   OrderStatus = "served"
	OrderStatusComplete OrderStatus = "completed"
	OrderStatusCanceled OrderStatus = "canceled"
	OrderStatusHold     OrderStatus = "hold"
)

type Order struct {
	BaseModel
	OrderNumber   string      `gorm:"type:varchar(50);uniqueIndex;not null" json:"order_number"`
	TableID       *uuid.UUID  `gorm:"type:uuid" json:"table_id,omitempty"`
	CustomerID    *uuid.UUID  `gorm:"type:uuid" json:"customer_id,omitempty"`
	UserID        uuid.UUID   `gorm:"type:uuid;not null" json:"user_id"`
	OrderType     OrderType   `gorm:"type:varchar(20);not null" json:"order_type"`
	Status        OrderStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Subtotal      float64     `gorm:"type:decimal(12,2);default:0" json:"subtotal"`
	DiscountType  string      `gorm:"type:varchar(20)" json:"discount_type"`
	DiscountValue float64     `gorm:"type:decimal(12,2);default:0" json:"discount_value"`
	DiscountTotal float64     `gorm:"type:decimal(12,2);default:0" json:"discount_total"`
	TaxPercent    float64     `gorm:"type:decimal(5,2);default:0" json:"tax_percent"`
	TaxTotal      float64     `gorm:"type:decimal(12,2);default:0" json:"tax_total"`
	ServicePercent float64    `gorm:"type:decimal(5,2);default:0" json:"service_percent"`
	ServiceTotal  float64     `gorm:"type:decimal(12,2);default:0" json:"service_total"`
	GrandTotal    float64     `gorm:"type:decimal(12,2);default:0" json:"grand_total"`
	Notes         string      `gorm:"type:text" json:"notes"`
	Table         *Table      `gorm:"foreignKey:TableID" json:"table,omitempty"`
	Customer      *Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	User          User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Items         []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Payments      []Payment   `gorm:"foreignKey:OrderID" json:"payments,omitempty"`
}

type OrderItem struct {
	BaseModel
	OrderID    uuid.UUID   `gorm:"type:uuid;not null" json:"order_id"`
	MenuID     uuid.UUID   `gorm:"type:uuid;not null" json:"menu_id"`
	MenuName   string      `gorm:"type:varchar(150)" json:"menu_name"`
	Quantity   int         `gorm:"not null;default:1" json:"quantity"`
	Price      float64     `gorm:"type:decimal(12,2);not null" json:"price"`
	Variants   string      `gorm:"type:text" json:"variants"`
	Notes      string      `gorm:"type:text" json:"notes"`
	Status     OrderStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Total      float64     `gorm:"type:decimal(12,2)" json:"total"`
	Menu       Menu        `gorm:"foreignKey:MenuID" json:"menu,omitempty"`
}
