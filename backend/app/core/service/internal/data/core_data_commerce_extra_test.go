package data

import (
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	"go-wind-shop/app/core/service/internal/data/ent/paymentchannelconfig"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/product"
	"go-wind-shop/app/core/service/internal/data/ent/promotion"
	"go-wind-shop/app/core/service/internal/data/ent/seckillactivity"
)

func TestProductRepo_ReindexAndHelpers(t *testing.T) {
	env := newTestEntEnv(t)
	trRepo := NewProductTranslationRepo(env.bctx, env.entClient)
	repo := NewProductRepo(env.bctx, env.entClient, trRepo)

	require.Equal(t, "", stringValue(nil))
	require.Equal(t, "abc", stringValue(trans.Ptr("abc")))

	exist, err := repo.IsExist(env.ctx, 999)
	require.NoError(t, err)
	require.False(t, exist)

	_, err = repo.GetReindexDocuments(env.ctx, 0)
	require.Error(t, err)
	docs, err := repo.GetReindexDocuments(env.ctx, 999)
	require.NoError(t, err)
	require.Nil(t, docs)

	// No active products -> empty pairs
	pairs, err := repo.ListActiveProductLanguagePairs(env.ctx)
	require.NoError(t, err)
	require.Empty(t, pairs)

	// Inactive product
	draftProd, err := env.client.Product.Create().
		SetStatus(product.StatusProductStatusDraft).
		Save(env.ctx)
	require.NoError(t, err)
	docs, err = repo.GetReindexDocuments(env.ctx, draftProd.ID)
	require.NoError(t, err)
	require.Nil(t, docs)

	// Active product with no translations
	activeNoTr, err := env.client.Product.Create().
		SetStatus(product.StatusProductStatusActive).
		Save(env.ctx)
	require.NoError(t, err)
	docs, err = repo.GetReindexDocuments(env.ctx, activeNoTr.ID)
	require.NoError(t, err)
	require.Nil(t, docs)

	// Active product with empty + valid translations
	activeProd, err := env.client.Product.Create().
		SetStatus(product.StatusProductStatusActive).
		Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.ProductTranslation.Create().
		SetProductID(activeProd.ID).
		SetLanguageCode("fr").
		Save(env.ctx)
	require.NoError(t, err)
	_, err = env.client.ProductTranslation.Create().
		SetProductID(activeProd.ID).
		SetLanguageCode("en").
		SetName("Cool Shoe").
		SetShortDescription("Fast").
		Save(env.ctx)
	require.NoError(t, err)

	exist, err = repo.IsExist(env.ctx, activeProd.ID)
	require.NoError(t, err)
	require.True(t, exist)

	docs, err = repo.GetReindexDocuments(env.ctx, activeProd.ID)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	require.Equal(t, "en", docs[0].Language)
	require.Equal(t, "Cool Shoe", docs[0].Name)

	ids, err := repo.ListActiveProductIDs(env.ctx)
	require.NoError(t, err)
	require.NotNil(t, ids)

	pairs, err = repo.ListActiveProductLanguagePairs(env.ctx)
	require.NoError(t, err)
	require.Len(t, pairs, 1)
	require.Equal(t, activeProd.ID, pairs[0].ProductID)
	require.Equal(t, "en", pairs[0].Language)

	langs, err := repo.GetAvailableLanguages(env.ctx, activeProd.ID)
	require.NoError(t, err)
	require.NotEmpty(t, langs)

	tx, err := env.client.Tx(env.ctx)
	require.NoError(t, err)
	require.NoError(t, repo.CleanTranslations(env.ctx, tx, activeProd.ID))
	require.NoError(t, tx.Commit())
}

func TestPaymentAndSkuRepos_Extra(t *testing.T) {
	env := newTestEntEnv(t)

	// PaymentChannelConfigRepo
	payCfgRepo := NewPaymentChannelConfigRepo(env.bctx, env.entClient)
	exist, err := payCfgRepo.IsExist(env.ctx, 999)
	require.NoError(t, err)
	require.False(t, exist)

	_, err = payCfgRepo.FindEnabledByChannel(env.ctx, paymentV1.PaymentChannelType(999))
	require.Error(t, err)
	_, err = payCfgRepo.FindEnabledByChannel(env.ctx, paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE)
	require.Error(t, err)

	cfg, err := env.client.PaymentChannelConfig.Create().
		SetTenantID(1).
		SetName("Alipay Prod").
		SetChannel(paymentchannelconfig.ChannelPaymentChannelTypeAlipayPage).
		SetEnabled(true).
		Save(env.ctx)
	require.NoError(t, err)

	exist, err = payCfgRepo.IsExist(env.ctx, cfg.ID)
	require.NoError(t, err)
	require.True(t, exist)

	enabledResp, err := payCfgRepo.ListEnabled(env.ctx)
	require.NoError(t, err)
	require.Len(t, enabledResp.Items, 1)

	foundCfg, err := payCfgRepo.FindEnabledByChannel(env.ctx, paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE)
	require.NoError(t, err)
	require.Equal(t, cfg.ID, foundCfg.GetId())

	// PaymentRefundRepo
	refRepo := NewPaymentRefundRepo(env.bctx, env.entClient)
	exist, err = refRepo.IsExist(env.ctx, 999)
	require.NoError(t, err)
	require.False(t, exist)

	_, err = refRepo.UpdateStatusWithExpected(env.ctx, 1, paymentV1.PaymentRefund_Status(999), paymentV1.PaymentRefund_Status(999), nil)
	require.Error(t, err)

	rf, err := env.client.PaymentRefund.Create().
		SetTenantID(1).
		SetStatus(paymentrefund.StatusPaymentRefundStatusPending).
		Save(env.ctx)
	require.NoError(t, err)

	exist, err = refRepo.IsExist(env.ctx, rf.ID)
	require.NoError(t, err)
	require.True(t, exist)

	updated, err := refRepo.UpdateStatusWithExpected(env.ctx, rf.ID, paymentV1.PaymentRefund_PENDING, paymentV1.PaymentRefund_SUCCEEDED, trans.Ptr(int64(1)))
	require.NoError(t, err)
	require.True(t, updated)

	updatedAgain, err := refRepo.UpdateStatusWithExpected(env.ctx, rf.ID, paymentV1.PaymentRefund_PENDING, paymentV1.PaymentRefund_SUCCEEDED, nil)
	require.NoError(t, err)
	require.False(t, updatedAgain)

	// SkuRepo
	skuRepo := NewSkuRepo(env.bctx, env.entClient)
	prod, err := env.client.Product.Create().Save(env.ctx)
	require.NoError(t, err)
	s1, err := env.client.Sku.Create().
		SetProductID(prod.ID).
		SetStockQty(3).
		Save(env.ctx)
	require.NoError(t, err)

	scnt, err := skuRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 1, scnt)
	exist, err = skuRepo.IsExist(env.ctx, s1.ID)
	require.NoError(t, err)
	require.True(t, exist)

	low, err := skuRepo.ListLowStock(env.ctx, 5)
	require.NoError(t, err)
	require.Len(t, low, 1)
	require.Equal(t, int32(3), low[0].StockQty)
}

func TestMarketingAndCommonRepos_Extra(t *testing.T) {
	env := newTestEntEnv(t)

	// PromotionRepo
	promoRepo := NewPromotionRepo(env.bctx, env.entClient)
	pRow, err := env.client.Promotion.Create().
		SetTenantID(1).
		SetName("Summer Sale").
		SetStatus(promotion.StatusPromotionStatusActive).
		Save(env.ctx)
	require.NoError(t, err)
	cnt, err := promoRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	exist, err := promoRepo.IsExist(env.ctx, pRow.ID)
	require.NoError(t, err)
	require.True(t, exist)
	activePromos, err := promoRepo.ListActive(env.ctx)
	require.NoError(t, err)
	require.NotNil(t, activePromos)

	// SeckillActivityRepo
	secRepo := NewSeckillActivityRepo(env.bctx, env.entClient)
	secRow, err := env.client.SeckillActivity.Create().
		SetTenantID(1).
		SetName("Flash Deal").
		SetStatus(seckillactivity.StatusSeckillStatusActive).
		Save(env.ctx)
	require.NoError(t, err)
	cnt, err = secRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	exist, err = secRepo.IsExist(env.ctx, secRow.ID)
	require.NoError(t, err)
	require.True(t, exist)
	activeSecs, err := secRepo.ListActive(env.ctx)
	require.NoError(t, err)
	require.NotNil(t, activeSecs)

	// CartRepo
	cartRepo := NewCartRepo(env.bctx, env.entClient)
	cnt, err = cartRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, cnt)
	exist, err = cartRepo.IsExist(env.ctx, 999)
	require.NoError(t, err)
	require.False(t, exist)

	// CommentRepo
	cmtRepo := NewCommentRepo(env.bctx, env.entClient)
	cnt, err = cmtRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 0, cnt)
	exist, err = cmtRepo.IsExist(env.ctx, 999)
	require.NoError(t, err)
	require.False(t, exist)

	// InternalMessageCategoryRepo
	imcRepo := NewInternalMessageCategoryRepo(env.bctx, env.entClient)
	imc, err := env.client.InternalMessageCategory.Create().
		SetCode("sys_notice").
		SetName("System Notice").
		Save(env.ctx)
	require.NoError(t, err)
	cnt, err = imcRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	exist, err = imcRepo.IsExist(env.ctx, imc.ID)
	require.NoError(t, err)
	require.True(t, exist)
	cats, err := imcRepo.ListCategoriesByIds(env.ctx, []int64{imc.ID})
	require.NoError(t, err)
	require.Len(t, cats, 1)

	// LanguageRepo
	langRepo := NewLanguageRepo(env.bctx, env.entClient)
	lang, err := env.client.Language.Create().
		SetLanguageCode("en-US").
		SetLanguageName("English").
		Save(env.ctx)
	require.NoError(t, err)
	cnt, err = langRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
	exist, err = langRepo.IsExist(env.ctx, lang.ID)
	require.NoError(t, err)
	require.True(t, exist)
	langs, err := langRepo.ListLanguageByIds(env.ctx, []int64{lang.ID})
	require.NoError(t, err)
	require.Len(t, langs, 1)

	// translation_filter helper
	u32s := stringIDsToUint32([]string{"1", "2", "bad", "0"})
	require.Equal(t, []int64{1, 2, 0}, u32s)
}
