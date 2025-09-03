package database

import (
	"fmt"
	"log"
	"time"

	"blog-crud-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB initializes the database connection
func InitDB() (*gorm.DB, error) {
	// Build PostgreSQL connection string
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		models.Config.Database.Host,
		models.Config.Database.Username,
		models.Config.Database.Password,
		models.Config.Database.DatabaseName,
		models.Config.Database.Port,
	)

	// Configure GORM logger
	gormLogger := logger.Default.LogMode(logger.Info)
	if models.Config.Env == "production" {
		gormLogger = logger.Default.LogMode(logger.Error)
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(int(models.Config.Database.MaxConnections))
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Duration(models.Config.Database.ConnectionTimeout) * time.Second)

	// Store the database instance globally
	DB = db

	log.Printf("Database connected successfully to %s:%s/%s",
		models.Config.Database.Host,
		models.Config.Database.Port,
		models.Config.Database.DatabaseName)

	return db, nil
}

// AutoMigrate runs database migrations
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(&models.BlogPost{})
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}
