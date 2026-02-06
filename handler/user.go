package handler

import (
	"Todo/db/dbHelper"
	"Todo/middleware"
	"Todo/model"
	"Todo/utils"
	"net/http"
)

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	var body model.RegisterRequest

	if err := utils.ParseBody(r.Body, &body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "parsing failed")
		return
	}

	if err := utils.ValidateStruct(body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "input validation failed")
		return
	}

	exists, err := dbHelper.IsUserExists(body.Email)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "failed to check user existence")
		return
	}

	if exists {
		utils.RespondError(w, http.StatusConflict, nil, "user already exists")
		return
	}

	hashedPassword, hashErr := utils.HashPassword(body.Password)

	if hashErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, hashErr, "failed to hash password")
		return
	}
	userID, saveErr := dbHelper.CreateUser(
		body.Name,
		body.Email,
		hashedPassword,
		body.Age,
	)
	if saveErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, saveErr, "failed to create user")
		return
	}

	sessionID, err := dbHelper.CreateSession(userID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "create session failed")
		return
	}

	utils.RespondJSON(w, http.StatusCreated, struct {
		Message string `json:"message"`
		Token   string `json:"token"`
	}{"login successful", sessionID})
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var body model.LoginRequest

	if parseErr := utils.ParseBody(r.Body, &body); parseErr != nil {
		utils.RespondError(w, http.StatusBadRequest, parseErr, "invalid  body,parsing failed")
		return
	}

	if err := utils.ValidateStruct(body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, err, "input validation failed")
		return
	}

	userID, userErr := dbHelper.GetUserID(body)
	if userErr != nil {
		utils.RespondError(w, http.StatusUnauthorized, userErr, "invalid credentials")
		return
	}

	if userID == "" {
		utils.RespondError(w, http.StatusUnauthorized, nil, "user not found")
		return
	}

	sessionID, err := dbHelper.CreateSession(userID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "create session failed")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
		Token   string `json:"token"`
	}{"login successful", sessionID})
}

func LogoutUser(w http.ResponseWriter, r *http.Request) {
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)

	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}
	sessionID := reqCtx.SessionID
	if err := dbHelper.DeleteSession(sessionID); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "deleting session failed")
		return
	}

	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"logout successful"})

}

func GetUser(w http.ResponseWriter, r *http.Request) {
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
	user, getErr := dbHelper.GetUserById(userID)
	if getErr != nil {
		utils.RespondError(w, http.StatusInternalServerError, getErr, "getting user details failed")
		return
	}
	utils.RespondJSON(w, http.StatusOK, user)

}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	reqCtx, ok := r.Context().Value(middleware.ContextKey).(middleware.RequestContext)
	if !ok {
		utils.RespondError(w, http.StatusUnauthorized, nil, "auth context missing")
		return
	}

	userID := reqCtx.UserID
	if err := dbHelper.DeleteSession(userID); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "failed to delete user sessions")
		return
	}

	if err := dbHelper.DeleteUser(userID); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err, "failed to delete user")
		return
	}
	utils.RespondJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{"account deleted successfully"})
}
