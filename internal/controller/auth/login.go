// Package auth exposes the HTTP login controller.
package auth

import (
	"database/sql"
	"fmt"
	"net/http"

	authv1 "github.com/example/insecure-notes/api/auth/v1"
	authlogic "github.com/example/insecure-notes/internal/logic/auth"
)

// Login signs a user in when name and password match an account.
func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := authv1.LoginReq{
			Name:     r.FormValue("name"),
			Password: r.FormValue("password"),
		}
		user, err := authlogic.Authenticate(r.Context(), db, req.Name, req.Password)
		if err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "signed in as %s\n", user.Name)
	}
}
