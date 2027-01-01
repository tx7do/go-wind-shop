package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	kmetadata "github.com/go-kratos/kratos/v2/metadata"
	"github.com/pquerna/otp"
	otpTotp "github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/usermfafactor"
)

func TestTotpGenerateAndValidate(t *testing.T) {
	key, err := otpTotp.Generate(otpTotp.GenerateOpts{
		Issuer:      mfaTotpIssuer,
		AccountName: "uid:1",
	})
	require.NoError(t, err)

	code, err := otpTotp.GenerateCode(key.Secret(), time.Now())
	require.NoError(t, err)

	ok, verr := otpTotp.ValidateCustom(code, key.Secret(), time.Now(), otpTotp.ValidateOpts{
		Period:    30,
		Skew:      mfaTotpSkew,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	require.NoError(t, verr)
	require.True(t, ok)

	ok, verr = otpTotp.ValidateCustom("000000", key.Secret(), time.Now(), otpTotp.ValidateOpts{
		Period:    30,
		Skew:      mfaTotpSkew,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	if verr == nil && ok && code != "000000" {
		t.Fatalf("invalid code accepted")
	}
}

func TestTotpSkewWindow(t *testing.T) {
	key, err := otpTotp.Generate(otpTotp.GenerateOpts{
		Issuer:      mfaTotpIssuer,
		AccountName: "uid:1",
	})
	require.NoError(t, err)

	opts := otpTotp.ValidateOpts{
		Period:    30,
		Skew:      mfaTotpSkew,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	}

	prevCode, err := otpTotp.GenerateCode(key.Secret(), time.Now().Add(-30*time.Second))
	require.NoError(t, err)
	ok, _ := otpTotp.ValidateCustom(prevCode, key.Secret(), time.Now(), opts)
	require.True(t, ok)

	oldCode, err := otpTotp.GenerateCode(key.Secret(), time.Now().Add(-60*time.Second))
	require.NoError(t, err)
	ok, _ = otpTotp.ValidateCustom(oldCode, key.Secret(), time.Now(), opts)
	require.False(t, ok)
}

func TestParseFactorId(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"1", 1, false},
		{"4294967295", 4294967295, false},
		{"4294967296", 4294967296, false},
		{"", 0, true},
		{"abc", 0, true},
		{"9223372036854775808", 0, true},
	}
	for _, c := range cases {
		got, err := parseFactorId(c.in)
		if c.wantErr {
			assert.Error(t, err, "parseFactorId(%q)", c.in)
			continue
		}
		require.NoError(t, err, "parseFactorId(%q)", c.in)
		assert.Equal(t, c.want, got)
	}
}

func TestTotpQrDataUri(t *testing.T) {
	key, err := otpTotp.Generate(otpTotp.GenerateOpts{
		Issuer:      mfaTotpIssuer,
		AccountName: "uid:1",
	})
	require.NoError(t, err)

	uri, err := totpQrDataUri(key)
	require.NoError(t, err)
	const prefix = "data:image/png;base64,"
	if len(uri) <= len(prefix) || uri[:len(prefix)] != prefix {
		t.Fatalf("qr data uri missing png prefix: %s...", fmt.Sprintf("%.40s", uri))
	}

	_, err = totpQrDataUri(nil)
	assert.Error(t, err)
}

func TestMfaMethodToEntity(t *testing.T) {
	m, err := methodToEntity(authenticationV1.MFAMethod_TOTP)
	require.NoError(t, err)
	require.Equal(t, usermfafactor.MethodTotp, m)

	for _, bad := range []authenticationV1.MFAMethod{
		authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED,
		authenticationV1.MFAMethod(99),
	} {
		_, err := methodToEntity(bad)
		require.Error(t, err)
	}
}

func TestMfaIsASCII(t *testing.T) {
	require.True(t, isASCII("plain-ascii-123"))
	require.True(t, isASCII("a\tb"))
	require.False(t, isASCII(""))
	require.False(t, isASCII("caf\xc3\xa9"))
	require.False(t, isASCII("\x80abc"))
}

func TestMfaBuildEnrolledProto(t *testing.T) {
	created := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	lastUsed := created.Add(time.Hour)
	infos := []data.EnrolledFactorInfo{
		{ID: 11, Method: authenticationV1.MFAMethod_TOTP, DisplayName: "Authenticator A", Enabled: true, CreatedAt: &created, LastUsedAt: &lastUsed},
		{ID: 12, Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED, DisplayName: "", Enabled: false, CreatedAt: nil, LastUsedAt: nil},
	}
	out := buildEnrolledProto(infos)
	require.Len(t, out, 2)
	require.Equal(t, "11", out[0].GetId())
	require.Equal(t, authenticationV1.MFAMethod_TOTP, out[0].GetMethod())
	require.Equal(t, "Authenticator A", out[0].GetDisplay())
	require.True(t, out[0].GetEnabled())
	require.Equal(t, timestamppb.New(created), out[0].GetCreatedAt())
	require.Equal(t, timestamppb.New(lastUsed), out[0].GetLastUsedAt())
	require.Equal(t, "12", out[1].GetId())
	require.False(t, out[1].GetEnabled())
	require.Nil(t, out[1].GetCreatedAt())
}

func TestMfaHelpers_ClientIPAndViewerOperator(t *testing.T) {
	assert.Equal(t, "", clientIPFromGRPCContext(context.Background()))
	ctxReal := kmetadata.NewServerContext(context.Background(), kmetadata.New(map[string][]string{"x-real-ip": {"1.2.3.4"}}))
	assert.Equal(t, "1.2.3.4", clientIPFromGRPCContext(ctxReal))
	ctxFwd := kmetadata.NewServerContext(context.Background(), kmetadata.New(map[string][]string{"x-forwarded-for": {"5.6.7.8"}}))
	assert.Equal(t, "5.6.7.8", clientIPFromGRPCContext(ctxFwd))

	info := viewerOperator(context.Background())
	assert.Equal(t, int64(0), info.GetUserId())
	assert.Equal(t, int64(0), info.GetTenantId())
	assert.False(t, info.GetIsPlatformAdmin())

	uCtx := newUserCtx(42, 7)
	info = viewerOperator(uCtx)
	assert.Equal(t, int64(42), info.GetUserId())
	assert.Equal(t, int64(7), info.GetTenantId())
}

func TestMfaService_ManageStatusAndDisable(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	factorRepo := data.NewUserMfaFactorRepo(bCtx, env.entClient)
	svc := NewMfaService(bCtx, factorRepo, nil, nil, nil, nil)

	uCtx := newUserCtx(10, 0)

	// Empty status & list
	st, err := svc.GetMFAStatus(uCtx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	assert.False(t, st.GetEnabled())
	assert.Equal(t, authenticationV1.MFAEnforcement_MFA_NOT_REQUIRED, st.GetEnforcement())

	list, err := svc.ListEnrolledMethods(uCtx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	assert.Empty(t, list.GetItems())

	// Non-TOTP enroll rejected
	_, err = svc.StartEnrollMethod(uCtx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED})
	assert.Error(t, err)
	_, err = svc.ConfirmEnrollMethod(uCtx, &authenticationV1.ConfirmEnrollMethodRequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED})
	assert.Error(t, err)

	// Create factor directly via repo and check status/list/disable/revoke
	fid, err := factorRepo.CreateTotpFactor(env.ctx, 0, 10, "JBSWY3DPEHPK3PXP", "Phone")
	require.NoError(t, err)

	st, err = svc.GetMFAStatus(uCtx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	assert.True(t, st.GetEnabled())
	assert.Equal(t, authenticationV1.MFAEnforcement_MFA_REQUIRED, st.GetEnforcement())
	assert.Len(t, st.GetEnrolled(), 1)

	// Disable for another user without platform admin role -> forbidden
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(int64(99)), Method: authenticationV1.MFAMethod_TOTP.Enum()})
	assert.Error(t, err)

	// Revoke invalid id
	_, err = svc.RevokeMFADevice(uCtx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: "bad"})
	assert.Error(t, err)

	// Disable self by credential id
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{CredentialId: trans.Ptr(fmt.Sprintf("%d", fid))})
	require.NoError(t, err)

	// Disable missing credential id -> not found
	_, err = svc.DisableMFA(uCtx, &authenticationV1.DisableMFARequest{Method: authenticationV1.MFAMethod_TOTP.Enum()})
	assert.Error(t, err)
}
