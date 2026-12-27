package config

import (
	"fmt"
	"os"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func getDsn() string {
	requiredEnv := []string{"DB_HOST", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_PORT", "DB_SSLMODE", "DB_TIMEZONE"}

	for _, env := range requiredEnv {
		if os.Getenv(env) == "" {
			logger.Log.Warn(fmt.Sprintf("Env var %s is not set", env))
		}
	}
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
		os.Getenv("DB_TIMEZONE"),
	)

	return dsn
}

func connectDB() {
	var err error
	DB, err = gorm.Open(postgres.Open(getDsn()), &gorm.Config{})
	if err != nil {
		// Nothing works without the database, so stop here with a clear reason.
		logger.Log.Error("Failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	logger.Log.Info(fmt.Sprintf("Database successfully connected at %s:%s", os.Getenv("DB_HOST"), os.Getenv("DB_PORT")))
}
