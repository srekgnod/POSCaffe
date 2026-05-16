package repository

import (
	"cafe-pos/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MenuRepository interface {
	Create(menu *models.Menu) error
	FindByID(id uuid.UUID) (*models.Menu, error)
	FindAll(offset, limit int, search string, categoryID string) ([]models.Menu, int64, error)
	Update(menu *models.Menu) error
	Delete(id uuid.UUID) error
	FindCategories() ([]models.Category, error)
	CreateCategory(cat *models.Category) error
	UpdateCategory(cat *models.Category) error
	DeleteCategory(id uuid.UUID) error
	FindVariantsByMenuID(menuID uuid.UUID) ([]models.MenuVariant, error)
	CreateVariant(variant *models.MenuVariant) error
	DeleteVariantsByMenuID(menuID uuid.UUID) error
}

type menuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) Create(menu *models.Menu) error {
	return r.db.Create(menu).Error
}

func (r *menuRepository) FindByID(id uuid.UUID) (*models.Menu, error) {
	var menu models.Menu
	err := r.db.Preload("Category").Preload("Variants").First(&menu, "id = ?", id).Error
	return &menu, err
}

func (r *menuRepository) FindAll(offset, limit int, search string, categoryID string) ([]models.Menu, int64, error) {
	var menus []models.Menu
	var total int64

	query := r.db.Model(&models.Menu{}).Preload("Category").Preload("Variants")
	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}
	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	query.Count(&total)
	err := query.Offset(offset).Limit(limit).Order("sort_order ASC, name ASC").Find(&menus).Error
	return menus, total, err
}

func (r *menuRepository) Update(menu *models.Menu) error {
	return r.db.Save(menu).Error
}

func (r *menuRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Menu{}, "id = ?", id).Error
}

func (r *menuRepository) FindCategories() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Order("sort_order ASC, name ASC").Find(&categories).Error
	return categories, err
}

func (r *menuRepository) CreateCategory(cat *models.Category) error {
	return r.db.Create(cat).Error
}

func (r *menuRepository) UpdateCategory(cat *models.Category) error {
	return r.db.Save(cat).Error
}

func (r *menuRepository) DeleteCategory(id uuid.UUID) error {
	return r.db.Delete(&models.Category{}, "id = ?", id).Error
}

func (r *menuRepository) FindVariantsByMenuID(menuID uuid.UUID) ([]models.MenuVariant, error) {
	var variants []models.MenuVariant
	err := r.db.Where("menu_id = ?", menuID).Find(&variants).Error
	return variants, err
}

func (r *menuRepository) CreateVariant(variant *models.MenuVariant) error {
	return r.db.Create(variant).Error
}

func (r *menuRepository) DeleteVariantsByMenuID(menuID uuid.UUID) error {
	return r.db.Where("menu_id = ?", menuID).Delete(&models.MenuVariant{}).Error
}
