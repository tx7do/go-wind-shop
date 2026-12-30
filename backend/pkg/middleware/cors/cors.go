package cors

import (
	"net/http"
	"slices"
	"strings"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

// Wrap wraps an http.Handler with CORS handling derived from cfg.
// Workaround for kratos-bootstrap/rpc where the pprof Filter overwrites the CORS Filter.
func Wrap(cfg *conf.Server_REST_CORS, next http.Handler) http.Handler {
	if cfg == nil {
		return next
	}
	origins := cfg.GetOrigins()
	allowAnyOrigin := slices.Contains(origins, "*")
	allowMethods := strings.Join(cfg.GetMethods(), ", ")
	allowHeaders := strings.Join(cfg.GetHeaders(), ", ")
	allowCreds := cfg.GetAllowCredentials()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			allowed := allowAnyOrigin || slices.Contains(origins, origin)
			if allowed {
				if allowAnyOrigin && !allowCreds {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				} else {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Add("Vary", "Origin")
				}
				if allowMethods != "" {
					w.Header().Set("Access-Control-Allow-Methods", allowMethods)
				}
				if allowHeaders != "" {
					w.Header().Set("Access-Control-Allow-Headers", allowHeaders)
				}
				if allowCreds {
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
