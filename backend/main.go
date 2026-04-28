package main

import (
	"log"

	"backend/config"
	"backend/controllers"
	"backend/models"
	"backend/repositories"
	"backend/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Database Connection
	config.ConnectDatabase()

	// Auto Migrate the database schema
	err := config.DB.AutoMigrate(&models.Ticket{}, &models.Response{})
	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	// Setup Dependencies
	ticketRepo := repositories.NewTicketRepository(config.DB)
	ticketService := services.NewTicketService(ticketRepo)
	ticketController := controllers.NewTicketController(ticketService)

	// Setup Gin Router
	r := gin.Default()

	// Configure CORS middleware conceptually (allow all for development)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Routes
	api := r.Group("/api")
	{
		api.POST("/tickets", ticketController.CreateTicket)
		api.GET("/tickets", ticketController.GetAllTickets)
		api.GET("/tickets/:id", ticketController.GetTicketByID)
		api.PUT("/tickets/:id/status", ticketController.UpdateTicketStatus)
		api.POST("/tickets/:id/responses", ticketController.AddResponse)
	}

	// Start server
	log.Println("Starting server on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
