package routes

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/handler"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/middleware"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/gemini"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/logger"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/response"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	geminiClient, err := gemini.NewClient(os.Getenv("GEMINI_API_KEY"))
	if err != nil {
		panic("failed to init gemini client: " + err.Error())
	}

	r := gin.Default()

	// [CORS]
	allowedOrigins := []string{"http://localhost:5173", "http://localhost:3000"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		for _, u := range strings.Split(frontendURL, ",") {
			allowedOrigins = append(allowedOrigins, strings.TrimSpace(u))
		}
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// [REPOSITORY LAYER]
	userRepo := repository.NewUserRepository(db)
	agentRepo := repository.NewAgentRepository(db)
	propertyRepo := repository.NewPropertyRepository(db)
	imageRepo := repository.NewPropertyImageRepository(db)
	facilityRepo := repository.NewPropertyFacilityRepository(db)
	facilityTypeRepo := repository.NewFacilityTypeRepository(db)
	wishlistRepo := repository.NewWishlistRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	knowledgeRepo := repository.NewKnowledgeRepository(db)

	// [SERVICE LAYER]
	userService := service.NewUserService(userRepo)
	agentService := service.NewAgentService(agentRepo, userRepo)
	authService := service.NewAuthService(userRepo)
	propertyService := service.NewPropertyService(propertyRepo, imageRepo, facilityRepo, agentRepo)
	wishlistService := service.NewWishlistService(wishlistRepo, userRepo)
	reviewService := service.NewReviewService(reviewRepo, userRepo)
	knowledgeService := service.NewAIService(geminiClient, knowledgeRepo, propertyRepo)

	// [HANDLER LAYER]
	agentHandler := handler.NewAgentHandler(agentService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	propertyHandler := handler.NewPropertyHandler(propertyService)
	wishlistHandler := handler.NewWishlistHandler(wishlistService)
	reviewHandler := handler.NewReviewHandler(reviewService)
	knowledgeHandler := handler.NewAIHandler(knowledgeService)

	go func() {
		ctx := context.Background()
		if err := knowledgeService.IndexBusinessContext(ctx); err != nil {
			logger.Log.Error("business context indexing failed", "error", err.Error())
		}
		if err := knowledgeService.IndexFAQ(ctx); err != nil {
			logger.Log.Error("FAQ indexing failed", "error", err.Error())
		}
		if err := knowledgeService.IndexProperties(ctx); err != nil {
			logger.Log.Error("property indexing failed", "error", err.Error())
		}
	}()

	api := r.Group("/api")

	// [FACILITY TYPE - public]
	api.GET("/facility-type", func(c *gin.Context) {
		types, err := facilityTypeRepo.FindAll()
		if err != nil {
			response.InternalError(c, err.Error())
			return
		}
		type ft struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		}
		var res []ft
		for _, t := range types {
			res = append(res, ft{ID: t.ID, Name: t.Name})
		}
		response.OK(c, "Facility types fetched", res)
	})

	// AI
	ai := api.Group("/ai")
	{
		ai.POST("/chat", knowledgeHandler.Chat)
		ai.POST("/reindex", middleware.Auth(), knowledgeHandler.ReIndex)
	}

	// [PUBLIK]
	api.POST("/login", authHandler.Login)

	user := api.Group("/user")
	{
		user.GET("", userHandler.GetAllUser)
		user.POST("", userHandler.RegisterUser)
		user.DELETE("", middleware.Auth(), userHandler.DeleteUser)
		user.GET("/:username", middleware.OptionalAuth(), userHandler.GetUserByUsername)
		user.PUT("/:username", middleware.Auth(), userHandler.UpdateUser)
	}

	agent := api.Group("/agent")
	{
		agent.GET("", agentHandler.GetAllAgent)
		agent.POST("", middleware.Auth(), agentHandler.RegisterAgent)
		agent.GET("/top", agentHandler.GetTopAgents)
		agent.DELETE("", middleware.Auth(), middleware.Agent(), agentHandler.DeleteAgent)
		agent.GET("/:username", agentHandler.GetAgentByUsername)
		agent.PUT("/:username", middleware.Auth(), middleware.Agent(), agentHandler.UpdateAgent)
	}

	property := api.Group("/property")
	{
		// GET /api/property          → semua property
		// GET /api/property?city=    → filter by city
		// GET /api/property?province → filter by province
		// GET /api/property?type=    → filter by property type name
		// GET /api/property?status=  → filter by status
		// GET /api/property?listing-type= → filter by listing type
		// GET /api/property?min=&max=     → filter by price range
		property.GET("", propertyHandler.GetAll)
		property.GET("/:id", propertyHandler.GetByID)
		property.GET("/:id/images", propertyHandler.GetImages)
		property.GET("/:id/facility", propertyHandler.GetFacilities)
		property.GET("/:id/review", reviewHandler.GetReviews)
		property.POST("/:id/review", middleware.Auth(), reviewHandler.CreateReview)

		protectedProperty := property.Group("").Use(middleware.Auth(), middleware.Agent())
		{
			protectedProperty.POST("", propertyHandler.PostProperty)
			protectedProperty.PUT("/:id", propertyHandler.PutProperty)
			protectedProperty.DELETE("/:id", propertyHandler.DeleteProperty)

			protectedProperty.POST("/:id/image", propertyHandler.PostPropertyImage)
			protectedProperty.DELETE("/:id/image/:image_id", propertyHandler.DeletePropertyImage)

			protectedProperty.POST("/:id/facility", propertyHandler.PostFacility)
			protectedProperty.PUT("/:id/facility/:facility_id", propertyHandler.PutFacility)
			protectedProperty.DELETE("/:id/facility/:facility_id", propertyHandler.DeleteFacility)
		}
	}

	wishlist := api.Group("/wishlist").Use(middleware.Auth())
	{
		wishlist.GET("", wishlistHandler.GetUserWishlists)
		wishlist.POST("", wishlistHandler.CreateUserWishlist)
		wishlist.DELETE("/:wishlist-id", wishlistHandler.DeleteUserWishlist)
	}

	review := api.Group("/review").Use(middleware.Auth())
	{
		review.PUT("/:property_id", reviewHandler.UpdateReview)
		review.DELETE("/:property_id", reviewHandler.DeleteReview)
	}

	return r
}
