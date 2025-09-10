package api

import (
	"registration/api/handlers"
	"registration/api/handlers/middleware"
	"registration/config"
	"registration/pkg/token"
	"registration/storage"

	"github.com/gin-gonic/gin"
)

func Api(storage storage.StorageI, cfg config.Config, jwtManager *token.JWTManager) {

	h := handlers.NewHandler(storage, cfg)
	authH := handlers.NewAuthHandler(jwtManager, storage)

	router := gin.Default()

	api := router.Group("/api")

	api.POST("/check-user", h.CheckUserExists)
	api.POST("/sign-up", h.SignUp)
	api.POST("/check-otp", h.CheckOtp)

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/login", authH.Login)
		authGroup.POST("/refresh", authH.Refresh)
		authGroup.GET("/verify", authH.Verify)
	}

	// Protected routes
	protected := api.Group("/protected")
	protected.Use(middleware.AuthMiddleware(jwtManager))
	{
		protected.GET("/profile", func(c *gin.Context) {
			userID := c.GetString("user_id")
			c.JSON(200, gin.H{
				"message": "Welcome to your profile!",
				"user_id": userID,
			})
		})
	}

	router.Run(":8081")

}
