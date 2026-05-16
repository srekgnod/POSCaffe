package routes

import (
	"cafe-pos/handler"
	"cafe-pos/middleware"
	ws "cafe-pos/websocket"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(
	app *fiber.App,
	authHandler *handler.AuthHandler,
	orderHandler *handler.OrderHandler,
	menuHandler *handler.MenuHandler,
	tableHandler *handler.TableHandler,
	userHandler *handler.UserHandler,
	inventoryHandler *handler.InventoryHandler,
	settingsHandler *handler.SettingsHandler,
	hub *ws.Hub,
	jwtSecret string,
) {
	api := app.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)

	// WebSocket
	app.Use("/ws", ws.WebSocketUpgrade)
	app.Get("/ws", ws.WebSocketHandler(hub))

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware(jwtSecret))

	// Auth
	protected.Get("/auth/profile", authHandler.GetProfile)
	protected.Post("/auth/register", middleware.RoleMiddleware("owner", "admin"), authHandler.Register)

	// Dashboard
	protected.Get("/dashboard", orderHandler.GetDashboard)

	// Tables
	tables := protected.Group("/tables")
	tables.Get("/", tableHandler.GetTables)
	tables.Get("/:id", tableHandler.GetTable)
	tables.Post("/", middleware.RoleMiddleware("owner", "admin"), tableHandler.CreateTable)
	tables.Put("/:id", middleware.RoleMiddleware("owner", "admin"), tableHandler.UpdateTable)
	tables.Patch("/:id/status", tableHandler.UpdateTableStatus)
	tables.Delete("/:id", middleware.RoleMiddleware("owner", "admin"), tableHandler.DeleteTable)

	// Categories
	categories := protected.Group("/categories")
	categories.Get("/", menuHandler.GetCategories)
	categories.Post("/", middleware.RoleMiddleware("owner", "admin"), menuHandler.CreateCategory)
	categories.Put("/:id", middleware.RoleMiddleware("owner", "admin"), menuHandler.UpdateCategory)
	categories.Delete("/:id", middleware.RoleMiddleware("owner", "admin"), menuHandler.DeleteCategory)

	// Menus
	menus := protected.Group("/menus")
	menus.Get("/", menuHandler.GetMenus)
	menus.Get("/:id", menuHandler.GetMenu)
	menus.Post("/", middleware.RoleMiddleware("owner", "admin"), menuHandler.CreateMenu)
	menus.Put("/:id", middleware.RoleMiddleware("owner", "admin"), menuHandler.UpdateMenu)
	menus.Delete("/:id", middleware.RoleMiddleware("owner", "admin"), menuHandler.DeleteMenu)

	// Orders
	orders := protected.Group("/orders")
	orders.Get("/", orderHandler.GetOrders)
	orders.Get("/active", orderHandler.GetActiveOrders)
	orders.Get("/:id", orderHandler.GetOrder)
	orders.Post("/", orderHandler.CreateOrder)
	orders.Patch("/:id/status", orderHandler.UpdateOrderStatus)
	orders.Patch("/items/:id/status", orderHandler.UpdateItemStatus)

	// Payments
	protected.Post("/payments", middleware.RoleMiddleware("owner", "admin", "kasir"), orderHandler.ProcessPayment)

	// Users & Roles
	users := protected.Group("/users", middleware.RoleMiddleware("owner", "admin"))
	users.Get("/", userHandler.GetUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)

	protected.Get("/roles", middleware.RoleMiddleware("owner", "admin"), userHandler.GetRoles)
	protected.Get("/permissions", middleware.RoleMiddleware("owner", "admin"), userHandler.GetPermissions)

	// Inventory
	inventory := protected.Group("/inventory")
	inventory.Get("/stats", inventoryHandler.GetStats)
	inventory.Get("/low-stock", inventoryHandler.GetLowStock)
	inventory.Get("/suppliers", inventoryHandler.GetSuppliers)
	inventory.Post("/suppliers", middleware.RoleMiddleware("owner", "admin"), inventoryHandler.CreateSupplier)
	inventory.Get("/", inventoryHandler.GetItems)
	inventory.Get("/:id", inventoryHandler.GetItem)
	inventory.Post("/", middleware.RoleMiddleware("owner", "admin"), inventoryHandler.CreateItem)
	inventory.Put("/:id", middleware.RoleMiddleware("owner", "admin"), inventoryHandler.UpdateItem)
	inventory.Delete("/:id", middleware.RoleMiddleware("owner", "admin"), inventoryHandler.DeleteItem)

	// Settings
	settings := protected.Group("/settings", middleware.RoleMiddleware("owner", "admin"))
	settings.Get("/", settingsHandler.GetSettings)
	settings.Put("/", settingsHandler.UpdateSettings)

	// Customers
	customers := protected.Group("/customers")
	customers.Get("/", settingsHandler.GetCustomers)
	customers.Post("/", settingsHandler.CreateCustomer)

	// Static files for uploads
	app.Static("/uploads", "./uploads")
}
