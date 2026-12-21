// Package redirect handles post-login redirect requests.
package redirect

import (
	"net/http"

	redirectv1 "github.com/example/insecure-notes/api/redirect/v1"
)

// Redirect continues to the next path after sign-in.
func Redirect(w http.ResponseWriter, r *http.Request) {
	req := redirectv1.RedirectReq{Next: r.URL.Query().Get("next")}
	http.Redirect(w, r, req.Next, http.StatusFound)
}
