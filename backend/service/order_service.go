package service

import (
	"cafe-pos/dto"
	"cafe-pos/models"
	"cafe-pos/repository"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type OrderService interface {
	CreateOrder(req dto.CreateOrderRequest, userID string) (*models.Order, error)
	GetOrder(id string) (*models.Order, error)
	GetOrders(offset, limit int, status, orderType string) ([]models.Order, int64, error)
	GetActiveOrders() ([]models.Order, error)
	UpdateOrderStatus(id string, status string) error
	UpdateItemStatus(id string, status string) error
	ProcessPayment(req dto.PaymentRequest) (*models.Payment, error)
	GetDashboardStats() (map[string]interface{}, error)
}

type orderService struct {
	orderRepo repository.OrderRepository
	tableRepo repository.TableRepository
	menuRepo  repository.MenuRepository
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	tableRepo repository.TableRepository,
	menuRepo repository.MenuRepository,
) OrderService {
	return &orderService{
		orderRepo: orderRepo,
		tableRepo: tableRepo,
		menuRepo:  menuRepo,
	}
}

func (s *orderService) CreateOrder(req dto.CreateOrderRequest, userID string) (*models.Order, error) {
	uid, _ := uuid.Parse(userID)

	order := &models.Order{
		OrderNumber: generateOrderNumber(),
		UserID:      uid,
		OrderType:   models.OrderType(req.OrderType),
		Status:      models.OrderStatusPending,
	}

	if req.TableID != "" {
		tableID, _ := uuid.Parse(req.TableID)
		order.TableID = &tableID
		_ = s.tableRepo.UpdateStatus(tableID, models.TableOccupied)
	}

	if req.CustomerID != "" {
		custID, _ := uuid.Parse(req.CustomerID)
		order.CustomerID = &custID
	}

	var subtotal float64
	for _, item := range req.Items {
		menuID, _ := uuid.Parse(item.MenuID)
		menu, err := s.menuRepo.FindByID(menuID)
		if err != nil {
			return nil, fmt.Errorf("menu not found: %s", item.MenuID)
		}

		itemTotal := menu.Price * float64(item.Quantity)
		orderItem := models.OrderItem{
			MenuID:   menuID,
			MenuName: menu.Name,
			Quantity: item.Quantity,
			Price:    menu.Price,
			Variants: item.Variants,
			Notes:    item.Notes,
			Status:   models.OrderStatusPending,
			Total:    itemTotal,
		}
		order.Items = append(order.Items, orderItem)
		subtotal += itemTotal
	}

	order.Subtotal = subtotal

	if req.DiscountType == "percent" {
		order.DiscountTotal = subtotal * req.DiscountValue / 100
	} else if req.DiscountType == "fixed" {
		order.DiscountTotal = req.DiscountValue
	}
	order.DiscountType = req.DiscountType
	order.DiscountValue = req.DiscountValue

	afterDiscount := subtotal - order.DiscountTotal
	order.TaxPercent = 10
	order.TaxTotal = afterDiscount * order.TaxPercent / 100
	order.ServicePercent = 5
	order.ServiceTotal = afterDiscount * order.ServicePercent / 100
	order.GrandTotal = afterDiscount + order.TaxTotal + order.ServiceTotal
	order.Notes = req.Notes

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	return s.orderRepo.FindByID(order.ID)
}

func (s *orderService) GetOrder(id string) (*models.Order, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid order ID")
	}
	return s.orderRepo.FindByID(uid)
}

func (s *orderService) GetOrders(offset, limit int, status, orderType string) ([]models.Order, int64, error) {
	return s.orderRepo.FindAll(offset, limit, status, orderType)
}

func (s *orderService) GetActiveOrders() ([]models.Order, error) {
	return s.orderRepo.FindActiveOrders()
}

func (s *orderService) UpdateOrderStatus(id string, status string) error {
	uid, _ := uuid.Parse(id)
	return s.orderRepo.UpdateStatus(uid, models.OrderStatus(status))
}

func (s *orderService) UpdateItemStatus(id string, status string) error {
	uid, _ := uuid.Parse(id)
	return s.orderRepo.UpdateItemStatus(uid, models.OrderStatus(status))
}

func (s *orderService) ProcessPayment(req dto.PaymentRequest) (*models.Payment, error) {
	orderID, _ := uuid.Parse(req.OrderID)
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.Status == models.OrderStatusComplete {
		return nil, errors.New("order already completed")
	}

	if req.PaidAmount < order.GrandTotal {
		return nil, errors.New("insufficient payment amount")
	}

	payment := &models.Payment{
		OrderID:      orderID,
		Method:       models.PaymentMethod(req.Method),
		Status:       models.PaymentStatusPaid,
		Amount:       order.GrandTotal,
		PaidAmount:   req.PaidAmount,
		ChangeAmount: req.PaidAmount - order.GrandTotal,
	}

	if err := s.orderRepo.CreatePayment(payment); err != nil {
		return nil, errors.New("failed to save payment")
	}

	order.Status = models.OrderStatusComplete
	_ = s.orderRepo.Update(order)

	if order.TableID != nil {
		_ = s.tableRepo.UpdateStatus(*order.TableID, models.TableAvailable)
	}

	return payment, nil
}

func (s *orderService) GetDashboardStats() (map[string]interface{}, error) {
	now := time.Now()
	dailySales, dailyCount, _ := s.orderRepo.GetDailySales(now)
	monthlySales, _ := s.orderRepo.GetMonthlySales(now.Year(), int(now.Month()))
	activeOrders, _ := s.orderRepo.FindActiveOrders()
	topMenus, _ := s.orderRepo.GetTopMenus(5)

	return map[string]interface{}{
		"daily_sales":   dailySales,
		"daily_orders":  dailyCount,
		"monthly_sales": monthlySales,
		"active_orders": len(activeOrders),
		"top_menus":     topMenus,
	}, nil
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
}
