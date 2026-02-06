// package middleware
//
// import (
//
//	"Todo/db/dbHelper"
//	"Todo/utils"
//	"context"
//	"net/http"
//
// )
//
//	type RequestContext struct {
//		UserID    string `json:"user_id"`
//		SessionID string `json:"session_id"`
//	}
//
// type UserContextKeyType struct{}
//
// var ContextKey = UserContextKeyType{}
//
//	func AuthMiddleware(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//
//			sessionId := r.Header.Get("Authorization")
//
//			if sessionId == "" {
//				utils.RespondError(w, http.StatusUnauthorized, nil, "missing token")
//				return
//			}
//			userId, err := dbHelper.GetUserIDBySession(sessionId)
//			if err != nil {
//				utils.RespondError(w, http.StatusUnauthorized, err, "session expired or invalid")
//				return
//			}
//
//			requestContext := RequestContext{
//				UserID:    userId,
//				SessionID: sessionId,
//			}
//
//			ctx := context.WithValue(r.Context(), ContextKey, requestContext)
//			next.ServeHTTP(w, r.WithContext(ctx))
//		})
//	}
package middleware

import (
	"Todo/db/dbHelper"
	"Todo/utils"
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/form3tech-oss/jwt-go"
)

type UserCtx struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

type ContextKeyType struct{}

var UserContextKey = ContextKeyType{}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		tokenString := r.Header.Get("Authorization")

		if tokenString == "" {
			utils.RespondError(w, http.StatusUnauthorized, nil, "missing token")
			return
		}

		token, parseErr := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("invalid signing method")
			}
			return []byte(os.Getenv("JWT_SECRET_KEY")), nil
		})

		if parseErr != nil || !token.Valid {
			utils.RespondError(w, http.StatusUnauthorized, parseErr, "invalid token")
			return
		}

		claimValues, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			utils.RespondError(w, http.StatusUnauthorized, nil, "invalid token claims")
			return
		}

		sessionID := claimValues["session_id"].(string)
		archivedAt, err := dbHelper.GetArchivedAt(sessionID)
		if err != nil {
			utils.RespondError(w, http.StatusInternalServerError, err, "internal server error")
			return
		}

		if archivedAt != nil {
			utils.RespondError(w, http.StatusUnauthorized, nil, "invalid token")
			return
		}

		user := &UserCtx{
			UserID:    claimValues["user_id"].(string),
			SessionID: sessionID,
		}

		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserContext(r *http.Request) *UserCtx {
	user, _ := r.Context().Value(UserContextKey).(*UserCtx)
	return user
}
