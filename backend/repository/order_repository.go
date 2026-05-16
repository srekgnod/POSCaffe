package repository

import (
	"cafe-pos/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepository interface {
	Create(order *models.Order) error
	FindByID(id uuid.UUID) (*models.Order, error)
	FindAll(offset, limit int, status string, orderType string) ([]models.Order, int64, error)
	FindByTableID(tableID uuid.UUID) ([]models.Order, error)
	FindActiveOrders() ([]models.Order, error)
	Update(order *models.Order) error
	UpdateStatus(id uuid.UUID, status models.OrderStatus) error
	UpdateItemStatus(id uuid.UUID, status models.OrderStatus) error
	CreatePayment(payment *models.Payment) error
	GetDailySales(date time.Time) (float64, int64, error)
	GetMonthlySales(year int, month int) (float64, error)
	GetTopMenus(limit int) ([]map[string]interface{}, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) FindByID(id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("Items.Menu").Preload("Table").Preload("Customer").Preload("User").Preload("Payments").
		First(&order, "id = ?", id).Error
	return &order, err
}

func (r *orderRepository) FindAll(offset, limit int, status string, orderType string) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{}).Preload("Items").Preload("Table").Preload("User")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if orderType != "" {
		query = query.Where("order_type = ?", orderType)
	}

	query.Count(&total)
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders).Error
	return orders, total, err
}

func (r *orderRepository) FindByTableID(tableID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.Preload("Items.Menu").Where("table_id = ? AND status NOT IN ?", tableID, []string{"completed", "canceled"}).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindActiveOrders() ([]models.Order, error) {
	var orders []models.Order
	err := r.db.Preload("Items.Menu").Preload("Table").
		Where("status NOT IN ?", []string{"completed", "canceled"}).
		Order("created_at ASC").Find(&orders).Error
	return orders, err
}

func (r *orderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}

func (r *orderRepository) UpdateStatus(id uuid.UUID, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) UpdateItemStatus(id uuid.UUID, status models.OrderStatus) error {
	return r.db.Model(&models.OrderItem{}).Where("id = ?", id).Update("status", status).Error
}

func (r *orderRepository) CreatePayment(payment *models.Payment) error {
	return r.db.Create(payment).Error
}

func (r *orderRepository) GetDailySales(date time.Time) (float64, int64, error) {
	var total float64
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	r.db.Model(&models.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", "completed", startOfDay, endOfDay).
		Count(&count)

	r.db.Model(&models.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", "completed", startOfDay, endOfDay).
		Select("COALESCE(SUM(grand_total), 0)").Scan(&total)

	return total, count, nil
}

func (r *orderRepository) GetMonthlySales(year int, month int) (float64, error) {
	var total float64
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	r.db.Model(&models.Order{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", "completed", start, end).
		Select("COALESCE(SUM(grand_total), 0)").Scan(&total)

	return total, nil
}

func (r *orderRepository) GetTopMenus(limit int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Model(&models.OrderItem{}).
		Select("menu_name, SUM(quantity) as total_qty, SUM(total) as total_sales").
		Group("menu_name").
		Order("total_qty DESC").
		Limit(limit).
		Find(&results).Error
	return results, err
}
