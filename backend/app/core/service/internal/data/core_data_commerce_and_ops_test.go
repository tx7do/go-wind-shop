package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
	monitorAlertV1 "go-wind-shop/api/gen/go/monitor_alert/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
)

func TestAccessKeyRateLimiter_AndLoginRateLimiter(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	ctx := context.Background()
	bctx := newTestBootstrapContext()

	akRL := NewAccessKeyRateLimiter(bctx, rdb)
	var nilAK *AccessKeyRateLimiter
	locked, _, _, err := nilAK.CheckAndIncr(ctx, "1.1.1.1", "ak1")
	require.NoError(t, err)
	assert.False(t, locked)

	for i := 0; i < accessKeyFailThreshold; i++ {
		locked, _, _, err = akRL.CheckAndIncr(ctx, "1.2.3.4", "ak-test")
		require.NoError(t, err)
		assert.False(t, locked)
	}
	locked, _, retryAfter, err := akRL.CheckAndIncr(ctx, "1.2.3.4", "ak-test")
	require.NoError(t, err)
	assert.True(t, locked)
	assert.Greater(t, retryAfter.Seconds(), float64(0))
	akRL.Reset(ctx, "1.2.3.4", "ak-test")
	locked, _, _, err = akRL.CheckAndIncr(ctx, "1.2.3.4", "ak-test")
	require.NoError(t, err)
	assert.False(t, locked)

	// LoginRateLimiter
	lrl := NewLoginRateLimiter(bctx, rdb)
	assert.NotNil(t, lrl)
	_, _, _, _ = lrl.CheckAndIncr(ctx, "1.2.3.4", "alice")
	lrl.Reset(ctx, "1.2.3.4", "alice")
}

func TestCommerceRepos_CRUD(t *testing.T) {
	env := newSQLiteNativeEnv(t)
	ctx := env.ctx
	paging := &paginationV1.PagingRequest{NoPaging: trans.Bool(true)}

	// FileRepo
	fileRepo := NewFileRepo(env.bctx, env.entClient)
	_, err := fileRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = fileRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = fileRepo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, fileRepo.Update(ctx, nil))
	assert.Error(t, fileRepo.Delete(ctx, nil))
	assert.Equal(t, "0B", fileRepo.formatSize(0))
	assert.Equal(t, "512B", fileRepo.formatSize(512))
	assert.Equal(t, "1.5KB", fileRepo.formatSize(1536))
	fCreated, err := fileRepo.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			FileName:     trans.String("test.png"),
			SaveFileName: trans.String("save.png"),
			Size:         trans.Ptr(uint64(2048)),
			Provider:     storageV1.OSSProvider_LOCAL.Enum(),
		},
	})
	require.NoError(t, err)
	fid := fCreated.GetId()
	fc, err := fileRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, fc)
	fex, err := fileRepo.IsExist(ctx, fid)
	require.NoError(t, err)
	assert.True(t, fex)
	_, err = fileRepo.Get(ctx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: fid}})
	require.NoError(t, err)
	fl, err := fileRepo.List(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(1), fl.GetTotal())
	require.NoError(t, fileRepo.Update(ctx, &storageV1.UpdateFileRequest{
		Id: fid, Data: &storageV1.File{FileName: trans.String("test2.png")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name"}},
	}))
	require.NoError(t, fileRepo.Delete(ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: fid}}))

	// OrderItemRepo
	oiRepo := NewOrderItemRepo(env.bctx, env.entClient)
	_, err = oiRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = oiRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, oiRepo.Create(ctx, nil))
	assert.Error(t, oiRepo.Update(ctx, nil))
	assert.Error(t, oiRepo.Delete(ctx, nil))
	require.NoError(t, oiRepo.Create(ctx, &orderV1.CreateOrderItemRequest{
		Data: &orderV1.OrderItem{OrderId: trans.Ptr(int64(1)), SkuId: trans.Ptr(int64(1)), Quantity: trans.Ptr(int32(2))},
	}))
	oic, err := oiRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, oic)
	oil, err := oiRepo.List(ctx, paging)
	require.NoError(t, err)
	oiID := oil.GetItems()[0].GetId()
	oiex, err := oiRepo.IsExist(ctx, oiID)
	require.NoError(t, err)
	assert.True(t, oiex)
	_, err = oiRepo.Get(ctx, &orderV1.GetOrderItemRequest{QueryBy: &orderV1.GetOrderItemRequest_Id{Id: oiID}})
	require.NoError(t, err)
	require.NoError(t, oiRepo.Update(ctx, &orderV1.UpdateOrderItemRequest{
		Id: oiID, Data: &orderV1.OrderItem{Quantity: trans.Ptr(int32(3))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quantity"}},
	}))
	require.NoError(t, oiRepo.Delete(ctx, &orderV1.DeleteOrderItemRequest{QueryBy: &orderV1.DeleteOrderItemRequest_Id{Id: oiID}}))

	// InvoiceRepo
	invRepo := NewInvoiceRepo(env.bctx, env.entClient)
	_, err = invRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = invRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, invRepo.Create(ctx, nil))
	assert.Error(t, invRepo.Update(ctx, nil))
	assert.Error(t, invRepo.Delete(ctx, nil))
	require.NoError(t, invRepo.Create(ctx, &invoiceV1.CreateInvoiceRequest{
		Data: &invoiceV1.Invoice{InvoiceNumber: trans.String("INV-001"), OrderId: trans.Ptr(int64(1)), Status: invoiceV1.Invoice_ISSUED.Enum()},
	}))
	invc, err := invRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, invc)
	invl, err := invRepo.List(ctx, paging)
	require.NoError(t, err)
	invID := invl.GetItems()[0].GetId()
	_, err = invRepo.Get(ctx, &invoiceV1.GetInvoiceRequest{QueryBy: &invoiceV1.GetInvoiceRequest_Id{Id: invID}})
	require.NoError(t, err)
	require.NoError(t, invRepo.Update(ctx, &invoiceV1.UpdateInvoiceRequest{
		Id: invID, Data: &invoiceV1.Invoice{InvoiceNumber: trans.String("INV-002")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"invoice_number"}},
	}))
	require.NoError(t, invRepo.Delete(ctx, &invoiceV1.DeleteInvoiceRequest{QueryBy: &invoiceV1.DeleteInvoiceRequest_Id{Id: invID}}))

	// GrouponActivityRepo
	grpRepo := NewGrouponActivityRepo(env.bctx, env.entClient)
	_, err = grpRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = grpRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, grpRepo.Create(ctx, nil))
	assert.Error(t, grpRepo.Update(ctx, nil))
	assert.Error(t, grpRepo.Delete(ctx, nil))
	require.NoError(t, grpRepo.Create(ctx, &catalogV1.CreateGrouponActivityRequest{
		Data: &catalogV1.GrouponActivity{Name: trans.String("Group Deal"), Status: catalogV1.GrouponActivity_ACTIVE.Enum()},
	}))
	grpc, err := grpRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, grpc)
	grpl, err := grpRepo.List(ctx, paging)
	require.NoError(t, err)
	grpID := grpl.GetItems()[0].GetId()
	_, err = grpRepo.Get(ctx, &catalogV1.GetGrouponActivityRequest{Id: grpID})
	require.NoError(t, err)
	require.NoError(t, grpRepo.Update(ctx, &catalogV1.UpdateGrouponActivityRequest{
		Id: grpID, Data: &catalogV1.GrouponActivity{Name: trans.String("Group Deal V2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, grpRepo.Delete(ctx, &catalogV1.DeleteGrouponActivityRequest{Id: grpID}))

	// ShipmentRepo
	shpRepo := NewShipmentRepo(env.bctx, env.entClient)
	_, err = shpRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = shpRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, shpRepo.Create(ctx, nil))
	assert.Error(t, shpRepo.Update(ctx, nil))
	assert.Error(t, shpRepo.Delete(ctx, nil))
	require.NoError(t, shpRepo.Create(ctx, &shippingV1.CreateShipmentRequest{
		Data: &shippingV1.Shipment{OrderId: trans.Ptr(int64(1)), Carrier: trans.String("DHL"), Status: shippingV1.Shipment_PENDING.Enum()},
	}))
	shpc, err := shpRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, shpc)
	shpl, err := shpRepo.List(ctx, paging)
	require.NoError(t, err)
	shpID := shpl.GetItems()[0].GetId()
	_, err = shpRepo.Get(ctx, &shippingV1.GetShipmentRequest{QueryBy: &shippingV1.GetShipmentRequest_Id{Id: shpID}})
	require.NoError(t, err)
	require.NoError(t, shpRepo.Update(ctx, &shippingV1.UpdateShipmentRequest{
		Id: shpID, Data: &shippingV1.Shipment{Carrier: trans.String("UPS")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"carrier"}},
	}))
	require.NoError(t, shpRepo.Delete(ctx, &shippingV1.DeleteShipmentRequest{QueryBy: &shippingV1.DeleteShipmentRequest_Id{Id: shpID}}))

	// InternalMessageRepo
	imRepo := NewInternalMessageRepo(env.bctx, env.entClient)
	_, err = imRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = imRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = imRepo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, imRepo.Update(ctx, nil))
	assert.Error(t, imRepo.Delete(ctx, 0))
	imCreated, err := imRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.String("Hello"),
			Content: trans.String("World"),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	imID := imCreated.GetId()
	imc, err := imRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, imc)
	_, err = imRepo.List(ctx, paging)
	require.NoError(t, err)
	_, err = imRepo.Get(ctx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: imID}})
	require.NoError(t, err)
	require.NoError(t, imRepo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id: imID, Data: &internalMessageV1.InternalMessage{Title: trans.String("Hello V2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	require.NoError(t, imRepo.Delete(ctx, imID))

	// AiConversationRepo
	convRepo := NewAiConversationRepo(env.bctx, env.entClient)
	_, err = convRepo.List(ctx, nil, 0)
	assert.Error(t, err)
	_, err = convRepo.Get(ctx, nil)
	assert.Error(t, err)
	_, err = convRepo.Create(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, convRepo.Update(ctx, nil))
	assert.Error(t, convRepo.Delete(ctx, nil))
	conv, err := convRepo.Create(ctx, &aiV1.AiConversation{Title: trans.String("Chat 1"), UserId: trans.Ptr(int64(10))})
	require.NoError(t, err)
	convc, err := convRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, int64(1), convc.GetCount())
	_, err = convRepo.List(ctx, paging, 10)
	require.NoError(t, err)
	_, err = convRepo.Get(ctx, &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: conv.ID}})
	require.NoError(t, err)
	require.NoError(t, convRepo.Update(ctx, &aiV1.UpdateAiConversationRequest{
		Id: conv.ID, Data: &aiV1.AiConversation{Title: trans.String("Chat 2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
	require.NoError(t, convRepo.Delete(ctx, &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: conv.ID}}))

	// AiAgentAppRepo
	appRepo := NewAiAgentAppRepo(env.bctx, env.entClient)
	_, err = appRepo.List(ctx, nil)
	assert.Error(t, err)
	appID, err := appRepo.Create(ctx, &aiV1.AiAgentApp{Name: trans.String("Helper"), Enabled: trans.Bool(true)}, 1)
	require.NoError(t, err)
	_, err = appRepo.List(ctx, paging)
	require.NoError(t, err)
	_, err = appRepo.Get(ctx, appID)
	require.NoError(t, err)
	require.NoError(t, appRepo.Update(ctx, appID, &aiV1.AiAgentApp{Name: trans.String("Helper V2")}, []string{"name"}, 1))
	require.NoError(t, appRepo.Delete(ctx, appID))

	// MonitorAlertRuleRepo
	marRepo := NewMonitorAlertRuleRepo(env.bctx, env.entClient)
	_, err = marRepo.List(ctx, nil)
	assert.Error(t, err)
	marID, err := marRepo.Create(ctx, &monitorAlertV1.MonitorAlertRule{Name: trans.String("CPU High")}, 1)
	require.NoError(t, err)
	_, err = marRepo.List(ctx, paging)
	require.NoError(t, err)
	_, err = marRepo.Get(ctx, marID)
	require.NoError(t, err)
	require.NoError(t, marRepo.Update(ctx, marID, &monitorAlertV1.MonitorAlertRule{Name: trans.String("CPU Crit")}, 1))
	require.NoError(t, marRepo.Delete(ctx, marID))

	// CartItemRepo
	ciRepo := NewCartItemRepo(env.bctx, env.entClient)
	_, err = ciRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = ciRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, ciRepo.Create(ctx, nil))
	assert.Error(t, ciRepo.Update(ctx, nil))
	assert.Error(t, ciRepo.Delete(ctx, nil))
	require.NoError(t, ciRepo.Create(ctx, &cartV1.CreateCartItemRequest{
		Data: &cartV1.CartItem{CartId: trans.Ptr(int64(1)), SkuId: trans.Ptr(int64(1)), Quantity: trans.Ptr(int32(1))},
	}))
	cic, err := ciRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, cic)
	cil, err := ciRepo.List(ctx, paging)
	require.NoError(t, err)
	ciID := cil.GetItems()[0].GetId()
	_, err = ciRepo.Get(ctx, &cartV1.GetCartItemRequest{QueryBy: &cartV1.GetCartItemRequest_Id{Id: ciID}})
	require.NoError(t, err)
	require.NoError(t, ciRepo.Update(ctx, &cartV1.UpdateCartItemRequest{
		Id: ciID, Data: &cartV1.CartItem{Quantity: trans.Ptr(int32(2))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quantity"}},
	}))
	require.NoError(t, ciRepo.Delete(ctx, &cartV1.DeleteCartItemRequest{QueryBy: &cartV1.DeleteCartItemRequest_Id{Id: ciID}}))

	// UserCouponRepo
	ucRepo := NewUserCouponRepo(env.bctx, env.entClient)
	_, err = ucRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = ucRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, ucRepo.Create(ctx, nil))
	assert.Error(t, ucRepo.Update(ctx, nil))
	assert.Error(t, ucRepo.Delete(ctx, nil))
	require.NoError(t, ucRepo.Create(ctx, &couponV1.CreateUserCouponRequest{
		Data: &couponV1.UserCoupon{UserId: trans.Ptr(int64(1)), CouponTemplateId: trans.Ptr(int64(1)), Status: couponV1.UserCoupon_UNUSED.Enum()},
	}))
	ucc, err := ucRepo.Count(ctx, paging)
	require.NoError(t, err)
	assert.Equal(t, 1, ucc)
	ucl, err := ucRepo.List(ctx, paging)
	require.NoError(t, err)
	ucID := ucl.GetItems()[0].GetId()
	_, err = ucRepo.Get(ctx, &couponV1.GetUserCouponRequest{QueryBy: &couponV1.GetUserCouponRequest_Id{Id: ucID}})
	require.NoError(t, err)
	require.NoError(t, ucRepo.Update(ctx, &couponV1.UpdateUserCouponRequest{
		Id: ucID, Data: &couponV1.UserCoupon{Status: couponV1.UserCoupon_USED.Enum()}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	}))
	require.NoError(t, ucRepo.Delete(ctx, &couponV1.DeleteUserCouponRequest{QueryBy: &couponV1.DeleteUserCouponRequest_Id{Id: ucID}}))

	// SkuPriceRepo
	spRepo := NewSkuPriceRepo(env.bctx, env.entClient)
	_, err = spRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = spRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, spRepo.Create(ctx, nil))
	assert.Error(t, spRepo.Update(ctx, nil))
	assert.Error(t, spRepo.Delete(ctx, nil))
	require.NoError(t, spRepo.Create(ctx, &catalogV1.CreateSkuPriceRequest{
		Data: &catalogV1.SkuPrice{SkuId: trans.Ptr(int64(1)), Currency: trans.String("USD")},
	}))
	spc, err := spRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, spc)
	spl, err := spRepo.List(ctx, paging)
	require.NoError(t, err)
	spID := spl.GetItems()[0].GetId()
	_, err = spRepo.Get(ctx, &catalogV1.GetSkuPriceRequest{QueryBy: &catalogV1.GetSkuPriceRequest_Id{Id: spID}})
	require.NoError(t, err)
	require.NoError(t, spRepo.Update(ctx, &catalogV1.UpdateSkuPriceRequest{
		Id: spID, Data: &catalogV1.SkuPrice{Currency: trans.String("EUR")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"currency"}},
	}))
	require.NoError(t, spRepo.Delete(ctx, &catalogV1.DeleteSkuPriceRequest{QueryBy: &catalogV1.DeleteSkuPriceRequest_Id{Id: spID}}))

	// SkuAttributeCombinationRepo
	sacRepo := NewSkuAttributeCombinationRepo(env.bctx, env.entClient)
	_, err = sacRepo.List(ctx, nil)
	assert.Error(t, err)
	_, err = sacRepo.Get(ctx, nil)
	assert.Error(t, err)
	assert.Error(t, sacRepo.Create(ctx, nil))
	assert.Error(t, sacRepo.Update(ctx, nil))
	assert.Error(t, sacRepo.Delete(ctx, nil))
	require.NoError(t, sacRepo.Create(ctx, &catalogV1.CreateSkuAttributeCombinationRequest{
		Data: &catalogV1.SkuAttributeCombination{SkuId: trans.Ptr(int64(1)), AttributeId: trans.Ptr(int64(1)), AttributeValueId: trans.Ptr(int64(1))},
	}))
	sacc, err := sacRepo.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, sacc)
	sacl, err := sacRepo.List(ctx, paging)
	require.NoError(t, err)
	sacID := sacl.GetItems()[0].GetId()
	_, err = sacRepo.Get(ctx, &catalogV1.GetSkuAttributeCombinationRequest{QueryBy: &catalogV1.GetSkuAttributeCombinationRequest_Id{Id: sacID}})
	require.NoError(t, err)
	require.NoError(t, sacRepo.Update(ctx, &catalogV1.UpdateSkuAttributeCombinationRequest{
		Id: sacID, Data: &catalogV1.SkuAttributeCombination{AttributeValueId: trans.Ptr(int64(2))}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"attribute_value_id"}},
	}))
	require.NoError(t, sacRepo.Delete(ctx, &catalogV1.DeleteSkuAttributeCombinationRequest{QueryBy: &catalogV1.DeleteSkuAttributeCombinationRequest_Id{Id: sacID}}))
}
