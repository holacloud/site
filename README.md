# HolaCloud Site

This is the content generator for the [hola.cloud](https://hola.cloud/) site and landing page.

It contains all the static files served from [hola.cloud](https://hola.cloud) plus the sources.

## How to run

As simple as:

```sh
make run
```

It will start the service on the default port (http://localhost:8080).


## How to edit the site

All content is under `src/` folder. To understand how multilingual and templating things work, please see the project [github.com/fulldump/holadoc](https://github.com/fulldump/holadoc)

Remember to build the site each time if you want to see how all looks like.

```sh
make site     # regenerates statics/www/ from src/ (the generated files are committed)
```

Pages are written in English, Spanish and Chinese (`<name>_en.md`,
`<name>_es.md`, `<name>_zh.md`). Every page written in markdown is also
published as plain markdown next to its HTML (`/docs/index.md`, linked from
the page with `<link rel="alternate" type="text/markdown">`), and
`src/llms.txt` is served at `/llms.txt`: both are meant for AI agents.

## Serving another installation of the platform

The pages are written for `hola.cloud` (`https://console.hola.cloud`,
`inceptiondb.hola.cloud`...). Another installation (a staging domain, the
local e2e platform) serves them with its own hosts, without regenerating:

```sh
bin/site -domain fulldump.net                                       # https://console.fulldump.net/
bin/site -domain localhost -platformscheme http -platformport 19000 # http://console.localhost:19000/
```

The flags can also be set with `DOMAIN`, `PLATFORMSCHEME` and `PLATFORMPORT`
or, like the other services, `HOLA_DOMAIN`, `HOLA_PLATFORM_SCHEME` and
`HOLA_PLATFORM_PORT`. The default (`hola.cloud`) serves the files as they
are. Otherwise the `.html`, `.md`, `.txt` and `.xml` files are served with
`https://hola.cloud`, `https://<service>.hola.cloud`, `<service>.hola.cloud`
and `*.hola.cloud` replaced; a bare `hola.cloud` (the product name, or a
default value such as "the domain defaults to hola.cloud") is kept. The
replacement does not apply when `-statics` is an `http(s)://` URL.

