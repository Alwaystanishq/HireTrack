package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"hiretrack/internal/config"
	"hiretrack/internal/database"
	"hiretrack/internal/routes"
)

func main() {
	cfg := config.Load()
	client, db, err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	r := gin.Default()
	routes.Register(r, db, cfg.JWTSecret)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
