package routes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"hiretrack/internal/handlers"
	"hiretrack/internal/middleware"
)

func Register(router *gin.Engine, db *mongo.Database, jwtSecret string) {
	authHandler := handlers.NewAuthHandler(db.Collection("users"), jwtSecret)
	applicationHandler := handlers.NewApplicationHandler(db.Collection("applications"))

	router.POST("/auth/signup", authHandler.Signup)
	router.POST("/auth/login", authHandler.Login)

	applications := router.Group("/applications", middleware.Auth(jwtSecret))
	applications.POST("", applicationHandler.Create)
	applications.GET("", applicationHandler.List)
	applications.PUT("/:id", applicationHandler.Update)
	applications.PATCH("/:id/status", applicationHandler.UpdateStatus)
}
