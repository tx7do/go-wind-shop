package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	"go-wind-shop/pkg/constants"
)

func TestStockAlertRepo_FullCoverage(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	repo := NewStockAlertRepo(bCtx, env.entClient)

	// Nil guards
	_, err := repo.List(env.ctx, nil)
	assert.Error(t, err)
	_, err = repo.Get(env.ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, &catalogV1.UpdateStockAlertRequest{Data: &catalogV1.StockAlert{}}))

	// ListAdminUserIDs when no admin roles exist
	ids, err := repo.ListAdminUserIDs(env.ctx)
	require.NoError(t, err)
	assert.Empty(t, ids)

	// Seed admin roles + duplicate user assignment
	rPlat := env.client.Role.Create().SetName("Plat").SetCode(constants.PlatformAdminRoleCode).SaveX(env.ctx)
	rTen := env.client.Role.Create().SetName("Ten").SetCode(constants.TenantAdminRoleCode).SaveX(env.ctx)
	u := env.client.User.Create().SetUsername("adm_sa").SetTenantID(0).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(u.ID).SetRoleID(rPlat.ID).SaveX(env.ctx)
	env.client.UserRole.Create().SetUserID(u.ID).SetRoleID(rTen.ID).SaveX(env.ctx)

	ids, err = repo.ListAdminUserIDs(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{u.ID}, ids)

	// CreateAlertIfNotOpen + dedup
	require.NoError(t, repo.CreateAlertIfNotOpen(env.ctx, 1001, 2, 10))
	require.NoError(t, repo.CreateAlertIfNotOpen(env.ctx, 1001, 1, 10))

	// List with status query filter + extra key
	res, err := repo.List(env.ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"status":"STOCK_ALERT_STATUS_OPEN"}`},
	})
	require.NoError(t, err)
	require.Len(t, res.GetItems(), 1)
	aid := res.GetItems()[0].GetId()

	// Get & Update
	got, err := repo.Get(env.ctx, &catalogV1.GetStockAlertRequest{QueryBy: &catalogV1.GetStockAlertRequest_Id{Id: aid}})
	require.NoError(t, err)
	assert.Equal(t, aid, got.GetId())

	err = repo.Update(env.ctx, &catalogV1.UpdateStockAlertRequest{
		Id:         aid,
		Data:       &catalogV1.StockAlert{Status: trans.Ptr(catalogV1.StockAlert_RESOLVED)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)
}
