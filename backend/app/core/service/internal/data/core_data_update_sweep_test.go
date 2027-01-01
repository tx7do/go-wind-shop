package data

import (
	"testing"

	"github.com/meilisearch/meilisearch-go"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	addressV1 "go-wind-shop/api/gen/go/address/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	taxV1 "go-wind-shop/api/gen/go/tax/service/v1"
)

func TestUpdateSweep_Repos(t *testing.T) {
	env := newTestEntEnv(t)

	// CartRepo.Update
	cartRepo := NewCartRepo(env.bctx, env.entClient)
	require.Error(t, cartRepo.Update(env.ctx, nil))
	require.NoError(t, cartRepo.Update(env.ctx, &cartV1.UpdateCartRequest{
		Id:           701,
		AllowMissing: trans.Ptr(true),
		Data:         &cartV1.Cart{Id: trans.Ptr(int64(701)), UserId: trans.Ptr(int64(10))},
	}))
	require.NoError(t, cartRepo.Update(env.ctx, &cartV1.UpdateCartRequest{
		Id:         701,
		Data:       &cartV1.Cart{UserId: trans.Ptr(int64(11))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"user_id"}},
	}))

	// LanguageRepo.Update
	langRepo := NewLanguageRepo(env.bctx, env.entClient)
	require.Error(t, langRepo.Update(env.ctx, nil))
	require.NoError(t, langRepo.Update(env.ctx, &dictV1.UpdateLanguageRequest{
		Id:           702,
		AllowMissing: trans.Ptr(true),
		Data: &dictV1.Language{
			Id:           trans.Ptr(int64(702)),
			LanguageCode: trans.Ptr("ja-JP"),
			LanguageName: trans.Ptr("Japanese"),
			NativeName:   trans.Ptr("日本語"),
			IsEnabled:    trans.Ptr(true),
		},
	}))
	require.NoError(t, langRepo.Update(env.ctx, &dictV1.UpdateLanguageRequest{
		Id: 702,
		Data: &dictV1.Language{
			LanguageName: trans.Ptr("Japanese Updated"),
			NativeName:   trans.Ptr("日本語"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"language_name", "native_name"}},
	}))

	// MemberTierRepo.Update
	tierRepo := NewMemberTierRepo(env.bctx, env.entClient)
	require.Error(t, tierRepo.Update(env.ctx, nil))
	require.Error(t, tierRepo.Update(env.ctx, &catalogV1.UpdateMemberTierRequest{Data: &catalogV1.MemberTier{}}))
	tierRow, err := env.client.MemberTier.Create().SetTenantID(1).SetName("Silver").SetLevel(1).Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, tierRepo.Update(env.ctx, &catalogV1.UpdateMemberTierRequest{
		Id: tierRow.ID,
		Data: &catalogV1.MemberTier{
			Name:             trans.Ptr("Gold"),
			Level:            trans.Ptr(int32(2)),
			MinSpend:         trans.Ptr(int64(1000)),
			PointsMultiplier: trans.Ptr(int32(150)),
			Currency:         trans.Ptr("USD"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "level", "min_spend", "points_multiplier", "currency"}},
	}))

	// TaxRateRepo.Update
	taxRepo := NewTaxRateRepo(env.bctx, env.entClient)
	require.Error(t, taxRepo.Update(env.ctx, nil))
	require.Error(t, taxRepo.Update(env.ctx, &taxV1.UpdateTaxRateRequest{Data: &taxV1.TaxRate{}}))
	require.NoError(t, taxRepo.Update(env.ctx, &taxV1.UpdateTaxRateRequest{
		Id:           703,
		AllowMissing: trans.Ptr(true),
		Data: &taxV1.TaxRate{
			Id:       trans.Ptr(int64(703)),
			Region:   trans.Ptr("US-CA"),
			TaxRate:  trans.Ptr(int32(825)),
			Currency: trans.Ptr("USD"),
		},
	}))
	require.NoError(t, taxRepo.Update(env.ctx, &taxV1.UpdateTaxRateRequest{
		Id:         703,
		Data:       &taxV1.TaxRate{TaxRate: trans.Ptr(int32(900))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"tax_rate"}},
	}))

	// ShippingRateRepo.Update
	shipRateRepo := NewShippingRateRepo(env.bctx, env.entClient)
	require.Error(t, shipRateRepo.Update(env.ctx, nil))
	require.Error(t, shipRateRepo.Update(env.ctx, &shippingV1.UpdateShippingRateRequest{Data: &shippingV1.ShippingRate{}}))
	require.NoError(t, shipRateRepo.Update(env.ctx, &shippingV1.UpdateShippingRateRequest{
		Id:           704,
		AllowMissing: trans.Ptr(true),
		Data: &shippingV1.ShippingRate{
			Id:         trans.Ptr(int64(704)),
			Region:     trans.Ptr("US"),
			BaseFee:    trans.Ptr(int64(1000)),
			PerUnitFee: trans.Ptr(int64(200)),
			Currency:   trans.Ptr("USD"),
		},
	}))
	require.NoError(t, shipRateRepo.Update(env.ctx, &shippingV1.UpdateShippingRateRequest{
		Id:         704,
		Data:       &shippingV1.ShippingRate{BaseFee: trans.Ptr(int64(1200))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"base_fee"}},
	}))

	// InternalMessageCategoryRepo.Update
	imcRepo := NewInternalMessageCategoryRepo(env.bctx, env.entClient)
	require.Error(t, imcRepo.Update(env.ctx, nil))
	require.NoError(t, imcRepo.Update(env.ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:           705,
		AllowMissing: trans.Ptr(true),
		Data: &internalMessageV1.InternalMessageCategory{
			Id:   trans.Ptr(int64(705)),
			Code: trans.Ptr("promo"),
			Name: trans.Ptr("Promo"),
		},
	}))
	require.NoError(t, imcRepo.Update(env.ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:         705,
		Data:       &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Promo V2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// PromotionRepo.Update
	promoRepo := NewPromotionRepo(env.bctx, env.entClient)
	require.Error(t, promoRepo.Update(env.ctx, nil))
	require.Error(t, promoRepo.Update(env.ctx, &catalogV1.UpdatePromotionRequest{Data: &catalogV1.Promotion{}}))
	promoRow, err := env.client.Promotion.Create().SetTenantID(1).SetName("Promo1").Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, promoRepo.Update(env.ctx, &catalogV1.UpdatePromotionRequest{
		Id:         promoRow.ID,
		Data:       &catalogV1.Promotion{Name: trans.Ptr("Promo1 V2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// SeckillActivityRepo.Update
	secRepo := NewSeckillActivityRepo(env.bctx, env.entClient)
	require.Error(t, secRepo.Update(env.ctx, nil))
	require.Error(t, secRepo.Update(env.ctx, &catalogV1.UpdateSeckillActivityRequest{Data: &catalogV1.SeckillActivity{}}))
	secRow, err := env.client.SeckillActivity.Create().SetTenantID(1).SetName("Sec1").Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, secRepo.Update(env.ctx, &catalogV1.UpdateSeckillActivityRequest{
		Id:         secRow.ID,
		Data:       &catalogV1.SeckillActivity{Name: trans.Ptr("Sec1 V2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// SkuRepo.Update
	skuRepo := NewSkuRepo(env.bctx, env.entClient)
	require.Error(t, skuRepo.Update(env.ctx, nil))
	prod, err := env.client.Product.Create().Save(env.ctx)
	require.NoError(t, err)
	require.NoError(t, skuRepo.Update(env.ctx, &catalogV1.UpdateSkuRequest{
		Id:           706,
		AllowMissing: trans.Ptr(true),
		Data: &catalogV1.Sku{
			Id:        trans.Ptr(int64(706)),
			ProductId: trans.Ptr(prod.ID),
			StockQty:  trans.Ptr(int32(50)),
		},
	}))
	require.NoError(t, skuRepo.Update(env.ctx, &catalogV1.UpdateSkuRequest{
		Id:         706,
		Data:       &catalogV1.Sku{StockQty: trans.Ptr(int32(45))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"stock_qty"}},
	}))

	// ShippingAddressRepo.Update (nil, id=0, allowMissing, is_default=true)
	addrRepo := NewShippingAddressRepo(env.bctx, env.entClient)
	require.Error(t, addrRepo.Update(env.ctx, nil))
	require.Error(t, addrRepo.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{Data: &addressV1.ShippingAddress{}}))
	require.NoError(t, addrRepo.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{
		Id:           707,
		AllowMissing: trans.Ptr(true),
		Data: &addressV1.ShippingAddress{
			Id:            trans.Ptr(int64(707)),
			TenantId:      trans.Ptr(int64(1)),
			UserId:        trans.Ptr(int64(9)),
			RecipientName: trans.Ptr("Alice"),
			IsDefault:     trans.Ptr(true),
		},
	}))
	require.NoError(t, addrRepo.Update(env.ctx, &addressV1.UpdateShippingAddressRequest{
		Id: 707,
		Data: &addressV1.ShippingAddress{
			TenantId:      trans.Ptr(int64(1)),
			UserId:        trans.Ptr(int64(9)),
			RecipientName: trans.Ptr("Alice B"),
			IsDefault:     trans.Ptr(true),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"recipient_name", "is_default"}},
	}))

	// Product search decode helpers
	var outDoc ProductDocument
	hit := meilisearch.Hit{"product_id": []byte(`"123"`), "name": []byte(`"Shoe"`)}
	require.NoError(t, decodeMeilisearchHit(hit, &outDoc))
	require.Equal(t, "123", outDoc.ProductID)
	require.Equal(t, "Shoe", outDoc.Name)
	require.Error(t, decodeMeilisearchHit(meilisearch.Hit{"product_id": []byte(`123`)}, &outDoc))

	var tsDoc ProductDocument
	require.NoError(t, decodeTypesenseDoc(map[string]any{"product_id": "456", "name": "Hat"}, &tsDoc))
	require.Equal(t, "456", tsDoc.ProductID)
	require.Equal(t, "Hat", tsDoc.Name)
}
