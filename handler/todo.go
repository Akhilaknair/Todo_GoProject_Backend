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
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
	var body model.TodoRequest
	body.UserID = userID

	if err := utils.ParseBody(r.Body, &body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "failed to parse request body")
		return
	}
	if err := utils.ValidateStruct(body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "input validation failed")
		return
	}

	exists, existsErr := dbHelper.IsTodoExists(body.Title, body.UserID)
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
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID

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
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
	todoID := chi.URLParam(r, "id")

	if todoID == "" {
		utils.RespondError(w, http.StatusBadRequest, nil, "missing todo id")
		return
	}

	updErr := dbHelper.UpdateTodoStatus(userID, todoID)

	if updErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, updErr, "todo not found ")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"todo marked completed successfully"})

}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
	id := chi.URLParam(r, "id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, nil, "missing todo id")
		return
	}

	if delErr := dbHelper.DeleteTodo(userID, id); delErr != nil {
		utils.RespondError(w, http.StatusNotFound, delErr, "todo not found")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"todo deleted successfully"})
}

func GetAllTodos(w http.ResponseWriter, r *http.Request) {

	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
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
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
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
