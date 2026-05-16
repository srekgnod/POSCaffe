package database

import (
	"cafe-pos/models"
	"log"

	"gorm.io/gorm"
)

func RunMigration(db *gorm.DB) {
	log.Println("🔄 Running migrations...")

	err := db.AutoMigrate(
		&models.Permission{},
		&models.Role{},
		&models.User{},
		&models.Category{},
		&models.Menu{},
		&models.MenuVariant{},
		&models.Table{},
		&models.Customer{},
		&models.Voucher{},
		&models.Order{},
		&models.OrderItem{},
		&models.Payment{},
		&models.Supplier{},
		&models.Inventory{},
		&models.Recipe{},
		&models.StockMovement{},
		&models.Setting{},
		&models.Notification{},
	)
	if err != nil {
		log.Fatalf("❌ Migration failed: %v", err)
	}

	log.Println("✅ Migration completed successfully")
}
