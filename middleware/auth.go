package middleware

import (
	"Todo/db/dbHelper"
	"Todo/utils"
	"context"
	"net/http"
)

type RequestContext struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

type UserContextKeyType struct{}

var ContextKey = UserContextKeyType{}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		sessionId := r.Header.Get("Authorization")

		if sessionId == "" {
			utils.RespondError(w, http.StatusUnauthorized, nil, "missing token")
			return
		}
		userId, err := dbHelper.GetUserIDBySession(sessionId)
		if err != nil {
			utils.RespondError(w, http.StatusUnauthorized, err, "session expired or invalid")
			return
		}

		requestContext := RequestContext{
			UserID:    userId,
			SessionID: sessionId,
		}

		ctx := context.WithValue(r.Context(), ContextKey, requestContext)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
