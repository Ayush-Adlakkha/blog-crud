package main

import (
	"blog-crud-api/database"
	"blog-crud-api/handlers"
	"blog-crud-api/logger"
	"blog-crud-api/middleware"
	"blog-crud-api/models"

	"github.com/gofiber/fiber/v2/log"
	"go.uber.org/zap"

	_ "blog-crud-api/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

func init() {
	//err := models.LoadConfig("/conf/config.json")
	err := models.LoadConfig("manifest/LOCAL/config.json")
	//err := models.LoadConfig("manifest/SIT/config.json")
	if err != nil {
		logger.Log.Fatal("Error while loading config: ", zap.Error(err))
	}
}
func main() {
	log.Info("Starting Blog CRUD API")

	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Auto migrate database
	if err := database.AutoMigrate(db); err != nil {
		logger.Log.Fatal("Failed to migrate database", zap.Error(err))
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH",
	}))

	// Health check route
	app.Get("/health", handlers.HealthCheck)

	// API routes
	api := app.Group("/api")

	// Blog post routes
	blogRoutes := api.Group("/blog-post")
	blogRoutes.Post("/", handlers.CreateBlogPost)
	blogRoutes.Get("/", handlers.GetAllBlogPosts)
	blogRoutes.Get("/:id", handlers.GetBlogPostByID)
	blogRoutes.Patch("/:id", handlers.UpdateBlogPost)
	blogRoutes.Delete("/:id", handlers.DeleteBlogPost)

	// Swagger documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	addr := ":8000"
	logger.Log.Info("Server has started on port " + addr)
	if startErr := app.Listen(addr); startErr != nil {
		logger.Log.Fatal("Server failed to start", zap.Error(startErr))
	}
}
