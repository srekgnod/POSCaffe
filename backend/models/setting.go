package models

type Setting struct {
	BaseModel
	Key   string `gorm:"type:varchar(100);uniqueIndex;not null" json:"key"`
	Value string `gorm:"type:text" json:"value"`
	Group string `gorm:"type:varchar(50)" json:"group"`
}

type Notification struct {
	BaseModel
	Title   string `gorm:"type:varchar(200);not null" json:"title"`
	Message string `gorm:"type:text" json:"message"`
	Type    string `gorm:"type:varchar(50)" json:"type"`
	IsRead  bool   `gorm:"default:false" json:"is_read"`
	UserID  string `gorm:"type:uuid" json:"user_id"`
}
