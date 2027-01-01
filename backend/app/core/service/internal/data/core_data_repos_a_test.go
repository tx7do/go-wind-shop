package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
)

func TestTenantRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewTenantRepo(env.bctx, env.entClient)

	_, err := repo.Create(env.ctx, nil)
	assert.Error(t, err)
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))
	_, err = repo.Get(env.ctx, nil)
	assert.Error(t, err)

	created, err := repo.Create(env.ctx, &identityV1.Tenant{
		Name:   trans.String("Acme Shop"),
		Code:   trans.String("acme"),
		Domain: trans.String("acme.example.com"),
		Status: identityV1.Tenant_ON.Enum(),
		Type:   identityV1.Tenant_PAID.Enum(),
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	tid := created.GetId()
	assert.Greater(t, tid, int64(0))

	exists, err := repo.IsExist(env.ctx, tid)
	require.NoError(t, err)
	assert.True(t, exists)

	exResp, err := repo.TenantExists(env.ctx, &identityV1.TenantExistsRequest{Code: "acme", Name: "Acme Shop"})
	require.NoError(t, err)
	assert.True(t, exResp.GetExist())

	got, err := repo.Get(env.ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tid}})
	require.NoError(t, err)
	assert.Equal(t, "Acme Shop", got.GetName())

	gotByCode, err := repo.Get(env.ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "acme"}})
	require.NoError(t, err)
	assert.Equal(t, tid, gotByCode.GetId())

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(1), list.GetTotal())

	cnt, err := repo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	byIds, err := repo.ListTenantsByIds(env.ctx, []int64{tid})
	require.NoError(t, err)
	assert.Len(t, byIds, 1)

	byIdsEmpty, err := repo.ListTenantsByIds(env.ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, byIdsEmpty)

	err = repo.Update(env.ctx, &identityV1.UpdateTenantRequest{
		Id:         tid,
		Data:       &identityV1.Tenant{Id: trans.Ptr(tid), Name: trans.String("Acme Shop v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	got2, err := repo.Get(env.ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tid}})
	require.NoError(t, err)
	assert.Equal(t, "Acme Shop v2", got2.GetName())

	tx, done, err := repo.BeginTx(env.ctx)
	require.NoError(t, err)
	err = repo.AssignTenantAdmin(env.ctx, tx, tid, 99)
	done(err)
	require.NoError(t, err)

	err = repo.Delete(env.ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: tid}})
	require.NoError(t, err)
}

func TestOrgUnitRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewOrgUnitRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))
	_, err := repo.Get(env.ctx, nil)
	assert.Error(t, err)

	err = repo.Create(env.ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.String("Engineering"),
			Code:     trans.String("eng"),
			Status:   identityV1.OrgUnit_ON.Enum(),
		},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	id := list.GetItems()[0].GetId()

	cnt, err := repo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	exists, err := repo.IsExist(env.ctx, id)
	require.NoError(t, err)
	assert.True(t, exists)

	got, err := repo.Get(env.ctx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Engineering", got.GetName())

	byIds, err := repo.ListOrgUnitsByIds(env.ctx, []int64{id})
	require.NoError(t, err)
	assert.Len(t, byIds, 1)

	// Child org unit exercises parent path logic
	err = repo.Create(env.ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.String("Backend"),
			Code:     trans.String("be"),
			ParentId: trans.Ptr(id),
			Status:   identityV1.OrgUnit_ON.Enum(),
		},
	})
	require.NoError(t, err)

	err = repo.Update(env.ctx, &identityV1.UpdateOrgUnitRequest{
		Data:       &identityV1.OrgUnit{Id: trans.Ptr(id), Name: trans.String("Eng Updated")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = repo.Delete(env.ctx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestPositionRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewPositionRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))
	_, err := repo.Get(env.ctx, nil)
	assert.Error(t, err)

	err = repo.Create(env.ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{
			TenantId: trans.Ptr(int64(1)),
			Name:     trans.String("Staff Engineer"),
			Code:     trans.String("staff_eng"),
			Status:   identityV1.Position_ON.Enum(),
		},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	id := list.GetItems()[0].GetId()

	cnt, err := repo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	exists, err := repo.IsExist(env.ctx, id)
	require.NoError(t, err)
	assert.True(t, exists)

	got, err := repo.Get(env.ctx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Staff Engineer", got.GetName())

	byIds, err := repo.ListPositionByIds(env.ctx, []int64{id})
	require.NoError(t, err)
	assert.Len(t, byIds, 1)

	err = repo.Update(env.ctx, &identityV1.UpdatePositionRequest{
		Data:       &identityV1.Position{Id: trans.Ptr(id), Name: trans.String("Principal Engineer")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = repo.Delete(env.ctx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestApiRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewApiRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))
	_, err := repo.Get(env.ctx, nil)
	assert.Error(t, err)
	assert.NoError(t, repo.BatchCreate(env.ctx, nil))

	err = repo.Create(env.ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation:   trans.String("CreateOrder"),
			Path:        trans.String("/api/v1/orders"),
			Method:      trans.String("POST"),
			Module:      trans.String("order"),
			Description: trans.String("create order"),
		},
	})
	require.NoError(t, err)

	err = repo.BatchCreate(env.ctx, []*permissionV1.Api{
		{Operation: trans.String("GetOrder"), Path: trans.String("/api/v1/orders/{id}"), Method: trans.String("GET"), Module: trans.String("order")},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 2)
	id := list.GetItems()[0].GetId()

	cnt, err := repo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, uint64(2), uint64(cnt.GetCount()))

	got, err := repo.Get(env.ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.NotEmpty(t, got.GetPath())

	err = repo.Update(env.ctx, &permissionV1.UpdateApiRequest{
		Data:       &permissionV1.Api{Id: trans.Ptr(id), Description: trans.String("updated")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"description"}},
	})
	require.NoError(t, err)

	err = repo.Delete(env.ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestNotificationTemplateRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewNotificationTemplateRepo(env.bctx, env.entClient)

	_, err := repo.Create(env.ctx, nil, 1)
	assert.Error(t, err)
	_, err = repo.Create(env.ctx, &notifyV1.NotificationTemplate{}, 1)
	assert.Error(t, err)

	id, err := repo.Create(env.ctx, &notifyV1.NotificationTemplate{
		Name:            trans.String("Order Paid"),
		Code:            trans.String("order_paid"),
		TitleTemplate:   trans.String("Order Paid"),
		ContentTemplate: trans.String("Your order is paid"),
		IsEnabled:       trans.Bool(true),
	}, 1)
	require.NoError(t, err)
	assert.Greater(t, id, int64(0))

	// Duplicate code rejected
	_, err = repo.Create(env.ctx, &notifyV1.NotificationTemplate{Code: trans.String("order_paid")}, 1)
	assert.Error(t, err)

	got, err := repo.Get(env.ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "order_paid", got.GetCode())

	gotCode, err := repo.GetByCode(env.ctx, "order_paid")
	require.NoError(t, err)
	assert.Equal(t, id, gotCode.GetId())

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	updated, err := repo.Update(env.ctx, &notifyV1.UpdateNotificationTemplateRequest{
		Id:         id,
		Data:       &notifyV1.NotificationTemplate{Id: trans.Ptr(id), TitleTemplate: trans.String("Order Paid v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"title_template"}},
	}, 2)
	require.NoError(t, err)
	assert.Equal(t, "Order Paid v2", updated.GetTitleTemplate())

	require.NoError(t, repo.Delete(env.ctx, id))
}

func TestNotificationRuleRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewNotificationRuleRepo(env.bctx, env.entClient)

	_, err := repo.Create(env.ctx, nil, 1)
	assert.Error(t, err)

	id, err := repo.Create(env.ctx, &notifyV1.NotificationRule{
		EventType: notifyV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Bool(true),
		IsEnabled: trans.Bool(true),
		Remark:    trans.String("alert rule"),
	}, 1)
	require.NoError(t, err)
	assert.Greater(t, id, int64(0))

	cnt, err := repo.Count(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	got, err := repo.Get(env.ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "alert rule", got.GetRemark())

	gotEv, err := repo.GetByEventType(env.ctx, notifyV1.EventType_INTERNAL_MESSAGE)
	require.NoError(t, err)
	assert.Equal(t, id, gotEv.GetId())

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	updated, err := repo.Update(env.ctx, &notifyV1.UpdateNotificationRuleRequest{
		Id:         id,
		Data:       &notifyV1.NotificationRule{Id: trans.Ptr(id), Remark: trans.String("Rule v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"remark"}},
	}, 2)
	require.NoError(t, err)
	assert.Equal(t, "Rule v2", updated.GetRemark())

	require.NoError(t, repo.Delete(env.ctx, id))
}

func TestDictTypeAndEntryRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	i18nRepo := NewDictEntryI18nRepo(env.bctx, env.entClient)
	entryRepo := NewDictEntryRepo(env.bctx, env.entClient, i18nRepo)
	typeRepo := NewDictTypeRepo(env.bctx, env.entClient, entryRepo)

	assert.Error(t, typeRepo.Create(env.ctx, nil))
	assert.Error(t, entryRepo.Create(env.ctx, nil))

	err := typeRepo.Create(env.ctx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{
			TypeCode:  trans.String("order_status"),
			TypeName:  trans.String("Order Status"),
			IsEnabled: trans.Bool(true),
		},
	})
	require.NoError(t, err)

	types, err := typeRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, types.GetItems(), 1)
	typeID := types.GetItems()[0].GetId()

	gotType, err := typeRepo.Get(env.ctx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: typeID}})
	require.NoError(t, err)
	assert.Equal(t, "order_status", gotType.GetTypeCode())

	err = typeRepo.Update(env.ctx, &dictV1.UpdateDictTypeRequest{
		Id:         typeID,
		Data:       &dictV1.DictType{Id: trans.Ptr(typeID), TypeName: trans.String("Order Status v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"type_name"}},
	})
	require.NoError(t, err)

	err = entryRepo.Create(env.ctx, &dictV1.CreateDictEntryRequest{
		Data: &dictV1.DictEntry{
			TypeId:     trans.Ptr(typeID),
			EntryValue: trans.String("paid"),
			IsEnabled:  trans.Bool(true),
			SortOrder:  trans.Uint32(1),
		},
	})
	require.NoError(t, err)

	entries, err := entryRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, entries.GetItems(), 1)
	entryID := entries.GetItems()[0].GetId()

	gotEntry, err := entryRepo.Get(env.ctx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Id{Id: entryID}})
	require.NoError(t, err)
	assert.Equal(t, "paid", gotEntry.GetEntryValue())

	err = entryRepo.Update(env.ctx, &dictV1.UpdateDictEntryRequest{
		Id:         entryID,
		Data:       &dictV1.DictEntry{Id: trans.Ptr(entryID), EntryValue: trans.String("shipped")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"entry_value"}},
	})
	require.NoError(t, err)

	require.NoError(t, entryRepo.Delete(env.ctx, entryID))
	require.NoError(t, typeRepo.Delete(env.ctx, typeID))
}

func TestCommentRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewCommentRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))

	err := repo.Create(env.ctx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			ContentType: commentV1.Comment_CONTENT_TYPE_PRODUCT.Enum(),
			ObjectId:    trans.Ptr(int64(10)),
			Content:     trans.String("Great product!"),
			Rating:      trans.Uint32(5),
			Status:      commentV1.Comment_STATUS_APPROVED.Enum(),
			CreatedBy:   trans.Ptr(int64(20)),
		},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}, false)
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	id := list.GetItems()[0].GetId()

	got, err := repo.Get(env.ctx, &commentV1.GetCommentRequest{QueryBy: &commentV1.GetCommentRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Great product!", got.GetContent())

	rating, err := repo.GetProductRating(env.ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), rating.GetCount())

	reviews, err := repo.ListApprovedCommentsForProduct(env.ctx, 10, 5)
	require.NoError(t, err)
	assert.Len(t, reviews, 1)

	err = repo.Update(env.ctx, &commentV1.UpdateCommentRequest{
		Id:         id,
		Data:       &commentV1.Comment{Id: trans.Ptr(id), Content: trans.String("Updated review")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"content"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: id}}))
}
