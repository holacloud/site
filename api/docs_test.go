package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/holacloud/site/statics"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	h := BuildWithComments("../statics/www/", "test", t.TempDir(), statics.Platform{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

// The services send these pages as docs_url in their errors
// (holaidentity.DocsIdentity, lambdas api/0_errors.go, inceptiondb-saas
// api/0_helpers.go): moving one breaks the links of deployed services.
func TestDocsURLsOfTheServicesExist(t *testing.T) {
	for _, path := range []string{
		"/docs/platform/",
		"/docs/platform/identity/",
		"/docs/platform/routing/",
		"/docs/lambda/v1/runtime/",
		"/docs/inceptiondb/v1/querying/",
	} {
		if w := get(t, path); w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestLambdaDocsHaveOneVersion(t *testing.T) {
	for from, to := range map[string]string{
		"/docs/lambda/v2/runtime/":          "/docs/lambda/v1/runtime/",
		"/docs/lambda/v2/runtime/index.md":  "/docs/lambda/v1/runtime/index.md",
		"/es/docs/lambda/v2/runtime/":       "/es/docs/lambda/v1/runtime/",
		"/zh/docs/lambda/v2/api-reference/": "/zh/docs/lambda/v1/api-reference/",
	} {
		w := get(t, from)
		if w.Code != http.StatusFound || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %q", from, w.Code, w.Header().Get("Location"))
		}
		if w := get(t, to); w.Code != http.StatusOK {
			t.Errorf("%s: %d", to, w.Code)
		}
	}
}
