package handler

import (
	"cafe-pos/dto"
	"cafe-pos/models"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type InventoryHandler struct {
	db *gorm.DB
}

func NewInventoryHandler(db *gorm.DB) *InventoryHandler {
	return &InventoryHandler{db: db}
}

func (h *InventoryHandler) GetItems(c *fiber.Ctx) error {
	var pq dto.PaginationQuery
	if err := c.QueryParser(&pq); err != nil {
		return utils.ValidationError(c, "Invalid query")
	}
	pq.SetDefaults()

	var items []models.Inventory
	var total int64
	query := h.db.Model(&models.Inventory{}).Preload("Supplier")
	if pq.Search != "" {
		query = query.Where("name ILIKE ? OR sku ILIKE ?", "%"+pq.Search+"%", "%"+pq.Search+"%")
	}
	query.Count(&total)
	query.Offset(pq.Offset()).Limit(pq.PerPage).Order("name ASC").Find(&items)

	totalPage := int(total) / pq.PerPage
	if int(total)%pq.PerPage > 0 {
		totalPage++
	}
	return utils.PaginatedResponse(c, "Inventory retrieved", items, &dto.Meta{
		Page: pq.Page, PerPage: pq.PerPage, Total: total, TotalPage: totalPage,
	})
}

func (h *InventoryHandler) GetItem(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	var item models.Inventory
	if err := h.db.Preload("Supplier").First(&item, "id = ?", id).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Item not found")
	}
	return utils.SuccessResponse(c, "Item retrieved", item)
}

func (h *InventoryHandler) CreateItem(c *fiber.Ctx) error {
	var req dto.CreateInventoryRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	item := models.Inventory{
		Name: req.Name, SKU: req.SKU, Unit: req.Unit,
		Stock: req.Stock, MinStock: req.MinStock, CostPrice: req.CostPrice,
	}
	if req.SupplierID != "" {
		sid, _ := uuid.Parse(req.SupplierID)
		item.SupplierID = &sid
	}

	if err := h.db.Create(&item).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{Success: true, Message: "Item created", Data: item})
}

func (h *InventoryHandler) UpdateItem(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	var item models.Inventory
	if err := h.db.First(&item, "id = ?", id).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Item not found")
	}
	var req dto.CreateInventoryRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	item.SKU = req.SKU
	item.Unit = req.Unit
	item.Stock = req.Stock
	item.MinStock = req.MinStock
	item.CostPrice = req.CostPrice
	if req.SupplierID != "" {
		sid, _ := uuid.Parse(req.SupplierID)
		item.SupplierID = &sid
	}
	if err := h.db.Save(&item).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Item updated", item)
}

func (h *InventoryHandler) DeleteItem(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.db.Delete(&models.Inventory{}, "id = ?", id).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Item deleted", nil)
}

func (h *InventoryHandler) GetLowStock(c *fiber.Ctx) error {
	var items []models.Inventory
	h.db.Where("stock <= min_stock AND min_stock > 0").Order("stock ASC").Find(&items)
	return utils.SuccessResponse(c, "Low stock items", items)
}

func (h *InventoryHandler) GetSuppliers(c *fiber.Ctx) error {
	var suppliers []models.Supplier
	h.db.Order("name ASC").Find(&suppliers)
	return utils.SuccessResponse(c, "Suppliers retrieved", suppliers)
}

func (h *InventoryHandler) CreateSupplier(c *fiber.Ctx) error {
	var sup models.Supplier
	if err := c.BodyParser(&sup); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	if err := h.db.Create(&sup).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{Success: true, Message: "Supplier created", Data: sup})
}

func (h *InventoryHandler) GetStats(c *fiber.Ctx) error {
	var totalItems, lowStock, outOfStock int64
	h.db.Model(&models.Inventory{}).Count(&totalItems)
	h.db.Model(&models.Inventory{}).Where("stock <= min_stock AND min_stock > 0 AND stock > 0").Count(&lowStock)
	h.db.Model(&models.Inventory{}).Where("stock <= 0").Count(&outOfStock)

	return utils.SuccessResponse(c, "Inventory stats", fiber.Map{
		"total_items":  totalItems,
		"low_stock":    lowStock,
		"out_of_stock": outOfStock,
	})
}
