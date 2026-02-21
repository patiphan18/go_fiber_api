package main

import (
	"go_fiber_api/config"
	"go_fiber_api/handler"
	repo "go_fiber_api/repo"
	"go_fiber_api/service"
	"log"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	config.ConnectMongo()

	app := fiber.New()

	userRepo := repo.NewUserRepository(config.DB.Collection("user"))
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	app.Post("/register", authHandler.Register)
	app.Post("/login", authHandler.Login)

	app.Use(jwtware.New(jwtware.Config{
		SigningKey: []byte(config.JwtSecret),
	}))

	app.Get("/profile", authHandler.Profile)

	app.Listen(":8000")
}
