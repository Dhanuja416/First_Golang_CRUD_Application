package handlers

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Dhanuja416/gofiber-crud/internal/models"
)

type TodoHandler struct {
	Pool *pgxpool.Pool
}

func NewTodoHandler(pool *pgxpool.Pool) *TodoHandler {
	return &TodoHandler{Pool: pool}
}

func (h *TodoHandler) GetTodos(c *fiber.Ctx) error {
	rows, err := h.Pool.Query(context.Background(),
		"SELECT id, title, done, created_at FROM todos ORDER BY id DESC")
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	todos := []models.Todo{}
	for rows.Next() {
		var t models.Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		todos = append(todos, t)
	}

	return c.JSON(todos)
}

func (h *TodoHandler) CreateTodo(c *fiber.Ctx) error {
	type request struct {
		Title string `json:"title"`
	}

	var body request
	if err := c.BodyParser(&body); err != nil || body.Title == "" {
		return fiber.NewError(fiber.StatusBadRequest, "title is required")
	}

	var t models.Todo
	err := h.Pool.QueryRow(context.Background(),
		"INSERT INTO todos (title) VALUES ($1) RETURNING id, title, done, created_at",
		body.Title,
	).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(t)
}

func (h *TodoHandler) UpdateTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	type request struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}

	var body request
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}

	var t models.Todo
	err := h.Pool.QueryRow(context.Background(),
		"UPDATE todos SET title = $1, done = $2 WHERE id = $3 RETURNING id, title, done, created_at",
		body.Title, body.Done, id,
	).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(t)
}

func (h *TodoHandler) DeleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	ct, err := h.Pool.Exec(context.Background(),
		"DELETE FROM todos WHERE id = $1", id)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	if ct.RowsAffected() == 0 {
		return fiber.NewError(fiber.StatusNotFound, "todo not found")
	}

	return c.SendStatus(fiber.StatusNoContent)
}
