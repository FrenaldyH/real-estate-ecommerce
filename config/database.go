package config

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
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

// queryLogger reports slow and failing queries without their values,
// because the values contain NIK numbers, email addresses and password hashes.
func queryLogger(out io.Writer) gormlogger.Interface {
	return gormlogger.New(log.New(out, "", log.LstdFlags), gormlogger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  gormlogger.Warn,
		IgnoreRecordNotFoundError: true, // a free username is not an error
		ParameterizedQueries:      true,
	})
}

func connectDB() {
	var err error
	DB, err = gorm.Open(postgres.Open(getDsn()), &gorm.Config{Logger: queryLogger(os.Stdout)})
	if err != nil {
		// Nothing works without the database, so stop here with a clear reason.
		logger.Log.Error("Failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	// A small, fixed pool keeps memory use predictable on a small server.
	if pool, err := DB.DB(); err == nil {
		pool.SetMaxOpenConns(10)
		pool.SetMaxIdleConns(5)
	}
	logger.Log.Info(fmt.Sprintf("Database successfully connected at %s:%s", os.Getenv("DB_HOST"), os.Getenv("DB_PORT")))
}
