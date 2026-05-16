package models

import "github.com/google/uuid"

type TableStatus string

const (
	TableAvailable TableStatus = "available"
	TableOccupied  TableStatus = "occupied"
	TableReserved  TableStatus = "reserved"
)

type Table struct {
	BaseModel
	Number   int         `gorm:"not null" json:"number"`
	Name     string      `gorm:"type:varchar(50)" json:"name"`
	Capacity int         `gorm:"default:4" json:"capacity"`
	Area     string      `gorm:"type:varchar(50);default:'main'" json:"area"`
	Status   TableStatus `gorm:"type:varchar(20);default:'available'" json:"status"`
	PosX     int         `gorm:"default:0" json:"pos_x"`
	PosY     int         `gorm:"default:0" json:"pos_y"`
	MergedTo *uuid.UUID  `gorm:"type:uuid" json:"merged_to,omitempty"`
	Orders   []Order     `gorm:"foreignKey:TableID" json:"orders,omitempty"`
}
