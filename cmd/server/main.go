package main

import (
	"database/sql"
	"log"
	"time"

	"anyx/config"
	_ "anyx/docs"
	"anyx/internal/handler"
	"anyx/internal/logger"
	"anyx/internal/middleware"
	"anyx/internal/repository"
	"anyx/internal/routes"
	"anyx/internal/service"

	"github.com/gofiber/fiber/v2"
	swagger "github.com/gofiber/swagger"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// @title User DOB API
// @version 1.0
// @description Simple GoFiber API to manage users with DOB and calculated age.
// @host localhost:8080
// @BasePath /
func main() {
	cfg := config.Load()

	zapLogger, err := logger.New(cfg.AppEnv)
	if err != nil {
		log.Fatalf("create logger: %v", err)
	}
	defer func() {
		_ = zapLogger.Sync()
	}()

	database, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		zapLogger.Fatal("open database", zap.Error(err))
	}
	defer database.Close()

	database.SetMaxOpenConns(10)
	database.SetMaxIdleConns(5)
	database.SetConnMaxLifetime(time.Hour)

	if err := database.Ping(); err != nil {
		zapLogger.Fatal("ping database", zap.Error(err))
	}

	userRepo := repository.NewUserRepository(database)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, zapLogger)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Use(middleware.RequestMiddleware(zapLogger))
	app.Get("/docs", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html")
	})
	app.Get("/swagger/*", swagger.HandlerDefault)
	routes.Register(app, userHandler)

	zapLogger.Info("server starting", zap.String("port", cfg.ServerPort))
	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		zapLogger.Fatal("server stopped", zap.Error(err))
	}
}
