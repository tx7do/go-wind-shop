package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func TestWrap(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// nil config passes through
	rec := httptest.NewRecorder()
	Wrap(nil, okHandler).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusOK, rec.Code)

	// wildcard without credentials
	h := Wrap(&conf.Server_REST_CORS{
		Origins: []string{"*"},
		Methods: []string{"GET", "POST"},
		Headers: []string{"Authorization"},
	}, okHandler)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "GET, POST", rec.Header().Get("Access-Control-Allow-Methods"))
	assert.Equal(t, "Authorization", rec.Header().Get("Access-Control-Allow-Headers"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))

	// specific origin with credentials + preflight OPTIONS
	hCreds := Wrap(&conf.Server_REST_CORS{
		Origins:          []string{"https://app.example.com"},
		Methods:          []string{"GET"},
		Headers:          []string{"Content-Type"},
		AllowCredentials: true,
	}, okHandler)
	reqOpt := httptest.NewRequest(http.MethodOptions, "/", nil)
	reqOpt.Header.Set("Origin", "https://app.example.com")
	rec = httptest.NewRecorder()
	hCreds.ServeHTTP(rec, reqOpt)
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "https://app.example.com", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "Origin", rec.Header().Get("Vary"))
	assert.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))

	// disallowed origin
	reqBad := httptest.NewRequest(http.MethodGet, "/", nil)
	reqBad.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	hCreds.ServeHTTP(rec, reqBad)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
}
