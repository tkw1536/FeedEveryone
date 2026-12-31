//spellchecker:words httpmw
package httpmw

//spellchecker:words http regexp github gziphandler tdewolff minify html
import (
	"net/http"
	"regexp"

	"github.com/NYTimes/gziphandler"
	"github.com/tdewolff/minify"
	"github.com/tdewolff/minify/css"
	"github.com/tdewolff/minify/html"
	"github.com/tdewolff/minify/js"
	"github.com/tdewolff/minify/svg"
)

var scriptMimeType = regexp.MustCompile("^(application|text)/(x-)?(java|ecma)script$")

// Options configures the HTTP response middleware stack.
type Options struct {
	// Minify enables HTML/CSS/JS/XML (MathML and SVG) minification.
	Minify bool
	// Gzip enables RFC-compliant gzip response compression.
	Gzip bool
	// ExcludeMinify returns true for requests whose responses must not be minified.
	ExcludeMinify func(r *http.Request) bool
}

// Wrap wraps next with optional minification (inner) and gzip compression (outer).
func Wrap(next http.Handler, opts Options) http.Handler {
	handler := next
	if opts.Minify {
		m := minify.New()
		m.AddFunc("text/css", css.Minify)
		m.AddFunc("text/html", html.Minify)
		m.AddFuncRegexp(scriptMimeType, js.Minify)
		m.AddFunc("image/svg+xml", svg.Minify)

		minified := m.Middleware(handler)
		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if opts.ExcludeMinify != nil && opts.ExcludeMinify(r) {
				next.ServeHTTP(w, r)
				return
			}
			minified.ServeHTTP(w, r)
		})
	}
	if opts.Gzip {
		handler = gziphandler.GzipHandler(handler)
	}
	return handler
}
