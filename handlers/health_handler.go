package handlers

import (
	"blog-crud-api/database"

	"github.com/gofiber/fiber/v2"
)

// HealthCheck returns the health status of the API
// @Summary Health check endpoint
// @Description Check if the API and database are healthy
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func HealthCheck(c *fiber.Ctx) error {
	// Check database connection
	db := database.GetDB()
	sqlDB, err := db.DB()
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":   "unhealthy",
			"message":  "Database connection failed",
			"error":    err.Error(),
			"database": "down",
			"api":      "up",
		})
	}

	// Ping the database
	if err := sqlDB.Ping(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":   "unhealthy",
			"message":  "Database ping failed",
			"error":    err.Error(),
			"database": "down",
			"api":      "up",
		})
	}

	return c.JSON(fiber.Map{
		"status":   "healthy",
		"message":  "API and database are healthy",
		"database": "up",
		"api":      "up",
	})
}
