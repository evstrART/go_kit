package rest

import (
	"net/http"
	"net/http/pprof"
	"strings"
)

// New creates a new middleware handler
func profilingMiddleware(next http.Handler) http.Handler {
	// TODO: may be add fasthttp

	// Set pprof adaptors
	var (
		pprofIndex        = pprof.Index
		pprofCmdline      = pprof.Cmdline
		pprofProfile      = pprof.Profile
		pprofSymbol       = pprof.Symbol
		pprofTrace        = pprof.Trace
		pprofAllocs       = pprof.Handler("allocs").ServeHTTP
		pprofBlock        = pprof.Handler("block").ServeHTTP
		pprofGoroutine    = pprof.Handler("goroutine").ServeHTTP
		pprofHeap         = pprof.Handler("heap").ServeHTTP
		pprofMutex        = pprof.Handler("mutex").ServeHTTP
		pprofThreadcreate = pprof.Handler("threadcreate").ServeHTTP
	)

	// Construct actual prefix
	prefix := "/debug/pprof"
	// Return new handler
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Don't execute middleware if Next returns true

		path := r.URL.Path
		// We are only interested in /debug/pprof routes
		path, found := strings.CutPrefix(path, prefix)
		if !found {
			next.ServeHTTP(w, r)

			return
		}
		// Switch on trimmed path against constant strings
		switch path {
		case "/":
			pprofIndex(w, r)
		case "/cmdline":
			pprofCmdline(w, r)
		case "/profile":
			pprofProfile(w, r)
		case "/symbol":
			pprofSymbol(w, r)
		case "/trace":
			pprofTrace(w, r)
		case "/allocs":
			pprofAllocs(w, r)
		case "/block":
			pprofBlock(w, r)
		case "/goroutine":
			pprofGoroutine(w, r)
		case "/heap":
			pprofHeap(w, r)
		case "/mutex":
			pprofMutex(w, r)
		case "/threadcreate":
			pprofThreadcreate(w, r)
		default:
			// pprof index only works with trailing slash
			if strings.HasSuffix(path, "/") {
				path = strings.TrimRight(path, "/")
			} else {
				path = prefix + "/"
			}

			http.Redirect(w, r, path, http.StatusFound) //nolint:gosec // for profiling
		}
	})
}
