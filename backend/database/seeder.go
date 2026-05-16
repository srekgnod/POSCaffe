package database

import (
	"cafe-pos/models"
	"cafe-pos/utils"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func RunSeeder(db *gorm.DB) {
	log.Println("🌱 Running seeders...")

	seedRolesAndPermissions(db)
	seedUsers(db)
	seedCategories(db)
	seedMenus(db)
	seedTables(db)

	log.Println("✅ Seeding completed")
}

func seedRolesAndPermissions(db *gorm.DB) {
	var count int64
	db.Model(&models.Role{}).Count(&count)
	if count > 0 {
		return
	}

	permissions := []models.Permission{
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "dashboard.view", DisplayName: "View Dashboard", Module: "dashboard"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "pos.access", DisplayName: "Access POS", Module: "pos"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "orders.view", DisplayName: "View Orders", Module: "orders"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "orders.create", DisplayName: "Create Orders", Module: "orders"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "orders.update", DisplayName: "Update Orders", Module: "orders"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "menus.view", DisplayName: "View Menus", Module: "menus"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "menus.manage", DisplayName: "Manage Menus", Module: "menus"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "tables.view", DisplayName: "View Tables", Module: "tables"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "tables.manage", DisplayName: "Manage Tables", Module: "tables"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "inventory.view", DisplayName: "View Inventory", Module: "inventory"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "inventory.manage", DisplayName: "Manage Inventory", Module: "inventory"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "reports.view", DisplayName: "View Reports", Module: "reports"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "users.manage", DisplayName: "Manage Users", Module: "users"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "settings.manage", DisplayName: "Manage Settings", Module: "settings"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "kitchen.view", DisplayName: "View Kitchen", Module: "kitchen"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "customers.manage", DisplayName: "Manage Customers", Module: "customers"},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "payments.process", DisplayName: "Process Payments", Module: "payments"},
	}
	db.Create(&permissions)

	allPerms := permissions
	kasirPerms := []models.Permission{permissions[0], permissions[1], permissions[2], permissions[3], permissions[4], permissions[5], permissions[7], permissions[16]}
	waiterPerms := []models.Permission{permissions[2], permissions[3], permissions[5], permissions[7]}
	kitchenPerms := []models.Permission{permissions[2], permissions[4], permissions[14]}

	roles := []models.Role{
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "owner", DisplayName: "Owner", Permissions: allPerms},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "admin", DisplayName: "Admin", Permissions: allPerms},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "kasir", DisplayName: "Kasir", Permissions: kasirPerms},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "waiter", DisplayName: "Waiter", Permissions: waiterPerms},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "kitchen", DisplayName: "Kitchen", Permissions: kitchenPerms},
	}
	db.Create(&roles)
	log.Println("  ✅ Roles & Permissions seeded")
}

func seedUsers(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}

	var roles []models.Role
	db.Find(&roles)

	roleMap := make(map[string]uuid.UUID)
	for _, r := range roles {
		roleMap[r.Name] = r.ID
	}

	password, _ := utils.HashPassword("password123")

	users := []models.User{
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Owner CafePOS", Email: "owner@cafepos.com", Password: password, Phone: "081234567890", RoleID: roleMap["owner"], IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Admin CafePOS", Email: "admin@cafepos.com", Password: password, Phone: "081234567891", RoleID: roleMap["admin"], IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Kasir 1", Email: "kasir@cafepos.com", Password: password, Phone: "081234567892", RoleID: roleMap["kasir"], IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Waiter 1", Email: "waiter@cafepos.com", Password: password, Phone: "081234567893", RoleID: roleMap["waiter"], IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Kitchen 1", Email: "kitchen@cafepos.com", Password: password, Phone: "081234567894", RoleID: roleMap["kitchen"], IsActive: true},
	}
	db.Create(&users)
	log.Println("  ✅ Users seeded")
}

func seedCategories(db *gorm.DB) {
	var count int64
	db.Model(&models.Category{}).Count(&count)
	if count > 0 {
		return
	}

	categories := []models.Category{
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Coffee", Description: "Hot & iced coffee", Icon: "coffee", SortOrder: 1, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Non-Coffee", Description: "Non-coffee beverages", Icon: "cup-soda", SortOrder: 2, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Tea", Description: "Hot & iced tea", Icon: "leaf", SortOrder: 3, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Snack", Description: "Light bites", Icon: "cookie", SortOrder: 4, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Main Course", Description: "Main dishes", Icon: "utensils", SortOrder: 5, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Name: "Dessert", Description: "Sweet treats", Icon: "cake", SortOrder: 6, IsActive: true},
	}
	db.Create(&categories)
	log.Println("  ✅ Categories seeded")
}

func seedMenus(db *gorm.DB) {
	var count int64
	db.Model(&models.Menu{}).Count(&count)
	if count > 0 {
		return
	}

	var cats []models.Category
	db.Find(&cats)
	catMap := make(map[string]uuid.UUID)
	for _, c := range cats {
		catMap[c.Name] = c.ID
	}

	menus := []models.Menu{
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Coffee"], Name: "Espresso", Description: "Single shot espresso", Price: 18000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Coffee"], Name: "Americano", Description: "Espresso with hot water", Price: 22000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Coffee"], Name: "Cappuccino", Description: "Espresso with steamed milk foam", Price: 28000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Coffee"], Name: "Cafe Latte", Description: "Espresso with steamed milk", Price: 28000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Coffee"], Name: "Mocha", Description: "Espresso with chocolate and milk", Price: 32000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Non-Coffee"], Name: "Chocolate", Description: "Rich hot chocolate", Price: 25000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Non-Coffee"], Name: "Matcha Latte", Description: "Japanese green tea latte", Price: 30000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Tea"], Name: "Earl Grey", Description: "Classic earl grey tea", Price: 18000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Tea"], Name: "Jasmine Tea", Description: "Fragrant jasmine tea", Price: 18000, Stock: 100, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Snack"], Name: "French Fries", Description: "Crispy golden fries", Price: 22000, Stock: 50, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Snack"], Name: "Chicken Wings", Description: "Spicy chicken wings", Price: 35000, Stock: 50, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Main Course"], Name: "Nasi Goreng", Description: "Indonesian fried rice", Price: 35000, Stock: 50, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Main Course"], Name: "Chicken Steak", Description: "Grilled chicken with sauce", Price: 45000, Stock: 50, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Dessert"], Name: "Cheesecake", Description: "New York style cheesecake", Price: 35000, Stock: 30, IsAvailable: true, IsActive: true},
		{BaseModel: models.BaseModel{ID: uuid.New()}, CategoryID: catMap["Dessert"], Name: "Brownies", Description: "Chocolate fudge brownies", Price: 28000, Stock: 30, IsAvailable: true, IsActive: true},
	}
	db.Create(&menus)

	// Add variants for coffee menus
	for _, m := range menus[:5] {
		variants := []models.MenuVariant{
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Temperature", Name: "Hot", PriceAdd: 0, IsDefault: true, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Temperature", Name: "Ice", PriceAdd: 3000, IsDefault: false, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Size", Name: "Regular", PriceAdd: 0, IsDefault: true, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Size", Name: "Large", PriceAdd: 5000, IsDefault: false, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Sugar Level", Name: "Normal", PriceAdd: 0, IsDefault: true, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Sugar Level", Name: "Less Sugar", PriceAdd: 0, IsDefault: false, IsActive: true},
			{BaseModel: models.BaseModel{ID: uuid.New()}, MenuID: m.ID, GroupName: "Sugar Level", Name: "No Sugar", PriceAdd: 0, IsDefault: false, IsActive: true},
		}
		db.Create(&variants)
	}

	log.Println("  ✅ Menus & Variants seeded")
}

func seedTables(db *gorm.DB) {
	var count int64
	db.Model(&models.Table{}).Count(&count)
	if count > 0 {
		return
	}

	tables := []models.Table{
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 1, Name: "T1", Capacity: 2, Area: "indoor", Status: models.TableAvailable, PosX: 0, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 2, Name: "T2", Capacity: 2, Area: "indoor", Status: models.TableAvailable, PosX: 1, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 3, Name: "T3", Capacity: 4, Area: "indoor", Status: models.TableAvailable, PosX: 2, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 4, Name: "T4", Capacity: 4, Area: "indoor", Status: models.TableAvailable, PosX: 0, PosY: 1},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 5, Name: "T5", Capacity: 6, Area: "indoor", Status: models.TableAvailable, PosX: 1, PosY: 1},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 6, Name: "T6", Capacity: 6, Area: "indoor", Status: models.TableAvailable, PosX: 2, PosY: 1},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 7, Name: "T7", Capacity: 4, Area: "outdoor", Status: models.TableAvailable, PosX: 0, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 8, Name: "T8", Capacity: 4, Area: "outdoor", Status: models.TableAvailable, PosX: 1, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 9, Name: "T9", Capacity: 2, Area: "outdoor", Status: models.TableAvailable, PosX: 2, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 10, Name: "T10", Capacity: 8, Area: "vip", Status: models.TableAvailable, PosX: 0, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 11, Name: "T11", Capacity: 10, Area: "vip", Status: models.TableAvailable, PosX: 1, PosY: 0},
		{BaseModel: models.BaseModel{ID: uuid.New()}, Number: 12, Name: "T12", Capacity: 12, Area: "vip", Status: models.TableAvailable, PosX: 2, PosY: 0},
	}
	db.Create(&tables)
	log.Println("  ✅ Tables seeded")
}
