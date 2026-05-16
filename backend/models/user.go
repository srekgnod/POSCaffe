package models

import "github.com/google/uuid"

type User struct {
	BaseModel
	Name     string    `gorm:"type:varchar(100);not null" json:"name"`
	Email    string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password string    `gorm:"type:varchar(255);not null" json:"-"`
	Phone    string    `gorm:"type:varchar(20)" json:"phone"`
	Avatar   string    `gorm:"type:varchar(255)" json:"avatar"`
	RoleID   uuid.UUID `gorm:"type:uuid;not null" json:"role_id"`
	IsActive bool      `gorm:"default:true" json:"is_active"`
	Role     Role      `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

type Role struct {
	BaseModel
	Name        string       `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	DisplayName string       `gorm:"type:varchar(100)" json:"display_name"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

type Permission struct {
	BaseModel
	Name        string `gorm:"type:varchar(100);uniqueIndex;not null" json:"name"`
	DisplayName string `gorm:"type:varchar(200)" json:"display_name"`
	Module      string `gorm:"type:varchar(50)" json:"module"`
}
