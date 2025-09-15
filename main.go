package main

import (
	"log"

	"github.com/Harshit-kumar24/golang-generator/config"
	"github.com/Harshit-kumar24/golang-generator/internal/db"
	"github.com/Harshit-kumar24/golang-generator/internal/router"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	gin.SetMode(gin.ReleaseMode) //environment

	//Init DB
	pool := db.CreatePostgresConnecitonPool(cfg.DatabaseURL)
	defer pool.Close()

	r := gin.Default()

	r.SetTrustedProxies([]string{"127.0.0.1"}) //trusted proxies

	router.SetupRoutes(r, pool) //registering the routes

	err := r.Run(cfg.Port)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	log.Printf("Successfully started server on port: %s", cfg.Port)
}
