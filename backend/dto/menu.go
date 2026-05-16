package dto

type CreateMenuRequest struct {
	CategoryID  string               `json:"category_id" validate:"required"`
	Name        string               `json:"name" validate:"required"`
	Description string               `json:"description"`
	Price       float64              `json:"price" validate:"required"`
	Stock       int                  `json:"stock"`
	IsAvailable bool                 `json:"is_available"`
	Variants    []MenuVariantRequest `json:"variants"`
}

type MenuVariantRequest struct {
	GroupName string  `json:"group_name" validate:"required"`
	Name      string  `json:"name" validate:"required"`
	PriceAdd  float64 `json:"price_add"`
	IsDefault bool    `json:"is_default"`
}

type CreateCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	SortOrder   int    `json:"sort_order"`
}

type CreateTableRequest struct {
	Number   int    `json:"number" validate:"required"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Area     string `json:"area"`
	PosX     int    `json:"pos_x"`
	PosY     int    `json:"pos_y"`
}

type UpdateTableStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type MoveTableRequest struct {
	FromTableID string `json:"from_table_id" validate:"required"`
	ToTableID   string `json:"to_table_id" validate:"required"`
}

type MergeTableRequest struct {
	TableIDs []string `json:"table_ids" validate:"required,min=2"`
}
