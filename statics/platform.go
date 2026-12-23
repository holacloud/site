package statics

import (
	"bytes"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

var zeroTime time.Time // embedded files have no modification time

// DefaultDomain is the platform domain the generated pages are written for.
const DefaultDomain = "hola.cloud"

func init() {
	// Not in Go's built-in table: without them the type depends on the
	// host's mime.types.
	_ = mime.AddExtensionType(".md", "text/markdown; charset=utf-8")
	_ = mime.AddExtensionType(".txt", "text/plain; charset=utf-8")
}

// Platform is the hola.cloud installation the site documents. The pages are
// generated for https://<service>.hola.cloud; another installation (staging,
// a local e2e platform) serves them with its own domain, scheme and port.
type Platform struct {
	Domain string // e.g. fulldump.net, localhost (default hola.cloud)
	Scheme string // http or https (default: keep the one of each link)
	Port   string // e.g. 19000 (default none)
}

// IsDefault reports whether the pages can be served as they were generated.
func (p Platform) IsDefault() bool {
	return (p.Domain == "" || p.Domain == DefaultDomain) && p.Scheme == "" && p.Port == ""
}

var platformHost = regexp.MustCompile(`(https?://)?((?:[a-z0-9-]+\.)*)hola\.cloud`)

// Commands and outputs of the hola CLI in the examples. Its default domain is
// hola.cloud: elsewhere they need the domain, or the reader ends up in the
// other installation.
var (
	cliLogin  = regexp.MustCompile(`(hola (?:login|whoami))( {2,}(?:<[^>]*>)*#)`)
	cliDomain = regexp.MustCompile(`(HOLA_DOMAIN(?:<[^>]*>)*=(?:<[^>]*>)*)(?:&lt;domain&gt;|<domain>)`)
	cliOutput = regexp.MustCompile(`(project-\.\.\. on )hola\.cloud`)
)

func (p Platform) rewriteCLI(b []byte) []byte {
	if p.Domain == "" || p.Domain == DefaultDomain {
		return b
	}
	b = cliLogin.ReplaceAll(b, []byte("${1} --domain "+p.Domain+"${2}"))
	b = cliDomain.ReplaceAll(b, []byte("${1}"+p.Domain))
	return cliOutput.ReplaceAll(b, []byte("${1}"+p.Domain))
}

func isHostByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '_'
}

// Rewrite replaces the platform hosts in b: https://hola.cloud/...,
// https://<service>.hola.cloud/..., <service>.hola.cloud and *.hola.cloud.
// A bare "hola.cloud" (the product name, or a default value such as
// "domain defaults to hola.cloud") is left alone, and so are other domains
// that merely contain it (myhola.cloud, hola.cloud.example.com).
func (p Platform) Rewrite(b []byte) []byte {
	if p.IsDefault() {
		return b
	}
	b = p.rewriteCLI(b)
	domain := p.Domain
	if domain == "" {
		domain = DefaultDomain
	}
	port := ""
	if p.Port != "" {
		port = ":" + p.Port
	}

	var out bytes.Buffer
	last := 0
	for _, m := range platformHost.FindAllSubmatchIndex(b, -1) {
		start, end := m[0], m[1]
		hasScheme := m[2] >= 0
		labels := ""
		if m[4] >= 0 {
			labels = string(b[m[4]:m[5]])
		}
		wildcard := false
		if start > 0 {
			prev := b[start-1]
			switch {
			case prev == '.' && !hasScheme && labels == "" && start > 1 && b[start-2] == '*':
				wildcard = true // *.hola.cloud
			case isHostByte(prev) || prev == '.':
				continue // part of another name: myhola.cloud
			}
		}
		if end < len(b) {
			next := b[end]
			if isHostByte(next) {
				continue // hola.cloudy
			}
			if next == '.' && end+1 < len(b) && isHostByte(b[end+1]) {
				continue // hola.cloud.example.com
			}
		}
		if !hasScheme && labels == "" && !wildcard {
			continue // the product name, not a host
		}

		out.Write(b[last:start])
		if hasScheme {
			scheme := string(b[m[2]:m[3]])
			if p.Scheme != "" {
				scheme = p.Scheme + "://"
			}
			out.WriteString(scheme)
		}
		out.WriteString(labels)
		out.WriteString(domain)
		out.WriteString(port)
		last = end
	}
	if last == 0 {
		return b
	}
	out.Write(b[last:])
	return out.Bytes()
}

// URL returns the URL of a platform host, e.g. URL("draw") is
// https://draw.hola.cloud/ by default.
func (p Platform) URL(service string) string {
	host := DefaultDomain
	if service != "" {
		host = service + "." + host
	}
	return string(p.Rewrite([]byte("https://" + host + "/")))
}

// rewritable are the generated files that contain platform URLs.
var rewritable = map[string]bool{
	".html": true,
	".md":   true,
	".txt":  true,
	".xml":  true,
}

// rewriteStatics serves the text files of the site with the platform hosts
// replaced, and everything else with next.
func rewriteStatics(statics string, p Platform, next http.HandlerFunc) http.HandlerFunc {
	read := FileReader(statics)
	cache := sync.Map{} // embedded files never change
	return func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean("/" + r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/") {
			name = path.Join(name, "index.html")
		}
		if !rewritable[path.Ext(name)] {
			next(w, r)
			return
		}

		var content []byte
		if cached, ok := cache.Load(name); ok {
			content = cached.([]byte)
		} else {
			original, err := read(strings.TrimPrefix(name, "/"))
			if err != nil {
				next(w, r) // not found, a directory...: let the file server answer
				return
			}
			content = p.Rewrite(original)
			if statics == "" {
				cache.Store(name, content)
			}
		}

		if ctype := mime.TypeByExtension(path.Ext(name)); ctype != "" {
			w.Header().Set("Content-Type", ctype)
		}
		http.ServeContent(w, r, name, zeroTime, bytes.NewReader(content))
	}
}
