// Package app wires the GoFrame module controllers of the notes service.
package app

import (
	"database/sql"
	"net/http"

	authctrl "github.com/example/insecure-notes/internal/controller/auth"
	notesctrl "github.com/example/insecure-notes/internal/controller/notes"
	redirectctrl "github.com/example/insecure-notes/internal/controller/redirect"
	noteslogic "github.com/example/insecure-notes/internal/logic/notes"
)

// Handler returns the service's routes. The notes handlers own both the
// collection and their subtree, so the detail route "/api/notes/{id}" reaches
// them without a redirect away from the collection.
func Handler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	notesHandler := notesctrl.New(noteslogic.NewStore()).Handler()
	mux.Handle("/api/notes", notesHandler)
	mux.Handle("/api/notes/", notesHandler)
	mux.HandleFunc("POST /api/login", authctrl.Login(db))
	mux.HandleFunc("GET /redirect", redirectctrl.Redirect)
	return mux
}
