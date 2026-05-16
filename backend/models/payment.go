package models

import "github.com/google/uuid"

type PaymentMethod string
type PaymentStatus string

const (
	PaymentCash     PaymentMethod = "cash"
	PaymentQRIS     PaymentMethod = "qris"
	PaymentTransfer PaymentMethod = "transfer"
	PaymentEWallet  PaymentMethod = "e_wallet"

	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

type Payment struct {
	BaseModel
	OrderID       uuid.UUID     `gorm:"type:uuid;not null" json:"order_id"`
	Method        PaymentMethod `gorm:"type:varchar(20);not null" json:"method"`
	Status        PaymentStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Amount        float64       `gorm:"type:decimal(12,2);not null" json:"amount"`
	PaidAmount    float64       `gorm:"type:decimal(12,2);default:0" json:"paid_amount"`
	ChangeAmount  float64       `gorm:"type:decimal(12,2);default:0" json:"change_amount"`
	ReferenceNo   string        `gorm:"type:varchar(100)" json:"reference_no"`
	Order         Order         `gorm:"foreignKey:OrderID" json:"order,omitempty"`
}
