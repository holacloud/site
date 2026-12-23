package statics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRewrite(t *testing.T) {
	staging := Platform{Domain: "fulldump.net"}
	local := Platform{Domain: "localhost", Scheme: "http", Port: "19000"}

	cases := []struct {
		p        Platform
		in, want string
	}{
		{staging, `<a href="https://console.hola.cloud/">`, `<a href="https://console.fulldump.net/">`},
		{staging, `<link rel="canonical" href="https://hola.cloud/docs/">`, `<link rel="canonical" href="https://fulldump.net/docs/">`},
		{staging, `docker login run.hola.cloud`, `docker login run.fulldump.net`},
		{staging, `hosts *.hola.cloud`, `hosts *.fulldump.net`},
		{staging, `https://glue2.hola.cloud/.well-known/hola-identity-keys`, `https://glue2.fulldump.net/.well-known/hola-identity-keys`},
		// the product name and default values stay
		{staging, `Welcome to hola.cloud.`, `Welcome to hola.cloud.`},
		{staging, `domain defaults to hola.cloud`, `domain defaults to hola.cloud`},
		{staging, `user@hola.cloud`, `user@hola.cloud`},
		// other domains
		{staging, `https://myhola.cloud/ x-hola.cloud hola.cloudy hola.cloud.example.com`, `https://myhola.cloud/ x-hola.cloud hola.cloudy hola.cloud.example.com`},
		{staging, `github.com/holacloud/hola`, `github.com/holacloud/hola`},
		// sentence end after a host
		{staging, `call inceptiondb.hola.cloud.`, `call inceptiondb.fulldump.net.`},
		// local platform: scheme and port
		{local, `curl https://inceptiondb.hola.cloud/v1/databases`, `curl http://inceptiondb.localhost:19000/v1/databases`},
		{local, `"https://hola.cloud/"`, `"http://localhost:19000/"`},
		{local, `run.hola.cloud/<project-id>/app`, `run.localhost:19000/<project-id>/app`},
		// commands of the CLI, whose default domain is hola.cloud
		{staging, "hola login            # asks", "hola login --domain fulldump.net            # asks"},
		{staging, `hola login   <span style="x"># asks`, `hola login --domain fulldump.net   <span style="x"># asks`},
		{staging, "`hola login` keeps the keys", "`hola login` keeps the keys"},
		{staging, "export HOLA_DOMAIN=<domain>", "export HOLA_DOMAIN=fulldump.net"},
		{staging, "export HOLA_DOMAIN=&lt;domain&gt;", "export HOLA_DOMAIN=fulldump.net"},
		{staging, "Plan for app: project-... on hola.cloud", "Plan for app: project-... on fulldump.net"},
		// default: untouched
		{Platform{}, "hola login   # asks", "hola login   # asks"},
		{Platform{}, `https://console.hola.cloud/`, `https://console.hola.cloud/`},
		{Platform{Domain: "hola.cloud"}, `https://console.hola.cloud/`, `https://console.hola.cloud/`},
	}
	for _, c := range cases {
		if got := string(c.p.Rewrite([]byte(c.in))); got != c.want {
			t.Errorf("%+v Rewrite(%q) = %q, want %q", c.p, c.in, got, c.want)
		}
	}
}

func TestURL(t *testing.T) {
	if got := (Platform{}).URL("draw"); got != "https://draw.hola.cloud/" {
		t.Errorf("default URL = %q", got)
	}
	if got := (Platform{Domain: "fulldump.net"}).URL("draw"); got != "https://draw.fulldump.net/" {
		t.Errorf("staging URL = %q", got)
	}
}

func TestServeStaticsRewrites(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "docs"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "docs", "index.html"), []byte(`<a href="https://console.hola.cloud/">hola.cloud</a>`), 0o644))
	must(os.WriteFile(filepath.Join(dir, "llms.txt"), []byte(`- https://hola.cloud/docs/index.md`), 0o644))
	must(os.WriteFile(filepath.Join(dir, "style.css"), []byte(`/* https://hola.cloud/ */`), 0o644))

	h := ServeStatics(dir, Platform{Domain: "fulldump.net"})
	get := func(path string) (int, string, string) {
		w := httptest.NewRecorder()
		h(w, httptest.NewRequest(http.MethodGet, path, nil))
		body, _ := io.ReadAll(w.Result().Body)
		return w.Code, w.Header().Get("Content-Type"), string(body)
	}

	if code, ctype, body := get("/docs/"); code != 200 || !strings.HasPrefix(ctype, "text/html") || body != `<a href="https://console.fulldump.net/">hola.cloud</a>` {
		t.Errorf("/docs/: %d %q %q", code, ctype, body)
	}
	if code, ctype, body := get("/llms.txt"); code != 200 || !strings.HasPrefix(ctype, "text/plain") || body != `- https://fulldump.net/docs/index.md` {
		t.Errorf("/llms.txt: %d %q %q", code, ctype, body)
	}
	if _, _, body := get("/style.css"); body != `/* https://hola.cloud/ */` {
		t.Errorf("/style.css was rewritten: %q", body)
	}
	if code, _, _ := get("/missing.html"); code != 404 {
		t.Errorf("/missing.html: %d", code)
	}
	if code, _, _ := get("/docs"); code != http.StatusMovedPermanently {
		t.Errorf("/docs: %d, want a redirect", code)
	}
	if code, _, _ := get("/../../etc/passwd.txt"); code != 404 {
		t.Errorf("traversal: %d", code)
	}
}
