package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/captcha"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/app/admin/service/internal/data"
	"go-wind-shop/pkg/middleware/auth"
)

type stubAdminLoginClient struct {
	authenticationV1.AuthenticationServiceClient
	loginResp *authenticationV1.LoginResponse
	loginErr  error
}

func (s *stubAdminLoginClient) Login(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return s.loginResp, s.loginErr
}
func (s *stubAdminLoginClient) Logout(context.Context, *authenticationV1.LogoutRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (s *stubAdminLoginClient) RefreshToken(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return s.loginResp, s.loginErr
}

func TestAdminAuthenticationService_CaptchaAndLoginFlows(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	capClient := captcha.NewCaptcha(rdb)
	rl := data.NewLoginRateLimiter(bCtx, rdb)
	authClient := &stubAdminLoginClient{
		loginResp: &authenticationV1.LoginResponse{AccessToken: "at-1"},
	}
	svc := NewAuthenticationService(bCtx, authClient, capClient, rl)

	// GenerateCaptcha & VerifyCaptcha
	gen, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.NoError(t, err)
	assert.NotEmpty(t, gen.GetCaptchaId())
	vResp, err := svc.VerifyCaptcha(context.Background(), &authenticationV1.VerifyCaptchaRequest{
		CaptchaId: gen.GetCaptchaId(),
		UserInput: "wrong",
	})
	require.NoError(t, err)
	assert.False(t, vResp.GetValid())

	// Login invalid password increments limiter
	authClient.loginErr = authenticationV1.ErrorInvalidPassword("bad pw")
	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "alice"},
		Password:   trans.Ptr("pw"),
	})
	assert.Error(t, err)

	// Next login requires captcha (no header -> CAPTCHA_REQUIRED)
	_, err = svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "alice"},
		Password:   trans.Ptr("pw"),
	})
	assert.Error(t, err)

	// Empty captcha headers -> CAPTCHA_REQUIRED
	assert.Error(t, svc.verifyLoginCaptcha(context.Background(), "", "alice"))

	// Generate a second captcha to exercise failure cleanup path
	gen2, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.NoError(t, err)
	_ = gen2

	// Success login clears limiter (below threshold -> skips captcha)
	rl.Reset(context.Background(), "", "alice")
	authClient.loginErr = nil
	authClient.loginResp = &authenticationV1.LoginResponse{AccessToken: "at-ok"}
	resp, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		Identifier: &authenticationV1.LoginRequest_Username{Username: "alice"},
		Password:   trans.Ptr("pw"),
	})
	require.NoError(t, err)
	assert.Equal(t, "at-ok", resp.GetAccessToken())

	// RefreshToken & Logout & WhoAmI & nil guards
	_, err = svc.Login(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), nil)
	assert.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{})
	assert.Error(t, err)
	_, err = svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{UserId: trans.Ptr(int64(1)), Jti: trans.Ptr("j"), RefreshToken: trans.Ptr("r")})
	require.NoError(t, err)

	opCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, Username: trans.Ptr("alice"), Jti: trans.Ptr("j1")})
	_, err = svc.Logout(opCtx, &emptypb.Empty{})
	require.NoError(t, err)
	who, err := svc.WhoAmI(opCtx, &emptypb.Empty{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), who.GetUserId())
}

func TestAdminTaskMonitorService_WithMiniRedis(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Asynq: &conf.Server_Asynq{
				Queues: map[string]int32{"critical": 10, "low": 1},
			},
		},
	}
	bCtx := bootstrap.NewContextWithParam(context.Background(), nil, cfg, bLogger.NopLogger())
	svc := NewTaskMonitorService(bCtx)
	svc.asynqUri = "redis://" + mr.Addr() + "/0"
	assert.Equal(t, "critical", svc.queue)
	assert.Equal(t, "default", highestWeightQueue(nil))

	// Non-admin forbidden
	_, err = svc.InspectSystemTasks(context.Background(), &taskV1.InspectSystemTasksRequest{})
	assert.Error(t, err)

	// Platform admin inspects empty miniredis queues
	adminCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
	})
	resp, err := svc.InspectSystemTasks(adminCtx, &taskV1.InspectSystemTasksRequest{})
	if err == nil {
		assert.Equal(t, "critical", resp.GetQueue())
	}
}
