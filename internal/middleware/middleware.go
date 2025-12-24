package middleware

import (
	"backend/internal/auth"
	"backend/internal/permission"
	"backend/internal/util"
	"context"
	"fmt"
	"net/http"
	"strings"
)

type AuthMiddleware struct {
	User auth.User
}

var Anon = auth.Claims{}

type contextKey string

const UserContextKey = contextKey("user")

func SetUser(r *http.Request, user *auth.Claims) *http.Request {

	ctx := context.WithValue(r.Context(), UserContextKey, user)
	return r.WithContext(ctx)
}

func GetUser(r *http.Request) *auth.Claims {
	user, ok := r.Context().Value(UserContextKey).(*auth.Claims)

	if !ok {
		panic("missing user in request")
	}

	return user
}

func (am *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "authorization")
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			r = SetUser(r, &Anon)
			next.ServeHTTP(w, r)
			return
		}
		headerParts := strings.Split(authHeader, " ")
		fmt.Println(headerParts[1])
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			util.SendErrorMessage(w, http.StatusUnauthorized, "Issue reading Token")
			return
		}
		token := headerParts[1]

		user, err := am.User.VerifyAccessToken(token)
		fmt.Println(err)
		if err != nil {
			util.SendErrorMessage(w, http.StatusUnauthorized, "Issue reading Token")
			return
		}
		r = SetUser(r, user)
		next.ServeHTTP(w, r)
	})
}
func (um *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			user := GetUser(r)
			if user == &Anon {
				util.SendErrorMessage(w, http.StatusUnauthorized, "No token provided")
				return
			}

			next.ServeHTTP(w, r)

		},
	)
}

func (um *AuthMiddleware) RequirePermission(perm string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUser(r)
			role := user.Role

			if permission.Can(role, perm) {
				next.ServeHTTP(w, r)
				return
			}

			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}
