package routes

import (
	"os"
	"strings"
	"time"

	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/handler"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/middleware"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/repository"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/service"
	"github.com/FrenaldyH/real-estate-ecommerce/backend/pkg/response"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter wires every layer and returns the HTTP engine.
// The AI service is passed in so that tests never call Gemini.
func SetupRouter(db *gorm.DB, aiService service.AIService) *gin.Engine {
	r := gin.Default()

	// Trust X-Forwarded-For only from private proxy networks (100.64.0.0/10 is the range
	// used by hosting platforms); otherwise a client could fake its IP and skip the rate limit.
	if err := r.SetTrustedProxies([]string{"127.0.0.1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10"}); err != nil {
		panic("invalid trusted proxies: " + err.Error())
	}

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
	wishlistRepo := repository.NewWishlistRepository(db)
	reviewRepo := repository.NewReviewRepository(db)

	// [SERVICE LAYER]
	userService := service.NewUserService(userRepo)
	agentService := service.NewAgentService(agentRepo, userRepo)
	authService := service.NewAuthService(userRepo)
	propertyService := service.NewPropertyService(propertyRepo, imageRepo, facilityRepo, agentRepo, aiService.PropertyChanged)
	wishlistService := service.NewWishlistService(wishlistRepo, userRepo)
	reviewService := service.NewReviewService(reviewRepo, userRepo)

	// [HANDLER LAYER]
	agentHandler := handler.NewAgentHandler(agentService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	propertyHandler := handler.NewPropertyHandler(propertyService)
	wishlistHandler := handler.NewWishlistHandler(wishlistService)
	reviewHandler := handler.NewReviewHandler(reviewService)
	knowledgeHandler := handler.NewAIHandler(aiService)

	// requireRole checks the role stored in the database, not one copied into the token.
	requireRole := func(want model.UserRole) gin.HandlerFunc {
		return middleware.RequireRole(want, userRepo.FindByUsername)
	}

	api := r.Group("/api")

	// [LOOKUP LISTS FOR FORMS - public]
	type option struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	options := func(m any) gin.HandlerFunc {
		return func(c *gin.Context) {
			res := []option{}
			if err := db.Model(m).Order("id").Find(&res).Error; err != nil {
				response.InternalError(c, "failed to fetch the list")
				return
			}
			response.OK(c, "OK", res)
		}
	}
	api.GET("/facility-type", options(&model.FacilityType{}))
	api.GET("/property-type", options(&model.PropertyType{}))

	// AI
	ai := api.Group("/ai")
	{
		// Public and paid per call, so limit both the rate and the body size.
		ai.POST("/chat", middleware.RateLimit(20), middleware.MaxBody(128<<10), knowledgeHandler.Chat)
		ai.POST("/reindex", middleware.Auth(), requireRole(model.RoleOwner), knowledgeHandler.ReIndex)
	}

	// [PUBLIK]
	api.POST("/login", middleware.RateLimit(10), middleware.MaxBody(4<<10), authHandler.Login)

	user := api.Group("/user")
	{
		user.GET("", userHandler.GetAllUser)
		user.POST("", middleware.RateLimit(20), userHandler.RegisterUser)
		user.DELETE("", middleware.Auth(), userHandler.DeleteUser)
		user.GET("/:username", middleware.OptionalAuth(), userHandler.GetUserByUsername)
		user.PUT("/:username", middleware.Auth(), userHandler.UpdateUser)
	}

	agent := api.Group("/agent")
	{
		agent.GET("", agentHandler.GetAllAgent)
		agent.POST("", middleware.Auth(), agentHandler.RegisterAgent)
		agent.GET("/top", agentHandler.GetTopAgents)
		agent.GET("/applications", middleware.Auth(), requireRole(model.RoleOwner), agentHandler.GetApplications)
		agent.PUT("/:username/status", middleware.Auth(), requireRole(model.RoleOwner), agentHandler.SetStatus)
		agent.DELETE("", middleware.Auth(), agentHandler.DeleteAgent) // also withdraws an application
		agent.GET("/:username", middleware.OptionalAuth(), agentHandler.GetAgentByUsername)
		agent.PUT("/:username", middleware.Auth(), requireRole(model.RoleAgent), agentHandler.UpdateAgent)
	}

	property := api.Group("/property")
	{
		property.GET("", propertyHandler.GetAll)
		// The web app asks only after a pause in typing, so a person stays far below this limit.
		property.GET("/suggest", middleware.RateLimit(120), propertyHandler.GetSuggestions)
		property.GET("/:id", propertyHandler.GetByID)
		property.GET("/:id/images", propertyHandler.GetImages)
		property.GET("/:id/facility", propertyHandler.GetFacilities)
		property.GET("/:id/review", reviewHandler.GetReviews)
		property.POST("/:id/review", middleware.Auth(), reviewHandler.CreateReview)

		protectedProperty := property.Group("").Use(middleware.Auth(), requireRole(model.RoleAgent))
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
