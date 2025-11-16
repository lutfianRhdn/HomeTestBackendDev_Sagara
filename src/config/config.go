package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/seeders"
)

// Config holds all configuration for the application
type Config struct {
	ServerPort  string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	Environment string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "go_sagara"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

// getEnv gets environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// InitDB initializes database connection
func InitDB(cfg *Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	var logLevel logger.LogLevel
	if cfg.Environment == "production" {
		logLevel = logger.Error
	} else {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection established successfully")
	return db
}

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&models.Role{})
	if err != nil {
		log.Fatal("Failed to migrate roles table:", err)
	}

	// Seed roles before user migration
	if err := seeders.SeedRoles(db); err != nil {
		log.Fatal("Failed to seed roles:", err)
	}

	// Update existing users with default role
	var userRole models.Role
	if err := db.Where("name = ?", models.RoleUser).First(&userRole).Error; err == nil {
		db.Exec("UPDATE users SET role_id = ? WHERE role_id IS NULL OR role_id = 0", userRole.ID)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Field{},
		&models.Booking{},
		&models.Payment{},
	)

	if err != nil {
		log.Fatal("Failed to auto migrate database:", err)
	}

	log.Println("Database migration completed successfully")
}
