package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/role"
	"go-wind-shop/pkg/constants"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestCatalogRepos_DeleteAtomicNoDeadlock(t *testing.T) {
	env := newTestEntEnv(t)

	// ProductRepo.Delete
	prodTrans := NewProductTranslationRepo(env.bctx, env.entClient)
	prodRepo := NewProductRepo(env.bctx, env.entClient, prodTrans)
	prod, err := prodRepo.Create(env.ctx, &catalogV1.CreateProductRequest{
		Data: &catalogV1.Product{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.ProductTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Prod")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, prodRepo.Delete(env.ctx, &catalogV1.DeleteProductRequest{QueryBy: &catalogV1.DeleteProductRequest_Id{Id: prod.GetId()}}))
	exists, err := prodRepo.IsExist(env.ctx, prod.GetId())
	require.NoError(t, err)
	assert.False(t, exists)

	// CategoryRepo.Delete
	catTrans := NewCategoryTranslationRepo(env.bctx, env.entClient)
	catRepo := NewCategoryRepo(env.bctx, env.entClient, catTrans)
	cat, err := catRepo.Create(env.ctx, &catalogV1.CreateCategoryRequest{
		Data: &catalogV1.Category{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.CategoryTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Cat")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, catRepo.Delete(env.ctx, &catalogV1.DeleteCategoryRequest{QueryBy: &catalogV1.DeleteCategoryRequest_Id{Id: cat.GetId()}}))
	exists, err = catRepo.IsExist(env.ctx, cat.GetId())
	require.NoError(t, err)
	assert.False(t, exists)

	// BrandRepo.Delete
	brandTrans := NewBrandTranslationRepo(env.bctx, env.entClient)
	brandRepo := NewBrandRepo(env.bctx, env.entClient, brandTrans)
	brand, err := brandRepo.Create(env.ctx, &catalogV1.CreateBrandRequest{
		Data: &catalogV1.Brand{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.BrandTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Brand")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, brandRepo.Delete(env.ctx, &catalogV1.DeleteBrandRequest{QueryBy: &catalogV1.DeleteBrandRequest_Id{Id: brand.GetId()}}))
	exists, err = brandRepo.IsExist(env.ctx, brand.GetId())
	require.NoError(t, err)
	assert.False(t, exists)

	// ProductAttributeRepo.Delete
	attrTrans := NewProductAttributeTranslationRepo(env.bctx, env.entClient)
	attrRepo := NewProductAttributeRepo(env.bctx, env.entClient, attrTrans)
	attr, err := attrRepo.Create(env.ctx, &catalogV1.CreateProductAttributeRequest{
		Data: &catalogV1.ProductAttribute{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.ProductAttributeTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Color")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, attrRepo.Delete(env.ctx, &catalogV1.DeleteProductAttributeRequest{QueryBy: &catalogV1.DeleteProductAttributeRequest_Id{Id: attr.GetId()}}))
	exists, err = attrRepo.IsExist(env.ctx, attr.GetId())
	require.NoError(t, err)
	assert.False(t, exists)

	// ProductAttributeValueRepo.Delete
	valTrans := NewProductAttributeValueTranslationRepo(env.bctx, env.entClient)
	valRepo := NewProductAttributeValueRepo(env.bctx, env.entClient, valTrans)
	val, err := valRepo.Create(env.ctx, &catalogV1.CreateProductAttributeValueRequest{
		Data: &catalogV1.ProductAttributeValue{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.ProductAttributeValueTranslation{
				{LanguageCode: trans.String("en"), DisplayName: trans.String("Red")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, valRepo.Delete(env.ctx, &catalogV1.DeleteProductAttributeValueRequest{QueryBy: &catalogV1.DeleteProductAttributeValueRequest_Id{Id: val.GetId()}}))
	exists, err = valRepo.IsExist(env.ctx, val.GetId())
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestPermissionRepo_DeleteByCodeAndGroupId(t *testing.T) {
	env := newTestEntEnv(t)
	permRepo := NewPermissionRepo(env.bctx, env.entClient, NewPermissionApiRepo(env.bctx, env.entClient), NewPermissionMenuRepo(env.bctx, env.entClient))

	require.NoError(t, permRepo.Create(env.ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.String("P1"),
			Code:    trans.String("perm:code1"),
			GroupId: trans.Ptr(int64(100)),
		},
	}))
	require.NoError(t, permRepo.Delete(env.ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_Code{Code: "perm:code1"},
	}))

	require.NoError(t, permRepo.Create(env.ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.String("P2"),
			Code:    trans.String("perm:code2"),
			GroupId: trans.Ptr(int64(200)),
		},
	}))
	require.NoError(t, permRepo.Delete(env.ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_GroupId{GroupId: 200},
	}))
}

func TestRoleRepo_CreateTenantRoleFromTemplateNoDeadlock(t *testing.T) {
	env := newTestEntEnv(t)
	rolePermRepo := NewRolePermissionRepo(env.bctx, env.entClient)
	permRepo := NewPermissionRepo(env.bctx, env.entClient, NewPermissionApiRepo(env.bctx, env.entClient), NewPermissionMenuRepo(env.bctx, env.entClient))
	roleMetaRepo := NewRoleMetadataRepo(env.bctx, env.entClient)
	userRoleRepo := NewUserRoleRepo(env.bctx, env.entClient)
	roleRepo := NewRoleRepo(env.bctx, env.entClient, rolePermRepo, permRepo, roleMetaRepo, userRoleRepo)

	tplCode := constants.TemplateRoleCodePrefix + constants.TenantAdminRoleCode
	_, err := env.client.Role.Create().
		SetName("Template Tenant Admin").
		SetCode(tplCode).
		SetStatus(role.StatusOn).
		SetIsProtected(true).
		SetTenantID(0).
		Save(env.ctx)
	require.NoError(t, err)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	created, err := roleRepo.CreateTenantRoleFromTemplate(env.ctx, tx, 42, 1)
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("CreateTenantRoleFromTemplate failed: %v", err)
	}
	require.NoError(t, tx.Commit())
	assert.Equal(t, int64(42), created.GetTenantId())
	assert.Equal(t, constants.TenantAdminRoleCode, created.GetCode())
}

func TestMembershipRepo_ListIDsNoDeadlock(t *testing.T) {
	env := newTestEntEnv(t)
	memRoleRepo := NewMembershipRoleRepo(env.bctx, env.entClient)
	memPosRepo := NewMembershipPositionRepo(env.bctx, env.entClient)
	memOrgRepo := NewMembershipOrgUnitRepo(env.bctx, env.entClient)
	memRepo := NewMembershipRepo(env.bctx, env.entClient, memRoleRepo, memPosRepo, memOrgRepo)

	_, err := env.client.Membership.Create().SetUserID(77).SetTenantID(1).Save(env.ctx)
	require.NoError(t, err)

	tenantCtx := viewer.WithContext(env.ctx, appViewer.NewUserViewer(77, 1, 0, "", identityV1.DataScope_ALL))

	roleIDs, err := memRepo.ListMembershipRoleIDs(tenantCtx, 77)
	require.NoError(t, err)
	assert.Empty(t, roleIDs)

	orgIDs, err := memRepo.ListMembershipOrgUnitIDs(tenantCtx, 77)
	require.NoError(t, err)
	assert.Empty(t, orgIDs)

	posIDs, err := memRepo.ListMembershipPositionIDs(tenantCtx, 77)
	require.NoError(t, err)
	assert.Empty(t, posIDs)
}

func TestUserCredentialRepo_UpdateWithoutCredentialType(t *testing.T) {
	env := newTestEntEnv(t)
	credRepo := NewUserCredentialRepo(env.bctx, env.entClient, NewPasswordCrypto())

	require.NoError(t, credRepo.Create(env.ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(1)),
			TenantId:       trans.Ptr(int64(1)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.String("alice_reg"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.String("oldpass123"),
		},
	}))

	existing, err := env.client.UserCredential.Query().First(env.ctx)
	require.NoError(t, err)

	// Updating Credential without specifying CredentialType should inherit existing type.
	require.NoError(t, credRepo.Update(env.ctx, &authenticationV1.UpdateUserCredentialRequest{
		Id: existing.ID,
		Data: &authenticationV1.UserCredential{
			Id:         existing.ID,
			Credential: trans.String("newpass456"),
		},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"credential"}},
	}))
}

func TestShippingAddressRepo_UpdateIsDefaultWithoutUserIdNoDeadlock(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewShippingAddressRepo(env.bctx, env.entClient)

	require.NoError(t, repo.Create(env.ctx, &addressV1.CreateShippingAddressRequest{
		Data: &addressV1.ShippingAddress{
			UserId:         trans.Ptr(int64(10)),
			TenantId:       trans.Ptr(int64(1)),
			RecipientName:  trans.String("A"),
			RecipientPhone: trans.String("13800000001"),
			Region:         trans.String("CN"),
			DetailAddress:  trans.String("Addr 1"),
			IsDefault:      trans.Bool(true),
		},
	}))
	require.NoError(t, repo.Create(env.ctx, &addressV1.CreateShippingAddressRequest{
		Data: &addressV1.ShippingAddress{
			UserId:         trans.Ptr(int64(10)),
			TenantId:       trans.Ptr(int64(1)),
			RecipientName:  trans.String("B"),
			RecipientPhone: trans.String("13800000002"),
			Region:         trans.String("CN"),
			DetailAddress:  trans.String("Addr 2"),
			IsDefault:      trans.Bool(false),
		},
	}))

	addrs, err := env.client.ShippingAddress.Query().All(env.ctx)
	require.NoError(t, err)
	require.Len(t, addrs, 2)
	secondID := addrs[1].ID

	// Must not deadlock when IsDefault=true and UserId is omitted.
	require.NoError(t, repo.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{
		Id: secondID,
		Data: &addressV1.ShippingAddress{
			Id:        trans.Ptr(secondID),
			IsDefault: trans.Bool(true),
		},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"is_default"}},
	}))

	updated, err := env.client.ShippingAddress.Get(env.ctx, secondID)
	require.NoError(t, err)
	require.NotNil(t, updated.IsDefault)
	assert.True(t, *updated.IsDefault)
	first, err := env.client.ShippingAddress.Get(env.ctx, addrs[0].ID)
	require.NoError(t, err)
	require.NotNil(t, first.IsDefault)
	assert.False(t, *first.IsDefault)
}

func TestNotificationRuleRepo_AlignedEnums(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewNotificationRuleRepo(env.bctx, env.entClient)

	cases := []struct {
		ev notifyV1.EventType
		ch notifyV1.Channel
	}{
		{notifyV1.EventType_MONITOR_ALERT, notifyV1.Channel_WEBHOOK},
		{notifyV1.EventType_CHANNEL_TEST_SMS, notifyV1.Channel_SMS},
		{notifyV1.EventType_CHANNEL_TEST_EXT, notifyV1.Channel_EXT},
	}
	for _, tc := range cases {
		id, err := repo.Create(env.ctx, &notifyV1.NotificationRule{
			EventType: tc.ev.Enum(),
			Channel:   tc.ch.Enum(),
			IsEnabled: trans.Bool(true),
		}, 1)
		require.NoError(t, err)
		assert.Greater(t, id, int64(0))
	}
}

func TestInteractionRepo_SystemAdminAllowedOnAdminMethods(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewInteractionRepo(env.bctx, env.entClient)

	// env.ctx uses SystemViewer (tenantId=0, IsSystemContext=true).
	affected, err := repo.PurgeTargetInteractions(env.ctx, interactionV1.TargetType_TARGET_TYPE_COMMENT, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(0), affected)

	affected, err = repo.PurgeUserInteractions(env.ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(0), affected)

	recount, err := repo.ResetCounter(env.ctx, interactionV1.TargetType_TARGET_TYPE_COMMENT, 1, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	assert.Equal(t, int64(0), recount)
}
