// Package notes exposes the HTTP endpoints for user notes.
package notes

import (
	"encoding/json"
	"errors"
	"net/http"

	notesv1 "github.com/example/insecure-notes/api/notes/v1"
	noteslogic "github.com/example/insecure-notes/internal/logic/notes"
)

// Controller handles note HTTP requests.
type Controller struct {
	store *noteslogic.Store
}

// New returns a Controller backed by store.
func New(store *noteslogic.Store) *Controller {
	return &Controller{store: store}
}

// Handler returns the note endpoints. The gateway names the signed-in
// user in the X-User header.
func (c *Controller) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/notes", func(w http.ResponseWriter, r *http.Request) {
		note := c.store.Create(r.Header.Get("X-User"), r.FormValue("title"), r.FormValue("body"))
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(note)
	})
	mux.HandleFunc("GET /api/notes", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(c.store.List(r.Header.Get("X-User")))
	})
	mux.HandleFunc("GET /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		req := notesv1.GetNoteReq{ID: r.PathValue("id")}
		note, err := c.store.Read(req.ID, r.Header.Get("X-User"))
		if errors.Is(err, noteslogic.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(note)
	})
	return mux
}
