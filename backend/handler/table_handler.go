package handler

import (
	"cafe-pos/dto"
	"cafe-pos/models"
	"cafe-pos/repository"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type TableHandler struct {
	tableRepo repository.TableRepository
}

func NewTableHandler(tableRepo repository.TableRepository) *TableHandler {
	return &TableHandler{tableRepo: tableRepo}
}

func (h *TableHandler) GetTables(c *fiber.Ctx) error {
	area := c.Query("area")
	tables, err := h.tableRepo.FindAll(area)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Tables retrieved", tables)
}

func (h *TableHandler) GetTable(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	table, err := h.tableRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Table not found")
	}
	return utils.SuccessResponse(c, "Table retrieved", table)
}

func (h *TableHandler) CreateTable(c *fiber.Ctx) error {
	var req dto.CreateTableRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	table := &models.Table{
		Number: req.Number, Name: req.Name, Capacity: req.Capacity,
		Area: req.Area, PosX: req.PosX, PosY: req.PosY, Status: models.TableAvailable,
	}
	if err := h.tableRepo.Create(table); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{Success: true, Message: "Table created", Data: table})
}

func (h *TableHandler) UpdateTable(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	table, err := h.tableRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "Table not found")
	}
	var req dto.CreateTableRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	table.Number = req.Number
	table.Name = req.Name
	table.Capacity = req.Capacity
	table.Area = req.Area
	table.PosX = req.PosX
	table.PosY = req.PosY

	if err := h.tableRepo.Update(table); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Table updated", table)
}

func (h *TableHandler) UpdateTableStatus(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	var req dto.UpdateTableStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}
	if err := h.tableRepo.UpdateStatus(id, models.TableStatus(req.Status)); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Table status updated", nil)
}

func (h *TableHandler) DeleteTable(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.tableRepo.Delete(id); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Table deleted", nil)
}
