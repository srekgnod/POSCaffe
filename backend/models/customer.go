package models

type MemberLevel string

const (
	MemberRegular  MemberLevel = "regular"
	MemberSilver   MemberLevel = "silver"
	MemberGold     MemberLevel = "gold"
	MemberPlatinum MemberLevel = "platinum"
)

type Customer struct {
	BaseModel
	Name        string      `gorm:"type:varchar(100);not null" json:"name"`
	Phone       string      `gorm:"type:varchar(20);uniqueIndex" json:"phone"`
	Email       string      `gorm:"type:varchar(100)" json:"email"`
	Address     string      `gorm:"type:text" json:"address"`
	Points      int         `gorm:"default:0" json:"points"`
	MemberLevel MemberLevel `gorm:"type:varchar(20);default:'regular'" json:"member_level"`
	TotalSpent  float64     `gorm:"type:decimal(12,2);default:0" json:"total_spent"`
	VisitCount  int         `gorm:"default:0" json:"visit_count"`
	Orders      []Order     `gorm:"foreignKey:CustomerID" json:"orders,omitempty"`
}

type Voucher struct {
	BaseModel
	Code        string  `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name        string  `gorm:"type:varchar(100)" json:"name"`
	Type        string  `gorm:"type:varchar(20);not null" json:"type"`
	Value       float64 `gorm:"type:decimal(12,2);not null" json:"value"`
	MinPurchase float64 `gorm:"type:decimal(12,2);default:0" json:"min_purchase"`
	MaxDiscount float64 `gorm:"type:decimal(12,2);default:0" json:"max_discount"`
	Quota       int     `gorm:"default:0" json:"quota"`
	UsedCount   int     `gorm:"default:0" json:"used_count"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`
}
