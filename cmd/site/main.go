package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/fulldump/goconfig"
	"github.com/fulldump/gootstrap"

	"github.com/holacloud/site/api"
	"github.com/holacloud/site/statics"
)

var VERSION = "dev"

var BANNER = ` THIS IS THE SITE ` + VERSION

type Config struct {
	Addr              string `usage:"address to listen on"`
	EnableCompression bool   `json:"enable_compression"`
	Statics           string `usage:"Define statics folder, if empty embedded files will be used"`
	CommentsDir       string `usage:"Directory to store comments data"`

	// The pages are written for hola.cloud; another installation of the
	// platform serves them with its own hosts (see statics.Platform).
	Domain         string `usage:"Platform base domain of the links and examples (default hola.cloud, or HOLA_DOMAIN)"`
	PlatformScheme string `usage:"Scheme of the platform links: http or https (default: as written, or HOLA_PLATFORM_SCHEME)"`
	PlatformPort   string `usage:"Port of the platform links (default none, or HOLA_PLATFORM_PORT)"`

	ShowBanner bool `usage:"Print banner"`
	ShowConfig bool `usage:"Print configuration and exit"`
	Version    bool `usage:"Print version and exit"`
}

func main() {

	// Default config
	c := &Config{
		Addr:              ":8080",
		EnableCompression: true,
		ShowBanner:        true,
		CommentsDir:       "./data/comments",
	}

	// Load config
	goconfig.Read(c)

	// Same variables as the other platform services and the hola CLI.
	if c.Domain == "" {
		c.Domain = os.Getenv("HOLA_DOMAIN")
	}
	if c.Domain == "" {
		c.Domain = statics.DefaultDomain
	}
	if c.PlatformScheme == "" {
		c.PlatformScheme = os.Getenv("HOLA_PLATFORM_SCHEME")
	}
	if c.PlatformPort == "" {
		c.PlatformPort = os.Getenv("HOLA_PLATFORM_PORT")
	}
	if c.PlatformScheme != "" && c.PlatformScheme != "http" && c.PlatformScheme != "https" {
		fmt.Fprintln(os.Stderr, "platformscheme must be http or https")
		os.Exit(2)
	}

	if c.Version {
		fmt.Println(VERSION)
		os.Exit(0)
	}

	if c.ShowConfig {
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		e.Encode(c)
		os.Exit(0)
	}

	if c.ShowBanner {
		fmt.Println(BANNER)
	}

	// Build api and server
	platform := statics.Platform{Domain: c.Domain, Scheme: c.PlatformScheme, Port: c.PlatformPort}
	if !platform.IsDefault() {
		fmt.Println("Platform links:", platform.URL(""))
	}
	h := api.BuildWithComments(c.Statics, VERSION, c.CommentsDir, platform)

	if c.EnableCompression {
		fmt.Println("Compression enabled")
		h.WithInterceptors(api.Compression)
	}

	s := &http.Server{
		Addr:    c.Addr,
		Handler: h,
	}

	// Run!
	gootstrap.Run(
		gootstrap.RunHTTPServer(s),
	)

}
