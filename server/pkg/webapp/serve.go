package webapp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type (
	webappConfig struct {
		appUrl              string
		apiBaseUrl          string
		authBaseUrl         string
		webappBaseUrl       string
		discoveryApiBaseUrl string
		sentryUrl           string
		settings            *types.AppSettings
	}

	scriptAttrs = map[string]string
)

var (
	baseHrefMatcher = regexp.MustCompile(`<base\s+href="?.+?"?\s*\/?>`)
)

func MakeWebappServer(log *zap.Logger, httpSrvOpt options.HttpServerOpt, authOpt options.AuthOpt, discoveryOpt options.DiscoveryOpt, sentryOpt options.SentryOpt) func(r chi.Router) {
	var (
		apiBaseUrl          = options.CleanBase(httpSrvOpt.BaseUrl, httpSrvOpt.ApiBaseUrl)
		webappSentryUrl     = sentryOpt.WebappDSN
		discoveryApiBaseUrl = discoveryOpt.BaseUrl
	)

	// Single unified webapp served at the root. Preload its index once; any
	// path that isn't a real asset falls through to it (client-side routing).
	rootIndexHTML, err := modifyIndexHTML("", httpSrvOpt.WebappBaseDir, httpSrvOpt.BaseUrl)
	if err != nil {
		log.Error("could not preload application index HTML", zap.Error(err))
	}

	// A custom application opened by its public link has a page of its own:
	// the webapp itself mounts only for a signed-in user.
	publicHTML, err := modifyPageHTML("", "public.html", httpSrvOpt.WebappBaseDir, httpSrvOpt.BaseUrl)
	if err != nil {
		log.Error("could not preload the public application page", zap.Error(err))
	}

	// Serves static files directly from FS
	return func(r chi.Router) {
		fs := http.StripPrefix(
			options.CleanBase(httpSrvOpt.BaseUrl, httpSrvOpt.WebappBaseUrl),
			http.FileServer(http.Dir(httpSrvOpt.WebappBaseDir)),
		)

		webBaseUrl := options.CleanBase(httpSrvOpt.WebappBaseUrl)
		serveConfig(r, webappConfig{
			appUrl:              webBaseUrl,
			apiBaseUrl:          apiBaseUrl,
			authBaseUrl:         authOpt.BaseURL,
			webappBaseUrl:       httpSrvOpt.BaseUrl,
			discoveryApiBaseUrl: discoveryApiBaseUrl,
			sentryUrl:           webappSentryUrl,
			settings:            service.CurrentSettings,
		})
		r.Get(webBaseUrl+"p/{key}", servePage(publicHTML))
		r.Get(webBaseUrl+"*", serveIndex(httpSrvOpt, rootIndexHTML, fs))
	}
}

// servePage answers with one preloaded page, never cached.
func servePage(page []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}
}

// Serves index.html in case the requested file isn't found (or some other os.Stat error)
func serveIndex(opt options.HttpServerOpt, indexHTML []byte, serve http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		requestedFile := path.Join(
			// could be relative path
			opt.WebappBaseDir,
			strings.TrimPrefix(r.URL.Path, opt.BaseUrl),
		)

		f, err := os.Stat(requestedFile)
		// When file does not exist or is a directory, serve app's index
		if os.IsNotExist(err) || f.IsDir() || strings.HasSuffix(r.URL.String(), "/") {
			// Make sure index is not cached
			// In the big scheme of things, this couple of kilobytes does not make any difference
			// and it's really important that users get fresh index files on each full refresh
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(indexHTML)
			return
		} else if err == nil {
			// Serve the file requested
			serve.ServeHTTP(w, r)
			return
		}

		logger.Default().Error(
			"failed to serve static file",
			zap.Error(err),
			zap.Stringer("url", r.URL),
		)

		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func serveConfig(r chi.Router, config webappConfig) {
	r.Get(options.CleanBase(config.appUrl, "config.js"), func(w http.ResponseWriter, r *http.Request) {

		// Assure the content-type
		// The presence of the X-Content-Type-Options: nosniff header breaks web applications
		w.Header().Add("Content-Type", "text/javascript")

		const line = "window.%s = '%s';\n"
		_, _ = fmt.Fprintf(w, line, "HumanAPI", config.apiBaseUrl)
		_, _ = fmt.Fprintf(w, line, "HumanAuth", config.authBaseUrl)
		_, _ = fmt.Fprintf(w, line, "HumanWebapp", config.webappBaseUrl)
		if len(config.discoveryApiBaseUrl) > 0 {
			_, _ = fmt.Fprintf(w, line, "HumanDiscoveryAPI", config.discoveryApiBaseUrl)
		}
		if len(config.sentryUrl) > 0 {
			_, _ = fmt.Fprintf(w, line, "SentryDSN", config.sentryUrl)
		}
	})

	MountSiteAssets(r, config.appUrl)
}

// MountSiteAssets serves the webapp's custom.css and code-snippets.js under
// base. The server hosting the webapp mounts them beside it; without that, they
// are still served for a dev server that proxies them here.
func MountSiteAssets(r chi.Router, base string) {
	r.Get(options.CleanBase(base, "custom.css"), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/css")

		stylesheet := service.FetchCSS()

		_, _ = fmt.Fprint(w, stylesheet)
	})

	// serve code-snippets.js
	r.Get(options.CleanBase(base, "code-snippets.js"), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/javascript")

		codeSnippets := service.CurrentSettings.CodeSnippets

		// Each snippet is parsed on its own, so one left unclosed ends with it.
		var scriptsAttrs []scriptAttrs
		for _, snippet := range codeSnippets {
			if !snippet.Enabled {
				continue
			}

			doc, err := html.Parse(strings.NewReader(snippet.Script))
			if err != nil {
				logger.Default().Error("could not parse a code snippet", zap.String("id", snippet.ID), zap.Error(err))
				http.Error(w, "could not load the code snippets", http.StatusInternalServerError)
				return
			}

			scriptsAttrs = append(scriptsAttrs, traverseScriptsNode(doc)...)
		}

		//create a javascript array of objects
		snippetScriptsJson, err := json.Marshal(scriptsAttrs)
		if err != nil {
			logger.Default().Error("could not encode the code snippets", zap.Error(err))
			http.Error(w, "could not load the code snippets", http.StatusInternalServerError)
			return
		}

		jsScripts := fmt.Sprintf(
			`
const snippetScripts = %s;

// Adds the scripts one at a time, in order. An external script the browser
// will fetch, and that is not async, is waited for (loaded or failed) before
// the next one is added.
(function () {
	const runs = s =>
		!("nomodule" in s) &&
		(!s.type || s.type === "module" || /^(text|application)\/(x-)?(java|ecma)script$/i.test(s.type));

	const add = i => {
		if (snippetScripts === null || i >= snippetScripts.length) return;

		const s = snippetScripts[i];
		const el = document.createElement("script");
		Object.keys(s).forEach(k => {
			if (k === "content") {
				el.textContent = s[k];
			} else {
				el.setAttribute(k, s[k]);
			}
		});

		const waits = "src" in s && !("async" in s) && runs(s);
		if (waits) {
			el.addEventListener("load", () => add(i + 1), { once: true });
			el.addEventListener("error", () => add(i + 1), { once: true });
		}

		document.head.appendChild(el);
		if (!waits) add(i + 1);
	};

	add(0);
})();
`, string(snippetScriptsJson))

		_, _ = fmt.Fprint(w, jsScripts)
	})
}

// Reads and modifies index HTML for the webapp
//
// It replaces value for href in <base> tag with the virtual location of the web app
// This is controlled with HTTP_WEBAPP_BASE_URL
func modifyIndexHTML(app, dir, baseHref string) ([]byte, error) {
	return modifyPageHTML(app, "index.html", dir, baseHref)
}

func modifyPageHTML(app, name, dir, baseHref string) ([]byte, error) {
	if fh, err := os.Open(path.Join(dir, app, name)); err != nil {
		return nil, err
	} else if buf, err := io.ReadAll(fh); err != nil {
		return nil, err
	} else {
		return replaceBaseHrefPlaceholder(buf, app, baseHref), nil
	}
}

func replaceBaseHrefPlaceholder(buf []byte, app, baseHref string) []byte {
	var (
		base = strings.TrimSuffix(options.CleanBase(baseHref, app), "/") + "/"

		warning     = []byte(`<!-- Error! Could not locate or modify <base> tag, your webapp might misbehave -->`)
		replacement = []byte(fmt.Sprintf(`<base href="%s" />`, base))
		fixed       = baseHrefMatcher.ReplaceAll(buf, replacement)
	)

	if bytes.Equal(buf, fixed) {
		return append(buf, warning...)
	}

	return fixed
}

func traverseScriptsNode(n *html.Node) []scriptAttrs {
	var scripts []scriptAttrs

	if n.Type == html.ElementNode && n.Data == "script" {
		script := scriptAttrs{}
		for _, attr := range n.Attr {
			k := attr.Key
			switch k {
			case "src", "integrity", "crossorigin", "async", "defer",
				"type", "nomodule", "referrerpolicy", "nonce", "id":
				script[k] = attr.Val
			default:
				if strings.HasPrefix(k, "data-") {
					script[k] = attr.Val
				}
			}
		}

		if n.FirstChild != nil {
			script["content"] = n.FirstChild.Data
		}

		scripts = append(scripts, script)
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		childScripts := traverseScriptsNode(c)
		scripts = append(scripts, childScripts...)
	}

	return scripts
}
