package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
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

	router.Register(app, pool)

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	log.Fatal(app.Listen(":" + port))
}
