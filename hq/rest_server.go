package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"sentinel/hq/db"
)

// StartRESTServer initializes and starts HTTP API routes using Gin
func StartRESTServer(port string) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// GET /servers - List all connected servers & status
	router.GET("/servers", func(c *gin.Context) {
		servers, err := db.GetAllServers()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch servers"})
			return
		}
		c.JSON(http.StatusOK, servers)
	})

	// GET /servers/:id/stats - Retrieve latest system stats
	router.GET("/servers/:id/stats", func(c *gin.Context) {
		serverID := c.Param("id")
		stats, err := db.GetLatestStats(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Stats not found for server"})
			return
		}
		c.JSON(http.StatusOK, stats)
	})

	// GET /servers/:id/services - List monitored services status
	router.GET("/servers/:id/services", func(c *gin.Context) {
		serverID := c.Param("id")
		services, err := db.GetLatestServices(serverID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch service metrics"})
			return
		}
		c.JSON(http.StatusOK, services)
	})

	log.Printf("HQ REST API Server running on port %s...\n", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to run REST server: %v", err)
	}
}
