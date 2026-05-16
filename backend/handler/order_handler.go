package handler

import (
	"cafe-pos/dto"
	"cafe-pos/service"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct {
	orderService service.OrderService
}

func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	var req dto.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	userID := c.Locals("userID").(string)
	order, err := h.orderService.CreateOrder(req, userID)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(dto.APIResponse{
		Success: true,
		Message: "Order created successfully",
		Data:    order,
	})
}

func (h *OrderHandler) GetOrder(c *fiber.Ctx) error {
	id := c.Params("id")
	order, err := h.orderService.GetOrder(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, err.Error())
	}
	return utils.SuccessResponse(c, "Order retrieved", order)
}

func (h *OrderHandler) GetOrders(c *fiber.Ctx) error {
	var pq dto.PaginationQuery
	if err := c.QueryParser(&pq); err != nil {
		return utils.ValidationError(c, "Invalid query parameters")
	}
	pq.SetDefaults()

	status := c.Query("status")
	orderType := c.Query("order_type")

	orders, total, err := h.orderService.GetOrders(pq.Offset(), pq.PerPage, status, orderType)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}

	totalPage := int(total) / pq.PerPage
	if int(total)%pq.PerPage > 0 {
		totalPage++
	}

	return utils.PaginatedResponse(c, "Orders retrieved", orders, &dto.Meta{
		Page:      pq.Page,
		PerPage:   pq.PerPage,
		Total:     total,
		TotalPage: totalPage,
	})
}

func (h *OrderHandler) GetActiveOrders(c *fiber.Ctx) error {
	orders, err := h.orderService.GetActiveOrders()
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Active orders retrieved", orders)
}

func (h *OrderHandler) UpdateOrderStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	if err := h.orderService.UpdateOrderStatus(id, req.Status); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	return utils.SuccessResponse(c, "Order status updated", nil)
}

func (h *OrderHandler) UpdateItemStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	if err := h.orderService.UpdateItemStatus(id, req.Status); err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	return utils.SuccessResponse(c, "Item status updated", nil)
}

func (h *OrderHandler) ProcessPayment(c *fiber.Ctx) error {
	var req dto.PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	payment, err := h.orderService.ProcessPayment(req)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusBadRequest, err.Error())
	}
	return utils.SuccessResponse(c, "Payment processed", payment)
}

func (h *OrderHandler) GetDashboard(c *fiber.Ctx) error {
	stats, err := h.orderService.GetDashboardStats()
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Dashboard stats retrieved", stats)
}
