package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

// New returns an http.Handler that reverse-proxies requests to target.
func New(target string) http.Handler {
	u, err := url.Parse(target)
	if err != nil {
		log.Fatalf("proxy: invalid target %q: %v", target, err)
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Forwarded-By", "wg-relay")
		rp.ServeHTTP(w, r)
	})
}
