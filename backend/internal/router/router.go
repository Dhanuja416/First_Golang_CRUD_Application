package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Dhanuja416/gofiber-crud/internal/handlers"
)

func Register(app *fiber.App, pool *pgxpool.Pool) {
	h := handlers.NewTodoHandler(pool)

	api := app.Group("/api")
	api.Get("/todos", h.GetTodos)
	api.Post("/todos", h.CreateTodo)
	api.Put("/todos/:id", h.UpdateTodo)
	api.Delete("/todos/:id", h.DeleteTodo)
}
