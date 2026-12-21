// Package v1 defines the HTTP API contract for authentication.
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// LoginReq carries credentials submitted to POST /api/login.
type LoginReq struct {
	g.Meta   `path:"/api/login" method:"post"`
	Name     string
	Password string
}
