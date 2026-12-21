// Package v1 defines the HTTP API contract for notes.
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// GetNoteReq retrieves a single note by ID.
type GetNoteReq struct {
	g.Meta `path:"/api/notes/{id}" method:"get"`
	ID     string
}
