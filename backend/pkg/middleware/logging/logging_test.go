package logging

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
)

func TestLoggingUtils(t *testing.T) {
	// getClientRealIP
	assert.Equal(t, "", getClientRealIP(nil))
	assert.Equal(t, "", ClientRealIP(nil))
	assert.Equal(t, "", ClientIPFromContext(nil))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(HeaderKeyXForwardedFor, "invalid, 203.0.113.10, 10.0.0.1")
	assert.Equal(t, "203.0.113.10", getClientRealIP(req))
	assert.Equal(t, "203.0.113.10", ClientRealIP(req))
	assert.Equal(t, "203.0.113.10", ClientIPFromContext(req))

	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.Header.Set(HeaderKeyXRealIP, "198.51.100.5")
	assert.Equal(t, "198.51.100.5", getClientRealIP(req2))

	req3 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req3.RemoteAddr = "192.0.2.9:8080"
	assert.Equal(t, "192.0.2.9", getClientRealIP(req3))

	// getRequestId
	assert.Equal(t, "", getRequestId(nil))
	reqID := httptest.NewRequest(http.MethodGet, "/", nil)
	reqID.Header.Set(HeaderKeyXRequestID, "req-1")
	assert.Equal(t, "req-1", getRequestId(reqID))
	reqID.Header.Del(HeaderKeyXRequestID)
	reqID.Header.Set(HeaderKeyXCorrelationID, "corr-1")
	assert.Equal(t, "corr-1", getRequestId(reqID))
	reqID.Header.Del(HeaderKeyXCorrelationID)
	reqID.Header.Set(HeaderKeyXFcRequestID, "fc-1")
	assert.Equal(t, "fc-1", getRequestId(reqID))
	reqID.Header.Del(HeaderKeyXFcRequestID)
	assert.NotEmpty(t, getRequestId(reqID))

	// getClientID
	assert.Equal(t, "", getClientID(nil, nil))
	reqCID := httptest.NewRequest(http.MethodGet, "/", nil)
	assert.Equal(t, "", getClientID(reqCID, nil))
	cid := "cid-from-token"
	assert.Equal(t, cid, getClientID(reqCID, &authenticationV1.UserTokenPayload{ClientId: &cid}))
	reqCID.Header.Set(HeaderKeyXClientIP, "cid-from-header")
	assert.Equal(t, "cid-from-header", getClientID(reqCID, nil))

	// getStatusCode
	code, reason, ok := getStatusCode(nil)
	assert.Equal(t, int64(200), code)
	assert.Equal(t, "", reason)
	assert.True(t, ok)

	code, reason, ok = getStatusCode(errors.Unauthorized("UNAUTH", "bad token"))
	assert.Equal(t, int64(401), code)
	assert.Equal(t, "UNAUTH", reason)
	assert.False(t, ok)

	// parseUsernameFromBytes / extractUsernameFromRequest
	u, err := parseUsernameFromBytes([]byte(`{"username":"alice","password":"secret"}`))
	require.NoError(t, err)
	assert.Equal(t, "alice", u)

	u, err = parseUsernameFromBytes([]byte(`username=bob&password=123`))
	require.NoError(t, err)
	assert.Equal(t, "bob", u)

	_, err = parseUsernameFromBytes([]byte(`no_user_here=1`))
	assert.Error(t, err)

	_, err = extractUsernameFromRequest(nil)
	assert.Error(t, err)

	reqBody := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"username":"charlie"}`))
	u, err = extractUsernameFromRequest(reqBody)
	require.NoError(t, err)
	assert.Equal(t, "charlie", u)
	// body should still be readable
	rest, err := io.ReadAll(reqBody.Body)
	require.NoError(t, err)
	assert.Contains(t, string(rest), "charlie")

	// tokenHash
	h := tokenHash("my-secret-token")
	assert.Len(t, h, 64)

	// generateECDSAKeyPair & encodeDER
	priv, pub, err := generateECDSAKeyPair()
	require.NoError(t, err)
	require.NotNil(t, priv)
	require.NotNil(t, pub)
	r, s, err := ecdsa.Sign(rand.Reader, priv, []byte("hash-bytes"))
	require.NoError(t, err)
	der, err := encodeDER(r, s)
	require.NoError(t, err)
	assert.NotEmpty(t, der)
	assert.Equal(t, byte(0x30), der[0])

	// isPrivateIP
	assert.True(t, isPrivateIP("10.0.0.1"))
	assert.True(t, isPrivateIP("172.16.1.1"))
	assert.True(t, isPrivateIP("192.168.1.1"))
	assert.True(t, isPrivateIP("127.0.0.1"))
	assert.True(t, isPrivateIP("::1"))
	assert.False(t, isPrivateIP("8.8.8.8"))
	assert.False(t, isPrivateIP("not-an-ip"))

	// detectPlatformFromUA
	assert.Equal(t, PlatformOther, detectPlatformFromUA(""))
	assert.Equal(t, PlatformAndroidApp, detectPlatformFromUA("okhttp/4.9.0"))
	assert.Equal(t, PlatformAndroidApp, detectPlatformFromUA("Mozilla/5.0 (Linux; Android 12; wv) com.example.app"))
	assert.Equal(t, PlatformiOSApp, detectPlatformFromUA("Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X)"))
	assert.Equal(t, PlatformDesktopWindows, detectPlatformFromUA("MyApp Electron/22.0 Windows NT 10.0"))
	assert.Equal(t, PlatformDesktopMac, detectPlatformFromUA("MyApp Electron/22.0 Macintosh"))
	assert.Equal(t, PlatformDesktopLinux, detectPlatformFromUA("MyApp Electron/22.0 X11 Linux"))
	assert.Equal(t, PlatformOther, detectPlatformFromUA("MyApp Electron/22.0"))
	assert.Equal(t, PlatformWeb, detectPlatformFromUA("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0"))
	assert.Equal(t, PlatformOther, detectPlatformFromUA("curl/8.0"))

	// httpMethodToAction
	assert.Equal(t, auditV1.OperationAuditLog_READ, httpMethodToAction(http.MethodGet))
	assert.Equal(t, auditV1.OperationAuditLog_CREATE, httpMethodToAction(http.MethodPost))
	assert.Equal(t, auditV1.OperationAuditLog_UPDATE, httpMethodToAction(http.MethodPut))
	assert.Equal(t, auditV1.OperationAuditLog_UPDATE, httpMethodToAction(http.MethodPatch))
	assert.Equal(t, auditV1.OperationAuditLog_DELETE, httpMethodToAction(http.MethodDelete))
	assert.Equal(t, auditV1.OperationAuditLog_OTHER, httpMethodToAction(http.MethodOptions))

	// printUserAgent (smoke test)
	printUserAgent("Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 Mobile")
}

func TestAuditMiddlewaresAndOptions(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	pub := &priv.PublicKey

	var (
		gotAPI   *auditV1.ApiAuditLog
		gotLogin *auditV1.LoginAuditLog
		gotOp    *auditV1.OperationAuditLog
	)

	mw := Server(
		WithLoginOperation("/auth.Service/Login"),
		WithLogoutOperation("/auth.Service/Logout"),
		WithECPrivateKey(priv),
		WithECPublicKey(pub),
		WithWriteApiLogFunc(func(_ context.Context, data *auditV1.ApiAuditLog) error {
			gotAPI = data
			return nil
		}),
		WithWriteLoginLogFunc(func(_ context.Context, data *auditV1.LoginAuditLog) error {
			gotLogin = data
			return nil
		}),
		WithWriteOperationLogFunc(func(_ context.Context, data *auditV1.OperationAuditLog) error {
			gotOp = data
			return nil
		}),
	)

	// Verify Server handles non-http context gracefully
	res, err := mw(func(ctx context.Context, req interface{}) (interface{}, error) {
		return "ok", nil
	})(context.Background(), "req")
	require.NoError(t, err)
	assert.Equal(t, "ok", res)

	// Build a Kratos HTTP server with the logging middleware to get real *khttp.Transport
	srv := khttp.NewServer(khttp.Middleware(mw))
	route := srv.Route("/")
	route.POST("/login", func(ctx khttp.Context) error {
		khttp.SetOperation(ctx, "/auth.Service/Login")
		h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return "logged-in", errors.Unauthorized("BAD_PWD", "wrong password")
		})
		_, err := h(ctx, nil)
		return err
	})
	route.POST("/items", func(ctx khttp.Context) error {
		khttp.SetOperation(ctx, "/items.Service/Create")
		h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return "created", nil
		})
		_, err := h(ctx, nil)
		return err
	})
	route.POST("/logout", func(ctx khttp.Context) error {
		khttp.SetOperation(ctx, "/auth.Service/Logout")
		h := ctx.Middleware(func(ctx context.Context, req interface{}) (interface{}, error) {
			return "bye", nil
		})
		_, err := h(ctx, nil)
		return err
	})

	// 1. Login request (failed) -> triggers LoginAuditLog + OperationAuditLog, skips ApiAuditLog
	req1 := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"username":"alice"}`))
	req1.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req1.Header.Set(HeaderKeyXForwardedFor, "8.8.8.8")
	w1 := httptest.NewRecorder()
	srv.ServeHTTP(w1, req1)

	require.NotNil(t, gotLogin)
	assert.Equal(t, auditV1.LoginAuditLog_LOGIN, gotLogin.GetActionType())
	assert.Equal(t, auditV1.LoginAuditLog_FAILED, gotLogin.GetStatus())
	assert.Equal(t, "alice", gotLogin.GetUsername())
	assert.NotEmpty(t, gotLogin.GetLogHash())
	assert.NotEmpty(t, gotLogin.GetSignature())
	assert.Nil(t, gotAPI)
	require.NotNil(t, gotOp)
	assert.Equal(t, auditV1.OperationAuditLog_CREATE, gotOp.GetAction())
	assert.NotEmpty(t, gotOp.GetLogHash())
	assert.NotEmpty(t, gotOp.GetSignature())

	// 2. Normal API request -> triggers ApiAuditLog + OperationAuditLog
	req2 := httptest.NewRequest(http.MethodPost, "/items", bytes.NewBufferString(`{"name":"book"}`))
	req2.Header.Set("Referer", "https://example.com/list")
	req2.Header.Set("User-Agent", "Mozilla/5.0 (iPad; CPU OS 16_0 like Mac OS X)")
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, req2)

	require.NotNil(t, gotAPI)
	assert.Equal(t, "/items.Service/Create", gotAPI.GetApiOperation())
	assert.True(t, gotAPI.GetSuccess())
	assert.NotEmpty(t, gotAPI.GetLogHash())
	assert.NotEmpty(t, gotAPI.GetSignature())

	// 3. Logout request
	gotLogin = nil
	req3 := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req3.Header.Set(HeaderKeyXForwardedFor, "127.0.0.1")
	w3 := httptest.NewRecorder()
	srv.ServeHTTP(w3, req3)
	require.NotNil(t, gotLogin)
	assert.Equal(t, auditV1.LoginAuditLog_LOGOUT, gotLogin.GetActionType())
	assert.Equal(t, auditV1.LoginAuditLog_SUCCESS, gotLogin.GetStatus())

	// Middleware Name() & nil guards
	loginMW := NewLoginAuditLogMiddleware(nil)
	assert.Equal(t, "LoginAuditLogMiddleware", loginMW.Name())
	loginMW.Handle(context.Background(), nil, nil)

	opMW := NewOperationAuditLogMiddleware(nil)
	assert.Equal(t, "OperationAuditLogMiddleware", opMW.Name())
	opMW.Handle(context.Background(), nil, nil)

	apiMW := NewApiAuditLogMiddleware(&options{})
	assert.Equal(t, "ApiAuditLogMiddleware", apiMW.Name())
	assert.Equal(t, "", apiMW.hashLog(nil))
	assert.Nil(t, apiMW.signature(nil))
	assert.Equal(t, "", NewOperationAuditLogMiddleware(&options{}).hashLog(nil))
	assert.Nil(t, NewOperationAuditLogMiddleware(&options{}).signature(nil))
	assert.Equal(t, "", NewLoginAuditLogMiddleware(&options{}).hashLog(nil))
	assert.Nil(t, NewLoginAuditLogMiddleware(&options{}).signature(nil))

	// Risk scoring & factors edge cases
	lmw := NewLoginAuditLogMiddleware(&options{})
	assert.Equal(t, int64(0), lmw.computeRiskScore(nil))
	assert.Nil(t, lmw.computeRiskFactors(nil))
	assert.Equal(t, auditV1.LoginAuditLog_LOW, lmw.levelFromScore(10))
	assert.Equal(t, auditV1.LoginAuditLog_MEDIUM, lmw.levelFromScore(50))
	assert.Equal(t, auditV1.LoginAuditLog_HIGH, lmw.levelFromScore(90))

	failed := auditV1.LoginAuditLog_FAILED
	empty := ""
	mfaStatus := "FAILED_UNVERIFIED"
	failReason := "incorrect password and mfa failed"
	scoreHigh := uint32(85)
	highLog := &auditV1.LoginAuditLog{
		Status:        &failed,
		IpAddress:     &empty,
		MfaStatus:     &mfaStatus,
		FailureReason: &failReason,
		RiskScore:     &scoreHigh,
	}
	assert.Greater(t, lmw.computeRiskScore(highLog), int64(70))
	factors := lmw.computeRiskFactors(highLog)
	assert.Contains(t, factors, RiskFactorFailedLogin)
	assert.Contains(t, factors, RiskFactorAnonymousLogin)
	assert.Contains(t, factors, RiskFactorIpMissing)
	assert.Contains(t, factors, RiskFactorMfaFailed)
	assert.Contains(t, factors, RiskFactorMfaUnverified)
	assert.Contains(t, factors, RiskFactorPasswordFailure)
	assert.Contains(t, factors, RiskFactorMfaFailureReason)
	assert.Contains(t, factors, RiskFactorHighRiskScore)

	scoreMed := uint32(45)
	privIP := "10.0.0.2"
	medLog := &auditV1.LoginAuditLog{
		IpAddress: &privIP,
		RiskScore: &scoreMed,
	}
	assert.Contains(t, lmw.computeRiskFactors(medLog), RiskFactorInternalIP)
	assert.Contains(t, lmw.computeRiskFactors(medLog), RiskFactorMediumRiskScore)
}
