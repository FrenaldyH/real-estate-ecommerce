package config

import (
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
)

// MigrateDB creates or updates every table on the current connection.
func MigrateDB() {
	// Enable pgvector extension; required before creating knowledge_chunks table
	if err := DB.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		logger.Log.Error("Failed to create vector extension — install pgvector first: sudo apt-get install postgresql-16-pgvector", "error", err.Error())
	}

	err := DB.AutoMigrate(
		&model.Agency{},
		&model.User{},
		&model.Agent{},
		&model.PropertyType{},
		&model.Property{},
		&model.FacilityType{},
		&model.PropertyFacility{},
		&model.PropertyImage{},
		&model.Wishlist{},
		&model.Review{},
		&model.KnowledgeChunk{},
	)

	if err != nil {
		logger.Log.Error("Failed to auto-migrate database models", "error", err.Error())
	} else {
		logger.Log.Info("Database models auto-migrated successfully")
	}
}
