package handler

import (
	"Todo/db/dbHelper"
	"Todo/middleware"
	"Todo/model"
	"Todo/utils"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID

	var body model.TodoRequest
	body.ID = userID

	if err := utils.ParseBody(r.Body, &body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "failed to parse request body")
		return
	}

	if err := utils.ValidateStruct(body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "input validation failed")
		return
	}

	exists, existsErr := dbHelper.IsTodoExists(body.Title, userID)
	if existsErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, existsErr, "failed to check todo existence")
		return
	}
	if exists {
		utils.RespondError(w, http.StatusConflict, nil, "todo already exists")
		return
	}

	if saveErr := dbHelper.CreateTodo(body); saveErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, saveErr, "failed to create todo")
		return
	}

	utils.RespondJSON(w, http.StatusCreated, struct {
		Message string `json:"message"`
	}{"todo created successfully"})
}

func DeleteAllTodos(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID

	dbErr := dbHelper.DeleteAllTodos(userID)
	if dbErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, dbErr, "failed to delete all todos")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"all todos deleted successfully"})
}

func UpdateTodoStatus(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID
	todoID := chi.URLParam(r, "id")

	if todoID == "" {
		utils.RespondError(w, http.StatusBadRequest, nil, "missing todo id")
		return
	}

	if updErr := dbHelper.UpdateTodoStatus(userID, todoID); updErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, updErr, "todo not found ")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"todo marked completed successfully"})

}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID

	id := chi.URLParam(r, "id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, nil, "missing todo id")
		return
	}

	if delErr := dbHelper.DeleteTodo(userID, id); delErr != nil {
		utils.RespondError(w, http.StatusBadRequest, delErr, "todo not found")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"todo deleted successfully"})
}

func GetAllTodos(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID
	status := r.URL.Query().Get("status")
	expiryDate := r.URL.Query().Get("date")

	date, err := utils.ParseDate(expiryDate)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "failed to parse date")
		return
	}

	todos, getErr := dbHelper.GetAllTodos(userID, status, date)
	if getErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, getErr, "failed to fetch todos")
		return
	}

	utils.RespondJSON(w, http.StatusOK, todos)
}

func GetTodoById(w http.ResponseWriter, r *http.Request) {
	userCtx := middleware.UserContext(r)
	userID := userCtx.UserID

	id := chi.URLParam(r, "id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, nil, "missing todo id")
		return
	}

	todo, err := dbHelper.GetTodoByID(id, userID)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err, "todo not found")
		return
	}

	utils.RespondJSON(w, http.StatusOK, todo)
}
