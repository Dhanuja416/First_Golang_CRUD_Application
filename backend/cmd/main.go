package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"

	"github.com/Dhanuja416/gofiber-crud/internal/db"
	"github.com/Dhanuja416/gofiber-crud/internal/router"
)

func main() {
	_ = godotenv.Load()

	pool, err := db.NewPoolFromEnv()
	if err != nil {
		log.Fatalf("db connection failed: %v", err)
	}
	defer pool.Close()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173,http://localhost:5174",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	router.Register(app, pool)

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	log.Fatal(app.Listen(":" + port))
}
