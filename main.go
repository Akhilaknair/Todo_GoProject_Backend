package main

import (
	"Todo/db"
	"Todo/handler"
	"Todo/middleware"
	"Todo/utils"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	//
	if err := db.CreateAndMigrate("localhost", "5432", "local", "local", "todo", db.SSLModeDisabled); err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected")

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		utils.RespondJSON(w, http.StatusOK, map[string]string{
			"message": "server is running",
		})
	})

	r.Post("/register", handler.RegisterUser)
	r.Post("/login", handler.LoginUser)

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)
		r.Post("/logout", handler.LogoutUser)
		r.Get("/profile", handler.GetUser)
		r.Delete("/delete", handler.DeleteUser)
		r.Post("/todo", handler.CreateTodo)
		r.Get("/todos", handler.GetAllTodos)
		r.Delete("/todos", handler.DeleteAllTodos)
		r.Get("/todos/{id}", handler.GetTodoById)
		r.Put("/todos/{id}", handler.UpdateTodoStatus)
		r.Delete("/todos/{id}", handler.DeleteTodo)
	})

	fmt.Println("listening on port 8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Println(err)
	}
}
