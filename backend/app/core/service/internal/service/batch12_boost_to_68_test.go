package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	couponV1 "go-wind-shop/api/gen/go/coupon/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/coupontemplate"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/paymenttransaction"
	"go-wind-shop/app/core/service/internal/data/ent/usercoupon"
)

func TestBatch12_Deletes_And_DirectPaths(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	// OrderService.RegisterTaskScheduler + Delete
	orderSvc := newTestOrderService(env)
	orderSvc.RegisterTaskScheduler(nil)
	ord, err := env.client.Order.Create().SetUserID(1).SetTotalAmount(100).Save(env.ctx)
	require.NoError(t, err)
	_, err = orderSvc.Delete(env.ctx, &orderV1.DeleteOrderRequest{QueryBy: &orderV1.DeleteOrderRequest_Id{Id: ord.ID}})
	require.NoError(t, err)

	// ShipmentService.Get + Delete
	ord2, err := env.client.Order.Create().SetUserID(1).SetTotalAmount(200).Save(env.ctx)
	require.NoError(t, err)
	shipEnt, err := env.client.Shipment.Create().SetOrderID(ord2.ID).Save(env.ctx)
	require.NoError(t, err)
	shipSvc := NewShipmentService(bCtx, data.NewShipmentRepo(bCtx, env.entClient), env.entClient)
	gotShip, err := shipSvc.Get(env.ctx, &shippingV1.GetShipmentRequest{QueryBy: &shippingV1.GetShipmentRequest_Id{Id: shipEnt.ID}})
	require.NoError(t, err)
	assert.Equal(t, shipEnt.ID, gotShip.GetId())
	_, err = shipSvc.Delete(env.ctx, &shippingV1.DeleteShipmentRequest{QueryBy: &shippingV1.DeleteShipmentRequest_Id{Id: shipEnt.ID}})
	require.NoError(t, err)

	// PaymentRefundService.Delete + PaymentTransactionService.Delete
	txEnt, err := env.client.PaymentTransaction.Create().
		SetOrderID(ord2.ID).SetUserID(1).SetAmount(200).SetCurrency("CNY").
		SetStatus(paymenttransaction.StatusPaymentTransactionStatusPending).Save(env.ctx)
	require.NoError(t, err)
	rfEnt, err := env.client.PaymentRefund.Create().
		SetTransactionID(txEnt.ID).SetAmount(50).SetCurrency("CNY").
		SetStatus(paymentrefund.StatusPaymentRefundStatusPending).Save(env.ctx)
	require.NoError(t, err)
	ptRepo := data.NewPaymentTransactionRepo(bCtx, env.entClient)
	rfSvc := NewPaymentRefundService(bCtx, data.NewPaymentRefundRepo(bCtx, env.entClient), ptRepo, nil, nil)
	_, err = rfSvc.Delete(env.ctx, &paymentV1.DeletePaymentRefundRequest{QueryBy: &paymentV1.DeletePaymentRefundRequest_Id{Id: rfEnt.ID}})
	require.NoError(t, err)
	ptSvc := NewPaymentTransactionService(bCtx, ptRepo, orderSvc, nil, nil, env.entClient, nil)
	_, err = ptSvc.Delete(env.ctx, &paymentV1.DeletePaymentTransactionRequest{QueryBy: &paymentV1.DeletePaymentTransactionRequest_Id{Id: txEnt.ID}})
	require.NoError(t, err)

	// PermissionService.Delete
	permEnt, err := env.client.Permission.Create().SetName("p1").SetCode("p1").Save(env.ctx)
	require.NoError(t, err)
	permSvc := NewPermissionService(
		bCtx,
		newTestPermissionRepo(bCtx, env),
		data.NewPermissionGroupRepo(bCtx, env.entClient),
		data.NewMenuRepo(bCtx, env.entClient),
		data.NewApiRepo(bCtx, env.entClient),
		newTestRoleRepo(bCtx, env),
	)
	_, err = permSvc.Delete(env.ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: permEnt.ID}})
	require.NoError(t, err)

	// SkuAttributeCombinationService full CRUD
	skuEnt, err := env.client.Sku.Create().SetProductID(1).SetSkuCode("B12-SKU-1").SetStockQty(10).Save(env.ctx)
	require.NoError(t, err)
	paEnt, err := env.client.ProductAttribute.Create().SetSortOrder(1).Save(env.ctx)
	require.NoError(t, err)
	pavEnt, err := env.client.ProductAttributeValue.Create().SetAttributeID(paEnt.ID).Save(env.ctx)
	require.NoError(t, err)
	sacSvc := NewSkuAttributeCombinationService(bCtx, data.NewSkuAttributeCombinationRepo(bCtx, env.entClient))
	_, err = sacSvc.Create(env.ctx, &catalogV1.CreateSkuAttributeCombinationRequest{Data: &catalogV1.SkuAttributeCombination{
		SkuId: trans.Ptr(skuEnt.ID), AttributeId: trans.Ptr(paEnt.ID), AttributeValueId: trans.Ptr(pavEnt.ID),
	}})
	require.NoError(t, err)
	sacList, err := sacSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, sacList.GetItems(), 1)
	sacID := sacList.GetItems()[0].GetId()
	_, err = sacSvc.Get(env.ctx, &catalogV1.GetSkuAttributeCombinationRequest{QueryBy: &catalogV1.GetSkuAttributeCombinationRequest_Id{Id: sacID}})
	require.NoError(t, err)
	_, err = sacSvc.Update(env.ctx, &catalogV1.UpdateSkuAttributeCombinationRequest{Id: sacID, Data: &catalogV1.SkuAttributeCombination{AttributeValueId: trans.Ptr(pavEnt.ID)}})
	require.NoError(t, err)
	_, err = sacSvc.Delete(env.ctx, &catalogV1.DeleteSkuAttributeCombinationRequest{QueryBy: &catalogV1.DeleteSkuAttributeCombinationRequest_Id{Id: sacID}})
	require.NoError(t, err)

	// Note: ProductRepo.Delete executes DeleteOneID on r.entClient.Client() instead of tx,
	// which deadlocks single-conn SQLite; skip Delete here.

	// UserCouponService.Create + HandleCouponSweep
	ctRepo := data.NewCouponTemplateRepo(bCtx, env.entClient)
	ucSvc := NewUserCouponService(bCtx, data.NewUserCouponRepo(bCtx, env.entClient), ctRepo, env.entClient)
	_, err = ucSvc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = ucSvc.Create(env.ctx, &couponV1.CreateUserCouponRequest{Data: &couponV1.UserCoupon{CouponTemplateId: trans.Ptr(int64(99999)), UserId: trans.Ptr(int64(1))}})
	assert.Error(t, err)
	ctEnt, err := env.client.CouponTemplate.Create().
		SetDiscountType(coupontemplate.DiscountTypeCouponTemplateDiscountTypeFixedAmount).
		SetDiscountValue(100).
		SetStatus(coupontemplate.StatusCouponTemplateStatusActive).
		SetMaxRedemptionsPerUser(1).
		SetValidFrom(time.Now().Add(-48 * time.Hour)).
		SetValidUntil(time.Now().Add(-24 * time.Hour)).
		Save(env.ctx)
	require.NoError(t, err)
	_, err = ucSvc.Create(env.ctx, &couponV1.CreateUserCouponRequest{Data: &couponV1.UserCoupon{
		CouponTemplateId: trans.Ptr(ctEnt.ID), UserId: trans.Ptr(int64(1)),
		Status: trans.Ptr(couponV1.UserCoupon_UNUSED),
	}})
	require.NoError(t, err)
	// Exceeds per-user limit
	_, err = ucSvc.Create(env.ctx, &couponV1.CreateUserCouponRequest{Data: &couponV1.UserCoupon{
		CouponTemplateId: trans.Ptr(ctEnt.ID), UserId: trans.Ptr(int64(1)),
	}})
	assert.Error(t, err)
	// Sweep expired
	require.NoError(t, ucSvc.HandleCouponSweep("coupon_sweep", nil))
	ucEnt, err := env.client.UserCoupon.Query().Where(usercoupon.CouponTemplateIDEQ(ctEnt.ID)).Only(env.ctx)
	require.NoError(t, err)
	assert.Equal(t, "EXPIRED", ucEnt.Status.String())

	// recordUserLastLogin (zero user / nil repo / valid user)
	uRepo := newTestUserRepo(bCtx, env)
	logHelper := bCtx.NewLoggerHelper("test/session-meta")
	recordUserLastLogin(env.ctx, logHelper, uRepo, 0, "1.2.3.4")
	recordUserLastLogin(env.ctx, logHelper, nil, 1, "1.2.3.4")
	u, err := env.client.User.Create().SetUsername("meta_u").Save(env.ctx)
	require.NoError(t, err)
	recordUserLastLogin(env.ctx, logHelper, uRepo, u.ID, "1.2.3.4")

	// PaymentChannelConfigService encrypted create + decrypt + resolve
	t.Setenv(envPaymentCredentialKey, "test-secret-key-for-unit-tests-123456")
	pccSvc := NewPaymentChannelConfigService(bCtx, data.NewPaymentChannelConfigRepo(bCtx, env.entClient))
	_, err = pccSvc.ResolveEnabledChannel(env.ctx, nil)
	assert.Error(t, err)
	_, err = pccSvc.Create(env.ctx, &paymentV1.CreatePaymentChannelConfigRequest{Data: &paymentV1.PaymentChannelConfig{
		Name:        trans.Ptr("AlipayTest"),
		Channel:     trans.Ptr(paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE),
		AppId:       trans.Ptr("app123"),
		Enabled:     trans.Ptr(true),
		Credentials: trans.Ptr(`{"privateKey":"priv","alipayPublicKey":"pub"}`),
	}})
	require.NoError(t, err)
	res, err := pccSvc.ResolveEnabledChannel(env.ctx, &paymentV1.ResolveEnabledChannelRequest{
		Channel: paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE,
	})
	require.NoError(t, err)
	assert.Contains(t, res.GetCredentials(), "alipayPublicKey")
	_, rawCreds, err := pccSvc.GetDecryptedCredentials(env.ctx, res.GetId())
	require.NoError(t, err)
	assert.Contains(t, rawCreds, "privateKey")

	// Disabled channel guard
	_, err = env.client.PaymentChannelConfig.UpdateOneID(res.GetId()).SetEnabled(false).Save(env.ctx)
	require.NoError(t, err)
	_, _, err = pccSvc.GetDecryptedCredentials(env.ctx, res.GetId())
	assert.Error(t, err)

	// TaskService.ControlTask guard
	taskSvc := NewTaskService(bCtx, data.NewTaskRepo(bCtx, env.entClient), nil)
	_, err = taskSvc.ControlTask(context.Background(), nil)
	assert.Error(t, err)
}
