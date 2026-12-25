package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
)

type mockPointsLedgerClient struct {
	catalogV1.PointsLedgerServiceClient
	balReq      *catalogV1.GetUserPointsBalanceRequest
	exchangeReq *catalogV1.ExchangePointsForCouponRequest
	checkInReq  *catalogV1.CheckInRequest
	statusReq   *catalogV1.GetCheckInStatusRequest
}

func (m *mockPointsLedgerClient) GetUserPointsBalance(_ context.Context, in *catalogV1.GetUserPointsBalanceRequest, _ ...grpc.CallOption) (*catalogV1.GetUserPointsBalanceResponse, error) {
	m.balReq = in
	return &catalogV1.GetUserPointsBalanceResponse{Balance: 100}, nil
}

func (m *mockPointsLedgerClient) ExchangePointsForCoupon(_ context.Context, in *catalogV1.ExchangePointsForCouponRequest, _ ...grpc.CallOption) (*catalogV1.ExchangePointsForCouponResponse, error) {
	m.exchangeReq = in
	return &catalogV1.ExchangePointsForCouponResponse{}, nil
}

func (m *mockPointsLedgerClient) CheckIn(_ context.Context, in *catalogV1.CheckInRequest, _ ...grpc.CallOption) (*catalogV1.CheckInResponse, error) {
	m.checkInReq = in
	return &catalogV1.CheckInResponse{Awarded: 5}, nil
}

func (m *mockPointsLedgerClient) GetCheckInStatus(_ context.Context, in *catalogV1.GetCheckInStatusRequest, _ ...grpc.CallOption) (*catalogV1.GetCheckInStatusResponse, error) {
	m.statusReq = in
	return &catalogV1.GetCheckInStatusResponse{}, nil
}

type mockMemberTierClient struct {
	catalogV1.MemberTierServiceClient
	tierReq *catalogV1.GetUserTierInfoRequest
}

func (m *mockMemberTierClient) GetUserTierInfo(_ context.Context, in *catalogV1.GetUserTierInfoRequest, _ ...grpc.CallOption) (*catalogV1.GetUserTierInfoResponse, error) {
	m.tierReq = in
	return &catalogV1.GetUserTierInfoResponse{}, nil
}

func TestAppPointsAndMemberTier_EnforceOperatorUserId(t *testing.T) {
	unauth := context.Background()
	authCtx := newAuthedCtx(88, 0)

	pMock := &mockPointsLedgerClient{}
	pSvc := &PointsService{pointsLedgerServiceClient: pMock}

	_, err := pSvc.GetMyPointsBalance(unauth, &catalogV1.GetUserPointsBalanceRequest{UserId: 999})
	assert.Error(t, err)
	_, err = pSvc.ListMyPointsLedgers(unauth, nil)
	assert.Error(t, err)
	_, err = pSvc.ExchangePointsForCoupon(unauth, &catalogV1.ExchangePointsForCouponRequest{UserId: 999, CouponTemplateId: 5})
	assert.Error(t, err)
	_, err = pSvc.CheckIn(unauth, &catalogV1.CheckInRequest{UserId: 999})
	assert.Error(t, err)
	_, err = pSvc.GetCheckInStatus(unauth, &catalogV1.GetCheckInStatusRequest{UserId: 999})
	assert.Error(t, err)

	_, err = pSvc.GetMyPointsBalance(authCtx, &catalogV1.GetUserPointsBalanceRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(88), pMock.balReq.GetUserId())

	_, err = pSvc.ExchangePointsForCoupon(authCtx, &catalogV1.ExchangePointsForCouponRequest{UserId: 999, CouponTemplateId: 5})
	require.NoError(t, err)
	assert.Equal(t, int64(88), pMock.exchangeReq.GetUserId())
	assert.Equal(t, int64(5), pMock.exchangeReq.GetCouponTemplateId())

	_, err = pSvc.CheckIn(authCtx, &catalogV1.CheckInRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(88), pMock.checkInReq.GetUserId())

	_, err = pSvc.GetCheckInStatus(authCtx, &catalogV1.GetCheckInStatusRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(88), pMock.statusReq.GetUserId())

	tMock := &mockMemberTierClient{}
	tSvc := &MemberTierService{memberTierServiceClient: tMock}
	_, err = tSvc.GetMyTierInfo(unauth, &catalogV1.GetUserTierInfoRequest{UserId: 999})
	assert.Error(t, err)
	_, err = tSvc.GetMyTierInfo(authCtx, &catalogV1.GetUserTierInfoRequest{UserId: 999})
	require.NoError(t, err)
	assert.Equal(t, int64(88), tMock.tierReq.GetUserId())
}
