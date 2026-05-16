package handler

import (
	"cafe-pos/dto"
	"cafe-pos/models"
	"cafe-pos/repository"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MenuHandler struct {
	menuRepo repository.MenuRepository
}

func NewMenuHandler(menuRepo repository.MenuRepository) *MenuHandler {
	return &MenuHandler{menuRepo: menuRepo}
}

func (h *MenuHandler) GetMenus(c *fiber.Ctx) error {
	var pq dto.PaginationQuery
	if err := c.QueryParser(&pq); err != nil {
		return utils.ValidationError(c, "Invalid query")
	}
	pq.SetDefaults()
	categoryID := c.Query("category_id")

	menus, total, err := h.menuRepo.FindAll(pq.Offset(), pq.PerPage, pq.Search, categoryID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}

	totalPage := int(total) / pq.PerPage
	if int(total)%pq.PerPage > 0 {
		totalPage++
	}

	return utils.PaginatedResponse(c, "Menus retrieved", menus, &dto.Meta{
		Page: pq.Page, PerPage: pq.PerPage, Total: total, TotalPage: totalPage,
	})
}

func (h *MenuHandler) GetMenu(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "Invalid menu ID")
	}
	menu, err := h.menuRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Menu not found")
	}
	return utils.SuccessResponse(c, "Menu retrieved", menu)
}

func (h *MenuHandler) CreateMenu(c *fiber.Ctx) error {
	var req dto.CreateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	catID, _ := uuid.Parse(req.CategoryID)
	menu := &models.Menu{
		CategoryID:  catID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		IsAvailable: req.IsAvailable,
		IsActive:    true,
	}

	if err := h.menuRepo.Create(menu); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}

	for _, v := range req.Variants {
		variant := &models.MenuVariant{
			MenuID:    menu.ID,
			GroupName: v.GroupName,
			Name:      v.Name,
			PriceAdd:  v.PriceAdd,
			IsDefault: v.IsDefault,
			IsActive:  true,
		}
		h.menuRepo.CreateVariant(variant)
	}

	created, _ := h.menuRepo.FindByID(menu.ID)
	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{
		Success: true, Message: "Menu created", Data: created,
	})
}

func (h *MenuHandler) UpdateMenu(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "Invalid menu ID")
	}

	menu, err := h.menuRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Menu not found")
	}

	var req dto.CreateMenuRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	if req.CategoryID != "" {
		catID, _ := uuid.Parse(req.CategoryID)
		menu.CategoryID = catID
	}
	if req.Name != "" {
		menu.Name = req.Name
	}
	menu.Description = req.Description
	if req.Price > 0 {
		menu.Price = req.Price
	}
	menu.Stock = req.Stock
	menu.IsAvailable = req.IsAvailable

	if err := h.menuRepo.Update(menu); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}

	if len(req.Variants) > 0 {
		h.menuRepo.DeleteVariantsByMenuID(id)
		for _, v := range req.Variants {
			variant := &models.MenuVariant{
				MenuID: id, GroupName: v.GroupName, Name: v.Name, PriceAdd: v.PriceAdd, IsDefault: v.IsDefault, IsActive: true,
			}
			h.menuRepo.CreateVariant(variant)
		}
	}

	updated, _ := h.menuRepo.FindByID(id)
	return utils.SuccessResponse(c, "Menu updated", updated)
}

func (h *MenuHandler) DeleteMenu(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "Invalid menu ID")
	}
	if err := h.menuRepo.Delete(id); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Menu deleted", nil)
}

func (h *MenuHandler) GetCategories(c *fiber.Ctx) error {
	cats, err := h.menuRepo.FindCategories()
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Categories retrieved", cats)
}

func (h *MenuHandler) CreateCategory(c *fiber.Ctx) error {
	var req dto.CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	cat := &models.Category{Name: req.Name, Description: req.Description, Icon: req.Icon, SortOrder: req.SortOrder, IsActive: true}
	if err := h.menuRepo.CreateCategory(cat); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{Success: true, Message: "Category created", Data: cat})
}

func (h *MenuHandler) UpdateCategory(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	var req dto.CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	cat := &models.Category{Name: req.Name, Description: req.Description, Icon: req.Icon, SortOrder: req.SortOrder, IsActive: true}
	cat.ID = id
	if err := h.menuRepo.UpdateCategory(cat); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Category updated", cat)
}

func (h *MenuHandler) DeleteCategory(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.menuRepo.DeleteCategory(id); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Category deleted", nil)
}
