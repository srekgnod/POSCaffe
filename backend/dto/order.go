package dto

type CreateOrderRequest struct {
	TableID    string             `json:"table_id"`
	CustomerID string             `json:"customer_id"`
	OrderType  string             `json:"order_type" validate:"required"`
	Items      []OrderItemRequest `json:"items" validate:"required,min=1"`
	Notes      string             `json:"notes"`
	DiscountType  string          `json:"discount_type"`
	DiscountValue float64         `json:"discount_value"`
}

type OrderItemRequest struct {
	MenuID   string `json:"menu_id" validate:"required"`
	Quantity int    `json:"quantity" validate:"required,min=1"`
	Variants string `json:"variants"`
	Notes    string `json:"notes"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type PaymentRequest struct {
	OrderID    string  `json:"order_id" validate:"required"`
	Method     string  `json:"method" validate:"required"`
	PaidAmount float64 `json:"paid_amount" validate:"required"`
}

type SplitBillRequest struct {
	OrderID  string   `json:"order_id" validate:"required"`
	ItemIDs  []string `json:"item_ids" validate:"required"`
}

type MergeBillRequest struct {
	OrderIDs []string `json:"order_ids" validate:"required,min=2"`
}
