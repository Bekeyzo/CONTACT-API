package main

import (
	"log"
	"os"

	"contact-book/db"
	"contact-book/handlers"
	"contact-book/middleware"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	godotenv.Load()

	db.Connect()
	db.RunMigrations()

	e := echo.New()

	e.Use(echomiddleware.Logger())

	// Public routes — no auth needed
	e.POST("/register", handlers.Register)
	e.POST("/login", handlers.Login)

	// Protected routes — auth required
	e.GET("/contacts", middleware.AuthMiddleware(handlers.GetContacts))
	e.POST("/contacts", middleware.AuthMiddleware(handlers.CreateContact))
	e.GET("/contacts/:id", middleware.AuthMiddleware(handlers.GetContact))
	e.PUT("/contacts/:id", middleware.AuthMiddleware(handlers.UpdateContact))
	e.DELETE("/contacts/:id", middleware.AuthMiddleware(handlers.DeleteContact))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	e.Logger.Fatal(e.Start(":" + port))
}
