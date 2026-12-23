package api

import (
	"net/http"

	"github.com/fulldump/box"

	"github.com/holacloud/site/statics"
)

type JSON = map[string]any

func Build(staticsDir, version string, platform statics.Platform) *box.B {

	b := box.NewBox()

	b.WithInterceptors(
		NaiveAccessLog,
		PrettyErrorInterceptor,
	)

	// Version
	b.Handle("GET", "/version", Write(version))

	// Static files (catch-all: must be registered last so specific routes match first)
	b.Handle("GET", "/*", statics.ServeStatics(staticsDir, platform)).
		WithInterceptors(
			IfModifiedSince(),
		)

	return b
}

func BuildWithComments(staticsDir, version, commentsDir string, platform statics.Platform) *box.B {
	b := box.NewBox()

	b.WithInterceptors(
		NaiveAccessLog,
		PrettyErrorInterceptor,
	)

	// Version
	b.Handle("GET", "/version", Write(version))

	// Draw redirect
	b.Handle("GET", "/draw", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", platform.URL("draw"))
		w.WriteHeader(http.StatusFound)
	})

	// The lambda docs are generated as v1 and v2 with the same text, but
	// there is only one runtime: v1 is the one linked everywhere.
	for _, lang := range []string{"", "/es", "/zh"} {
		b.Handle("GET", lang+"/docs/lambda/v2/*", redirectLambdaV2)
	}

	// Comments API
	commentsAPI, err := NewCommentsAPI(commentsDir)
	if err != nil {
		panic("comments api: " + err.Error())
	}

	b.Handle("GET", "/api/comments", commentsAPI.List)
	b.Handle("POST", "/api/comments", commentsAPI.Create)

	// Static files (catch-all: must be registered last so specific routes match first)
	b.Handle("GET", "/*", statics.ServeStatics(staticsDir, platform)).
		WithInterceptors(
			IfModifiedSince(),
		)

	return b
}
