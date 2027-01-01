package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestOrgUnitService_CRUDAndCycleGuard(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	orgRepo := data.NewOrgUnitRepo(bCtx, env.entClient)
	userRepo := newTestUserRepo(bCtx, env)
	svc := NewOrgUnitService(bCtx, orgRepo, userRepo)

	_, err := svc.Create(env.ctx, &identityV1.CreateOrgUnitRequest{})
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)

	// Seed a user to test relation enrichment
	u := env.client.User.Create().SetUsername("leader1").SetTenantID(0).SaveX(env.ctx)

	_, err = svc.Create(env.ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:          trans.Ptr("Root Dept"),
			LeaderId:      trans.Ptr(u.ID),
			ContactUserId: trans.Ptr(u.ID),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	rootID := listResp.GetItems()[0].GetId()
	assert.Equal(t, "leader1", listResp.GetItems()[0].GetLeaderName())

	cnt, err := svc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), cnt.GetCount())

	got, err := svc.Get(env.ctx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: rootID}})
	require.NoError(t, err)
	assert.Equal(t, "Root Dept", got.GetName())

	// Create child
	_, err = svc.Create(env.ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:     trans.Ptr("Child Dept"),
			ParentId: trans.Ptr(rootID),
		},
	})
	require.NoError(t, err)
	all, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	var childID int64
	for _, it := range all.GetItems() {
		if it.GetName() == "Child Dept" {
			childID = it.GetId()
		}
		for _, ch := range it.GetChildren() {
			if ch.GetName() == "Child Dept" {
				childID = ch.GetId()
			}
		}
	}
	require.NotZero(t, childID)

	// Setting root's parent to child must trigger cycle error
	_, err = svc.Update(env.ctx, &identityV1.UpdateOrgUnitRequest{
		Id: rootID,
		Data: &identityV1.OrgUnit{
			Id:       trans.Ptr(rootID),
			ParentId: trans.Ptr(childID),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
	})
	assert.Error(t, err)

	// Normal update & delete
	_, err = svc.Update(env.ctx, &identityV1.UpdateOrgUnitRequest{
		Id: childID,
		Data: &identityV1.OrgUnit{
			Id:   trans.Ptr(childID),
			Name: trans.Ptr("Child Dept v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(env.ctx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: childID}})
	require.NoError(t, err)
}
