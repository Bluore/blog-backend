package main

import (
	"fmt"
	"log"

	"github.com/bluore/blog-backend/internal/config"
	"github.com/bluore/blog-backend/internal/handler"
	"github.com/bluore/blog-backend/internal/repository"
	"github.com/bluore/blog-backend/internal/router"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to MySQL
	db, err := gorm.Open(mysql.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	clipboardRepo := repository.NewClipboardRepository(db)
	if err := clipboardRepo.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize handlers
	clipboardHandler := handler.NewClipboardHandler(clipboardRepo, cfg.App.UploadPath)
	handlers := &handler.Handlers{
		Clipboard: clipboardHandler,
	}

	// Setup router
	r := router.Setup(handlers)

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
