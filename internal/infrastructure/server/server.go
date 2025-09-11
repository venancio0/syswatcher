package server

import (
	"database/sql"
	"net/http"

	"github.com/gabvc/syswatcher/internal/infrastructure/config"
	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	config *config.Config
	db     *sql.DB
	router *gin.Engine
}

// New creates a new server instance
func New(cfg *config.Config, db *sql.DB) *Server {
	// Set Gin mode based on environment
	if cfg.Server.Host == "localhost" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Uptime Monitor is running",
		})
	})

	return &Server{
		config: cfg,
		db:     db,
		router: router,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	// Use 0.0.0.0 to accept connections from outside the container
	addr := "0.0.0.0:" + s.config.Server.Port
	return s.router.Run(addr)
}

// GetRouter returns the Gin router for testing
func (s *Server) GetRouter() *gin.Engine {
	return s.router
}
