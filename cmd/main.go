package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	if len(os.Args) > 1 {
		runCommand(os.Args[1])
		return
	}

	// Docker and Ctrl+C ask the program to stop with these signals.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if os.Getenv("JWT_KEY") == "" {
		log.Fatal("JWT_KEY is not set")
	}

	config.InitDB()
	logger.Log.Info("Database Initialized")

	if err := config.SeedCatalog(config.DB); err != nil {
		log.Fatalf("Failed to create property and facility types: %v", err)
	}
	if os.Getenv("SEED_SAMPLE_DATA") == "true" {
		if err := config.SeedSample(config.DB, os.Getenv("SEED_PASSWORD")); err != nil {
			log.Fatalf("Failed to create sample data: %v", err)
		}
	}

	geminiClient, err := gemini.NewClient(ctx, os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"))
	if err != nil {
		log.Fatalf("Failed to init Gemini client: %v", err)
	}

	aiService := service.NewAIService(
		geminiClient,
		repository.NewKnowledgeRepository(config.DB),
		repository.NewPropertyRepository(config.DB),
	)
	if os.Getenv("GEMINI_API_KEY") == "" {
		logger.Log.Warn("GEMINI_API_KEY is not set, the chatbot is off")
	} else {
		go indexKnowledge(ctx, aiService)
	}

	r := routes.SetupRouter(config.DB, aiService)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "0.0.0.0:" + port

	logger.Log.Info("Starting server", "addr", addr)
	if err := serve(ctx, &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 10 * time.Second}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
	aiService.Wait()
}

// runCommand handles the one-off tasks that are started by hand on the server.
func runCommand(name string) {
	switch name {
	case "create-owner":
		config.InitDB()
		if err := createOwner(config.DB); err != nil {
			log.Fatal("Akun owner tidak dibuat: ", err)
		}
	default:
		log.Fatalf("unknown command %q", name)
	}
}

// serve runs the server until ctx ends, then gives open requests 10 seconds to finish.
func serve(ctx context.Context, srv *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()

	select {
	case err := <-failed: // for example, the port is already in use
		return err
	case <-ctx.Done():
	}
	logger.Log.Info("Shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

// indexKnowledge fills the chatbot knowledge base in the background after startup.
func indexKnowledge(ctx context.Context, ai service.AIService) {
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
