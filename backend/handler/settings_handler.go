package handler

import (
	"cafe-pos/models"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type SettingsHandler struct {
	db *gorm.DB
}

func NewSettingsHandler(db *gorm.DB) *SettingsHandler {
	return &SettingsHandler{db: db}
}

func (h *SettingsHandler) GetSettings(c *fiber.Ctx) error {
	group := c.Query("group")
	var settings []models.Setting
	query := h.db.Order("\"group\" ASC, key ASC")
	if group != "" {
		query = query.Where("\"group\" = ?", group)
	}
	query.Find(&settings)

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}
	return utils.SuccessResponse(c, "Settings retrieved", result)
}

func (h *SettingsHandler) UpdateSettings(c *fiber.Ctx) error {
	var req map[string]string
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	group := c.Query("group", "general")

	for key, value := range req {
		h.db.Where("key = ?", key).Assign(models.Setting{
			Key: key, Value: value, Group: group,
		}).FirstOrCreate(&models.Setting{})

		h.db.Model(&models.Setting{}).Where("key = ?", key).Updates(map[string]interface{}{
			"value": value,
			"group": group,
		})
	}

	return utils.SuccessResponse(c, "Settings updated", nil)
}

func (h *SettingsHandler) GetCustomers(c *fiber.Ctx) error {
	var pq struct {
		Page    int    `query:"page"`
		PerPage int    `query:"per_page"`
		Search  string `query:"search"`
	}
	c.QueryParser(&pq)
	if pq.Page <= 0 {
		pq.Page = 1
	}
	if pq.PerPage <= 0 {
		pq.PerPage = 20
	}
	offset := (pq.Page - 1) * pq.PerPage

	var customers []models.Customer
	var total int64
	query := h.db.Model(&models.Customer{})
	if pq.Search != "" {
		query = query.Where("name ILIKE ? OR phone ILIKE ?", "%"+pq.Search+"%", "%"+pq.Search+"%")
	}
	query.Count(&total)
	query.Offset(offset).Limit(pq.PerPage).Order("created_at DESC").Find(&customers)

	return utils.SuccessResponse(c, "Customers retrieved", fiber.Map{
		"data":  customers,
		"total": total,
	})
}

func (h *SettingsHandler) CreateCustomer(c *fiber.Ctx) error {
	var cust models.Customer
	if err := c.BodyParser(&cust); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	if err := h.db.Create(&cust).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "message": "Customer created", "data": cust})
}
