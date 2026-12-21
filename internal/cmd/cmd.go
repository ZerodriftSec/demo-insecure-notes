// Package cmd boots the HTTP notes service.
package cmd

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/example/insecure-notes/internal/app"
)

// Main starts the HTTP server on 127.0.0.1:8080.
func Main() {
	// The deployment registers the driver; see README.
	db, err := sql.Open(os.Getenv("NOTES_DB_DRIVER"), os.Getenv("NOTES_DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	const address = "127.0.0.1:8080"
	log.Printf("insecure-notes listening on %s", address)
	log.Fatal(http.ListenAndServe(address, app.Handler(db)))
}
