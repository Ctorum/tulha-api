package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	api "tulha-api/internal"
	"tulha-api/internal/infra"
)

func main() {
	log.Println("Starting: loading settings")
	api.LoadSettings()
	log.Println("Starting: connecting to database")
	infra.InitDatabase()
	api.Migrate()
	api.SeedDemo()
	log.Println("Starting: all init done, binding server")

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: strings.Split(os.Getenv("CORS_ORIGIN"), ","),
		AllowMethods: []string{"GET", "PUT", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type"},
	}))

	api.SetupRoutes(r.Group(""))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(r.Run(":" + port))
}
