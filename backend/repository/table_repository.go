package repository

import (
	"cafe-pos/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TableRepository interface {
	Create(table *models.Table) error
	FindByID(id uuid.UUID) (*models.Table, error)
	FindAll(area string) ([]models.Table, error)
	Update(table *models.Table) error
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status models.TableStatus) error
}

type tableRepository struct {
	db *gorm.DB
}

func NewTableRepository(db *gorm.DB) TableRepository {
	return &tableRepository{db: db}
}

func (r *tableRepository) Create(table *models.Table) error {
	return r.db.Create(table).Error
}

func (r *tableRepository) FindByID(id uuid.UUID) (*models.Table, error) {
	var table models.Table
	err := r.db.First(&table, "id = ?", id).Error
	return &table, err
}

func (r *tableRepository) FindAll(area string) ([]models.Table, error) {
	var tables []models.Table
	query := r.db.Order("number ASC")
	if area != "" {
		query = query.Where("area = ?", area)
	}
	err := query.Find(&tables).Error
	return tables, err
}

func (r *tableRepository) Update(table *models.Table) error {
	return r.db.Save(table).Error
}

func (r *tableRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Table{}, "id = ?", id).Error
}

func (r *tableRepository) UpdateStatus(id uuid.UUID, status models.TableStatus) error {
	return r.db.Model(&models.Table{}).Where("id = ?", id).Update("status", status).Error
}
