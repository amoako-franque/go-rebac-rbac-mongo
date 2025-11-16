package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Check for seed flag
	seedFlag := flag.Bool("seed", false, "Seed the database and exit")
	flag.Parse()

	if *seedFlag {
		ConnectDB()
		out := Seed()
		fmt.Printf("\nUser IDs: %v\n", out["users"])
		fmt.Printf("Record IDs: %v\n", out["records"])
		os.Exit(0)
	}

	// Normal server startup
	ConnectDB()
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	r := gin.Default()

	// Root endpoint
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "RBAC + ReBAC API",
			"version": "1.0.0",
			"endpoints": map[string]string{
				"register": "POST /auth/register",
				"login":    "POST /auth/login",
				"seed":     "POST /seed",
				"rbac":     "GET /records/rbac/:id",
				"rebac":    "GET /records/rebac/:id",
				"hybrid":   "GET /records/hybrid/:id",
				"health":   "GET /health",
			},
		})
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "rbac-rebac-api",
		})
	})

	r.POST("/auth/register", RegisterHandler)
	r.POST("/auth/login", LoginHandler)

	records := r.Group("/records")
	records.Use(RequireAuth())
	{
		records.GET("/rbac/:id", RBAC("record:read"), GetRecordRBAC)
		records.GET("/rebac/:id", ReBACResource("assigned_to"), GetRecordReBAC)
		records.GET("/hybrid/:id", GetRecordHybrid)
	}

	r.POST("/seed", func(c *gin.Context) {
		Seed()
		c.JSON(200, gin.H{"message": "seed started (check logs)"})
	})

	log.Printf("listening on :%s", port)
	_ = r.Run(":" + port)
}
