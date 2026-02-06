package model

import "time"

type Todo struct {
	TodoID      string    `json:"todoId" db:"todo_id"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	Deadline    time.Time `json:"deadline" db:"deadline"`
	UserID      string    `json:"-" db:"user_id"`
}

type TodoRequest struct {
	UserID      string    `json:"user_id"`
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description" validate:"required"`
	Deadline    time.Time `json:"deadline" validate:"required"`
}
