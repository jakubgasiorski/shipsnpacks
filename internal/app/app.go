package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"

	"shipsnpacks/internal/database"
	"shipsnpacks/internal/repositories"
	"shipsnpacks/internal/services"
	httphandler "shipsnpacks/internal/transport/http"
)

type Config struct {
	Address      string
	DatabasePath string
}

func Run() error {
	cfg := loadConfig()

	if dir := filepath.Dir(cfg.DatabasePath); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("prepare database directory: %w", err)
		}
	}

	db, err := database.NewConnection(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	if err := repositories.AutoMigrate(db); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	repo := repositories.NewPackSizeRepository(db)

	if err := repo.EnsureDefaultPacks(context.Background()); err != nil {
		return fmt.Errorf("seed pack sizes: %w", err)
	}

	calculator := services.NewCalculator()

	engine := html.New("./web/templates", ".html")
	engine.Reload(true)

	app := fiber.New(fiber.Config{
		AppName:      "Ships n Packs",
		Views:        engine,
		ServerHeader: "shipsnpacks",
	})

	app.Static("/static", "./web/static")
	app.Static("/swagger", "./docs/swagger")

	handler := httphandler.NewHandler(repo, calculator)
	httphandler.RegisterRoutes(app, handler)

	return app.Listen(cfg.Address)
}

func loadConfig() Config {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "data/app.db"
	}

	address := os.Getenv("APP_ADDRESS")
	if address == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if strings.Contains(port, ":") {
			address = port
		} else {
			address = ":" + port
		}
	}

	return Config{
		Address:      address,
		DatabasePath: dbPath,
	}
}
