package dto

type CreateInventoryRequest struct {
	Name       string  `json:"name" validate:"required"`
	SKU        string  `json:"sku"`
	Unit       string  `json:"unit"`
	Stock      float64 `json:"stock"`
	MinStock   float64 `json:"min_stock"`
	CostPrice  float64 `json:"cost_price"`
	SupplierID string  `json:"supplier_id"`
}
