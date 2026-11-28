package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	api "tulha-api/internal"
	"tulha-api/internal/auth"
	"tulha-api/internal/infra"
)

func main() {
	log.Println("Starting: loading settings")
	api.LoadSettings()
	auth.MustInitJWT()
	log.Println("Starting: connecting to database")
	infra.InitDatabase()
	api.Migrate()
	api.SeedDemo()
	log.Println("Starting: all init done, binding server")

	r := gin.Default()
	r.Use(cors.New(corsConfig()))

	api.SetupRoutes(r.Group(""))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(r.Run(":" + port))
}

// corsConfig allows the explicit origins from CORS_ORIGIN, including patterns
// with a single "*" (e.g. http://10.1.14.*:3000) for LAN access.
func corsConfig() cors.Config {
	return cors.Config{
		AllowOrigins:  origins(),
		AllowMethods:  []string{"GET", "PUT", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Content-Type", "Authorization"},
		AllowWildcard: true,
	}
}

// origins reads CORS_ORIGIN as a comma-separated list, ignoring blanks.
func origins() []string {
	var out []string
	for _, o := range strings.Split(os.Getenv("CORS_ORIGIN"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			out = append(out, o)
		}
	}
	return out
}
