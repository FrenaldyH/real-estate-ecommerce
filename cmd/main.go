package main

import (
	"context"
	"log"
	"os"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/config"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/gemini"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/routes"
	"github.com/joho/godotenv"
)

func main() {
	logger.Init()
	logger.Log.Info("Starting application...")

	if err := godotenv.Load(); err != nil {
		logger.Log.Warn("No .env file found")
	} else {
		logger.Log.Debug("Environment variables loaded")
	}

	if os.Getenv("JWT_KEY") == "" {
		log.Fatal("JWT_KEY is not set")
	}

	config.InitDB()
	logger.Log.Info("Database Initialized")

	if os.Getenv("APP_ENV") == "development" {
		config.RunSeeder(config.DB)
		logger.Log.Info("Seeder completed")
	}

	geminiClient, err := gemini.NewClient(os.Getenv("GEMINI_API_KEY"))
	if err != nil {
		log.Fatalf("Failed to init Gemini client: %v", err)
	}
	defer geminiClient.Close()

	aiService := service.NewAIService(
		geminiClient,
		repository.NewKnowledgeRepository(config.DB),
		repository.NewPropertyRepository(config.DB),
	)
	go indexKnowledge(aiService)

	r := routes.SetupRouter(config.DB, aiService)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "0.0.0.0:" + port

	logger.Log.Info("Starting server", "addr", addr)
	if err := r.Run(addr); err != nil {
		logger.Log.Error("Failed to start server", "error", err.Error())
		log.Fatalf("Server error: %v", err)
	}
}

// indexKnowledge fills the chatbot knowledge base in the background after startup.
func indexKnowledge(ai service.AIService) {
	ctx := context.Background()
	if err := ai.IndexBusinessContext(ctx); err != nil {
		logger.Log.Error("business context indexing failed", "error", err.Error())
	}
	if err := ai.IndexFAQ(ctx); err != nil {
		logger.Log.Error("FAQ indexing failed", "error", err.Error())
	}
	if err := ai.IndexProperties(ctx); err != nil {
		logger.Log.Error("property indexing failed", "error", err.Error())
	}
}
