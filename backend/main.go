package main

import (
	"fmt"
	"log"
	"os"

	"cafe-pos/config"
	"cafe-pos/database"
	"cafe-pos/handler"
	"cafe-pos/repository"
	"cafe-pos/routes"
	"cafe-pos/service"
	ws "cafe-pos/websocket"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := config.NewDatabase(&cfg.DB)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	_, err = config.NewRedis(&cfg.Redis)
	if err != nil {
		log.Printf("⚠️  Redis connection failed (continuing without cache): %v", err)
	}

	database.RunMigration(db)
	database.RunSeeder(db)

	os.MkdirAll(cfg.App.UploadPath, os.ModePerm)

	app := fiber.New(fiber.Config{
		AppName:   cfg.App.Name,
		BodyLimit: int(cfg.App.MaxUploadSize),
	})

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	hub := ws.NewHub()
	go hub.Run()
	ws.GlobalHub = hub

	userRepo := repository.NewUserRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	tableRepo := repository.NewTableRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	authService := service.NewAuthService(userRepo, cfg)
	orderService := service.NewOrderService(orderRepo, tableRepo, menuRepo)

	authHandler := handler.NewAuthHandler(authService)
	orderHandler := handler.NewOrderHandler(orderService)
	menuHandler := handler.NewMenuHandler(menuRepo)
	tableHandler := handler.NewTableHandler(tableRepo)
	userHandler := handler.NewUserHandler(userRepo, db)
	inventoryHandler := handler.NewInventoryHandler(db)
	settingsHandler := handler.NewSettingsHandler(db)

	routes.SetupRoutes(app, authHandler, orderHandler, menuHandler, tableHandler, userHandler, inventoryHandler, settingsHandler, hub, cfg.JWT.Secret)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "app": cfg.App.Name})
	})

	addr := fmt.Sprintf(":%s", cfg.App.Port)
	log.Printf("🚀 %s running on http://localhost%s", cfg.App.Name, addr)
	log.Fatal(app.Listen(addr))
}
