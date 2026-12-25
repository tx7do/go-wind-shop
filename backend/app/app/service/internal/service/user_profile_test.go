package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
)

type mockAppUserClient struct {
	identityV1.UserServiceClient
	updateReq *identityV1.UpdateUserRequest
}

func (m *mockAppUserClient) Update(_ context.Context, in *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	m.updateReq = in
	return &emptypb.Empty{}, nil
}

// Regression test for BUG-49: UpdateUser must strip privilege/ownership fields
// (roleIds, roles, tenantId, status, orgUnitId, positionId) and guard nil req.
func TestAppUserProfileService_UpdateUserPrivilegeEscalationBlocked(t *testing.T) {
	mock := &mockAppUserClient{}
	svc := &UserProfileService{userServiceClient: mock}
	ctx := newAuthedCtx(42, 3)

	_, err := svc.UpdateUser(ctx, nil)
	assert.Error(t, err)
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{})
	assert.Error(t, err)

	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Id: 999,
		Data: &identityV1.User{
			Id:          trans.Ptr(int64(999)),
			Nickname:    trans.Ptr("Alice"),
			TenantId:    trans.Ptr(int64(0)),
			Status:      identityV1.User_NORMAL.Enum(),
			RoleId:      trans.Ptr(int64(1)),
			RoleIds:     []int64{1, 2},
			Roles:       []string{"super:admin"},
			OrgUnitId:   trans.Ptr(int64(1)),
			OrgUnitIds:  []int64{1},
			PositionId:  trans.Ptr(int64(1)),
			PositionIds: []int64{1},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "role_ids", "roles", "tenant_id", "status"}},
	})
	require.NoError(t, err)

	got := mock.updateReq
	assert.Equal(t, int64(42), got.GetId())
	assert.Equal(t, int64(42), got.Data.GetId())
	assert.Equal(t, "Alice", got.Data.GetNickname())
	assert.Nil(t, got.Data.TenantId)
	assert.Nil(t, got.Data.Status)
	assert.Nil(t, got.Data.RoleId)
	assert.Empty(t, got.Data.RoleIds)
	assert.Empty(t, got.Data.Roles)
	assert.Nil(t, got.Data.OrgUnitId)
	assert.Empty(t, got.Data.OrgUnitIds)
	assert.Nil(t, got.Data.PositionId)
	assert.Empty(t, got.Data.PositionIds)
	assert.Equal(t, []string{"nickname", "updated_by"}, got.UpdateMask.GetPaths())
}
