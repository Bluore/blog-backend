package router

import (
	"github.com/bluore/blog-backend/internal/handler"
	"github.com/bluore/blog-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func Setup(handlers *handler.Handlers) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CORS())

	// Static files for uploads
	r.Static("/uploads", "./uploads")

	// API groups
	api := r.Group("/api")
	{
		clipboard := api.Group("/clipboard")
		{
			clipboard.GET("/items", handlers.Clipboard.List)
			clipboard.POST("/items", handlers.Clipboard.Create)
			clipboard.DELETE("/items/:id", handlers.Clipboard.Delete)
		}
	}

	return r
}
