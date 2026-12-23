package api

import (
	"net/http"
	"strings"
)

// redirectLambdaV2 sends /docs/lambda/v2/... to the same page in v1.
// Temporary (302): v2 will be needed if the runtime gets a second version.
func redirectLambdaV2(w http.ResponseWriter, r *http.Request) {
	u := *r.URL
	u.Scheme, u.Host = "", ""
	u.RawPath = ""
	u.Path = strings.Replace(u.Path, "/docs/lambda/v2/", "/docs/lambda/v1/", 1)
	http.Redirect(w, r, u.String(), http.StatusFound)
}
