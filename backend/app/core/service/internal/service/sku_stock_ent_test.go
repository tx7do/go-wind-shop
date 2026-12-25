package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/stockoplog"
)

// Regression test for BUG-33: SkuService.Update must reject stock_qty mutations
// even when update_mask is nil/empty (otherwise it bypasses StockOpLog auditing).
func TestSkuService_UpdateBlocksStockQtyWithAndWithoutMask(t *testing.T) {
	svc := &SkuService{}
	ctx := newUserCtx(1, 0)

	_, err := svc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(ctx, nil)
	assert.Error(t, err)

	// Explicit update_mask
	_, err = svc.Update(ctx, &catalogV1.UpdateSkuRequest{
		Id:         1,
		Data:       &catalogV1.Sku{StockQty: trans.Ptr(int32(999))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"stock_qty"}},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "库存调整")

	// Empty update_mask with non-nil StockQty (BUG-33 regression)
	_, err = svc.Update(ctx, &catalogV1.UpdateSkuRequest{
		Id:   1,
		Data: &catalogV1.Sku{StockQty: trans.Ptr(int32(999))},
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "库存调整")
}

func TestSkuService_AdjustStock_EntClosedLoop(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	skuSvc := NewSkuService(bCtx, data.NewSkuRepo(bCtx, env.entClient), env.entClient)

	skuEnt := env.client.Sku.Create().
		SetProductID(500).
		SetSkuCode("ADJ-1").
		SetStockQty(10).
		SetCreatedAt(time.Now()).
		SaveX(env.ctx)

	// Input guards
	_, err := skuSvc.AdjustStock(env.ctx, &catalogV1.AdjustSkuStockRequest{})
	assert.Error(t, err)
	_, err = skuSvc.AdjustStock(env.ctx, &catalogV1.AdjustSkuStockRequest{Id: skuEnt.ID, Delta: 0})
	assert.Error(t, err)

	// Reject adjustment causing negative stock
	_, err = skuSvc.AdjustStock(env.ctx, &catalogV1.AdjustSkuStockRequest{Id: skuEnt.ID, Delta: -11})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient stock")
	assert.Equal(t, int32(10), *env.client.Sku.GetX(env.ctx, skuEnt.ID).StockQty)

	// Valid adjustment (+5) updates stock and records MANUAL_ADJUST StockOpLog
	_, err = skuSvc.AdjustStock(env.ctx, &catalogV1.AdjustSkuStockRequest{
		Id:     skuEnt.ID,
		Delta:  5,
		Remark: trans.Ptr("restock"),
	})
	require.NoError(t, err)
	assert.Equal(t, int32(15), *env.client.Sku.GetX(env.ctx, skuEnt.ID).StockQty)

	logs := env.client.StockOpLog.Query().Where(stockoplog.SkuIDEQ(skuEnt.ID)).AllX(env.ctx)
	require.Len(t, logs, 1)
	assert.Equal(t, int32(5), *logs[0].Delta)
	assert.Equal(t, int32(10), *logs[0].StockBefore)
	assert.Equal(t, int32(15), *logs[0].StockAfter)
	assert.Equal(t, stockoplog.ReasonStockOpReasonManualAdjust, *logs[0].Reason)
}
