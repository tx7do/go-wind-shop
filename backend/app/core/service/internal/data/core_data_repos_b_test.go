package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	accesskeyV1 "go-wind-shop/api/gen/go/access_key/service/v1"
	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
)

func TestMenuRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewMenuRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))
	_, err := repo.Get(env.ctx, nil)
	assert.Error(t, err)

	err = repo.Create(env.ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name: trans.String("Dashboard"),
			Path: trans.String("/dashboard"),
			Type: permissionV1.Menu_MENU.Enum(),
		},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}, false)
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	id := list.GetItems()[0].GetId()

	tree, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}, true)
	require.NoError(t, err)
	assert.NotEmpty(t, tree.GetItems())

	cnt, err := repo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)

	got, err := repo.Get(env.ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Dashboard", got.GetName())

	err = repo.Update(env.ctx, &permissionV1.UpdateMenuRequest{
		Id:         id,
		Data:       &permissionV1.Menu{Id: trans.Ptr(id), Name: trans.String("Dashboard v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: id}}))
}

func TestShippingAddressRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewShippingAddressRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))

	err := repo.Create(env.ctx, &addressV1.CreateShippingAddressRequest{
		Data: &addressV1.ShippingAddress{
			UserId:         trans.Ptr(int64(1)),
			RecipientName:  trans.String("Alice"),
			RecipientPhone: trans.String("13800138000"),
			Region:         trans.String("ZJ-HZ-XH"),
			DetailAddress:  trans.String("No.1 West Lake"),
			IsDefault:      trans.Bool(true),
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

	got, err := repo.Get(env.ctx, &addressV1.GetShippingAddressRequest{QueryBy: &addressV1.GetShippingAddressRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "Alice", got.GetRecipientName())

	err = repo.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{
		Id:         id,
		Data:       &addressV1.ShippingAddress{Id: trans.Ptr(id), RecipientName: trans.String("Bob")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"recipient_name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &addressV1.DeleteShippingAddressRequest{QueryBy: &addressV1.DeleteShippingAddressRequest_Id{Id: id}}))
}

func TestCouponTemplateRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewCouponTemplateRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))

	err := repo.Create(env.ctx, &couponV1.CreateCouponTemplateRequest{
		Data: &couponV1.CouponTemplate{
			DiscountValue:  trans.Int64(1000),
			MaxRedemptions: trans.Int32(100),
			Currency:       trans.String("CNY"),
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

	got, err := repo.Get(env.ctx, &couponV1.GetCouponTemplateRequest{QueryBy: &couponV1.GetCouponTemplateRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, int64(1000), got.GetDiscountValue())

	err = repo.Update(env.ctx, &couponV1.UpdateCouponTemplateRequest{
		Id:         id,
		Data:       &couponV1.CouponTemplate{Id: trans.Ptr(id), DiscountValue: trans.Int64(2000)},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"discount_value"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &couponV1.DeleteCouponTemplateRequest{QueryBy: &couponV1.DeleteCouponTemplateRequest_Id{Id: id}}))
}

func TestPaymentChannelConfigRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewPaymentChannelConfigRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))

	err := repo.Create(env.ctx, &paymentV1.CreatePaymentChannelConfigRequest{
		Data: &paymentV1.PaymentChannelConfig{
			Name:    trans.String("Alipay Main"),
			Channel: paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE.Enum(),
			Enabled: trans.Bool(true),
			Sandbox: trans.Bool(true),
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

	got, err := repo.Get(env.ctx, &paymentV1.GetPaymentChannelConfigRequest{Id: id})
	require.NoError(t, err)
	assert.Equal(t, "Alipay Main", got.GetName())

	err = repo.Update(env.ctx, &paymentV1.UpdatePaymentChannelConfigRequest{
		Id:         id,
		Data:       &paymentV1.PaymentChannelConfig{Id: trans.Ptr(id), Name: trans.String("Alipay v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &paymentV1.DeletePaymentChannelConfigRequest{Id: id}))
}

func TestAccessKeyRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewAccessKeyRepo(env.bctx, env.entClient)

	created, err := repo.Create(env.ctx, &accesskeyV1.AccessKey{
		Name: trans.String("CI key"),
	}, "ak_test_1", "hash_secret", 1)
	require.NoError(t, err)
	require.NotNil(t, created)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, list.GetItems(), 1)

	got, err := repo.Get(env.ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: created.ID}})
	require.NoError(t, err)
	assert.Equal(t, "CI key", got.GetName())

	err = repo.Update(env.ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id:         created.ID,
		Data:       &accesskeyV1.AccessKey{Id: trans.Ptr(created.ID), Name: trans.String("CI key v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	}, 2)
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &accesskeyV1.DeleteAccessKeyRequest{Id: created.ID}))
}

func TestAiProviderRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	repo := NewAiProviderRepo(env.bctx, env.entClient)

	assert.Error(t, repo.Create(env.ctx, nil))
	assert.Error(t, repo.Update(env.ctx, nil))
	assert.Error(t, repo.Delete(env.ctx, nil))

	err := repo.Create(env.ctx, &aiV1.CreateAiProviderRequest{
		Data: &aiV1.AiProvider{
			Name:      trans.String("OpenAI"),
			BaseUrl:   trans.String("https://api.openai.com/v1"),
			ModelName: trans.String("gpt-4o-mini"),
		},
	})
	require.NoError(t, err)

	list, err := repo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	id := list.GetItems()[0].GetId()

	cnt, err := repo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, uint64(1), uint64(cnt.GetCount()))

	got, err := repo.Get(env.ctx, &aiV1.GetAiProviderRequest{QueryBy: &aiV1.GetAiProviderRequest_Id{Id: id}})
	require.NoError(t, err)
	assert.Equal(t, "OpenAI", got.GetName())

	err = repo.Update(env.ctx, &aiV1.UpdateAiProviderRequest{
		Id:         id,
		Data:       &aiV1.AiProvider{Id: trans.Ptr(id), Name: trans.String("OpenAI v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(env.ctx, &aiV1.DeleteAiProviderRequest{QueryBy: &aiV1.DeleteAiProviderRequest_Id{Id: id}}))
}

func TestInternalMessageCategoryAndLanguageAndDeliveryRepo_CRUD(t *testing.T) {
	env := newTestEntEnv(t)

	catRepo := NewInternalMessageCategoryRepo(env.bctx, env.entClient)
	err := catRepo.Create(env.ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{
			Name:      trans.String("System"),
			Code:      trans.String("sys"),
			IsEnabled: trans.Bool(true),
		},
	})
	require.NoError(t, err)
	cats, err := catRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, cats.GetItems(), 1)
	catID := cats.GetItems()[0].GetId()
	gotCat, err := catRepo.Get(env.ctx, &internalMessageV1.GetInternalMessageCategoryRequest{QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: catID}})
	require.NoError(t, err)
	assert.Equal(t, "System", gotCat.GetName())
	require.NoError(t, catRepo.Delete(env.ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: catID}}))

	langRepo := NewLanguageRepo(env.bctx, env.entClient)
	err = langRepo.Create(env.ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{
			LanguageCode: trans.String("en-US"),
			LanguageName: trans.String("English"),
			NativeName:   trans.String("English"),
			IsEnabled:    trans.Bool(true),
		},
	})
	require.NoError(t, err)
	langs, err := langRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, langs.GetItems(), 1)
	langID := langs.GetItems()[0].GetId()
	gotLang, err := langRepo.Get(env.ctx, &dictV1.GetLanguageRequest{QueryBy: &dictV1.GetLanguageRequest_Id{Id: langID}})
	require.NoError(t, err)
	assert.Equal(t, "en-US", gotLang.GetLanguageCode())
	require.NoError(t, langRepo.Delete(env.ctx, &dictV1.DeleteLanguageRequest{QueryBy: &dictV1.DeleteLanguageRequest_Id{Id: langID}}))

	delRepo := NewNotificationDeliveryRepo(env.bctx, env.entClient)
	createdDel, err := delRepo.Create(env.ctx, &notifyV1.NotificationDelivery{
		EventType: notifyV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notifyV1.Channel_INTERNAL.Enum(),
		Target:    trans.String("u1"),
	})
	require.NoError(t, err)
	gotDel, err := delRepo.Get(env.ctx, createdDel.GetId())
	require.NoError(t, err)
	assert.Equal(t, "u1", gotDel.GetTarget())
	dels, err := delRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, dels.GetItems(), 1)
}
