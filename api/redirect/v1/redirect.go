// Package v1 defines the HTTP API contract for post-login redirects.
package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// RedirectReq carries the post-login redirect target.
type RedirectReq struct {
	g.Meta `path:"/redirect" method:"get"`
	Next   string
}
