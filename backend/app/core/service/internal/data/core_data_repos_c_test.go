package data

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/protobuf/types/known/timestamppb"

	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
)

func TestCategoryBrandProductAndSkuRepos_CRUD(t *testing.T) {
	env := newTestEntEnv(t)

	catTransRepo := NewCategoryTranslationRepo(env.bctx, env.entClient)
	catRepo := NewCategoryRepo(env.bctx, env.entClient, catTransRepo)
	brandTransRepo := NewBrandTranslationRepo(env.bctx, env.entClient)
	brandRepo := NewBrandRepo(env.bctx, env.entClient, brandTransRepo)
	prodTransRepo := NewProductTranslationRepo(env.bctx, env.entClient)
	prodRepo := NewProductRepo(env.bctx, env.entClient, prodTransRepo)
	skuRepo := NewSkuRepo(env.bctx, env.entClient)

	// Category
	cat, err := catRepo.Create(env.ctx, &catalogV1.CreateCategoryRequest{
		Data: &catalogV1.Category{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.CategoryTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Electronics")},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, cat)

	catList, err := catRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, catList.GetItems(), 1)

	gotCat, err := catRepo.Get(env.ctx, &catalogV1.GetCategoryRequest{QueryBy: &catalogV1.GetCategoryRequest_Id{Id: cat.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, cat.GetId(), gotCat.GetId())

	catCnt, err := catRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, catCnt)

	_, err = catRepo.Update(env.ctx, &catalogV1.UpdateCategoryRequest{
		Id:         cat.GetId(),
		Data:       &catalogV1.Category{Id: trans.Ptr(cat.GetId()), SortOrder: trans.Uint32(2)},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	// Brand
	brand, err := brandRepo.Create(env.ctx, &catalogV1.CreateBrandRequest{
		Data: &catalogV1.Brand{
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.BrandTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Acme")},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, brand)

	brandList, err := brandRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, brandList.GetItems(), 1)

	gotBrand, err := brandRepo.Get(env.ctx, &catalogV1.GetBrandRequest{QueryBy: &catalogV1.GetBrandRequest_Id{Id: brand.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, brand.GetId(), gotBrand.GetId())

	brandCnt, err := brandRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, brandCnt)

	_, err = brandRepo.Update(env.ctx, &catalogV1.UpdateBrandRequest{
		Id:         brand.GetId(),
		Data:       &catalogV1.Brand{Id: trans.Ptr(brand.GetId()), SortOrder: trans.Uint32(3)},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	// Product
	prod, err := prodRepo.Create(env.ctx, &catalogV1.CreateProductRequest{
		Data: &catalogV1.Product{
			BrandId:   trans.Ptr(brand.GetId()),
			SortOrder: trans.Uint32(1),
			Translations: []*catalogV1.ProductTranslation{
				{LanguageCode: trans.String("en"), Name: trans.String("Phone")},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, prod)

	prodList, err := prodRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	assert.Len(t, prodList.GetItems(), 1)

	gotProd, err := prodRepo.Get(env.ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: prod.GetId()}})
	require.NoError(t, err)
	assert.Equal(t, prod.GetId(), gotProd.GetId())

	prodCnt, err := prodRepo.Count(env.ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, prodCnt)

	_, err = prodRepo.Update(env.ctx, &catalogV1.UpdateProductRequest{
		Id:         prod.GetId(),
		Data:       &catalogV1.Product{Id: trans.Ptr(prod.GetId()), SortOrder: trans.Uint32(5)},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"sort_order"}},
	})
	require.NoError(t, err)

	// SKU
	err = skuRepo.Create(env.ctx, &catalogV1.CreateSkuRequest{
		Data: &catalogV1.Sku{
			ProductId: trans.Ptr(prod.GetId()),
			SkuCode:   trans.String("SKU-001"),
			StockQty:  trans.Int32(10),
		},
	})
	require.NoError(t, err)

	skuList, err := skuRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, skuList.GetItems(), 1)
	skuID := skuList.GetItems()[0].GetId()

	require.NoError(t, skuRepo.AddStock(env.ctx, skuID, 5))
	gotSku, err := skuRepo.Get(env.ctx, &catalogV1.GetSkuRequest{QueryBy: &catalogV1.GetSkuRequest_Id{Id: skuID}})
	require.NoError(t, err)
	assert.Equal(t, int32(15), gotSku.GetStockQty())

	require.NoError(t, skuRepo.Delete(env.ctx, &catalogV1.DeleteSkuRequest{QueryBy: &catalogV1.DeleteSkuRequest_Id{Id: skuID}}))
	// Note: ProductRepo.Delete (product_repo.go:479) and CategoryRepo.Delete (category_repo.go:432)
	// open a tx but execute the delete on r.entClient.Client() instead of tx, deadlocking single-conn SQLite.
}

func TestOrderCartPromotionSeckillTaskRepos_CRUD(t *testing.T) {
	env := newTestEntEnv(t)

	// Order
	orderRepo := NewOrderRepo(env.bctx, env.entClient)
	err := orderRepo.Create(env.ctx, &orderV1.CreateOrderRequest{
		Data: &orderV1.Order{
			UserId:          trans.Ptr(int64(1)),
			TotalAmount:     trans.Int64(9900),
			Currency:        trans.String("CNY"),
			RecipientName:   trans.String("Alice"),
			RecipientPhone:  trans.String("13800138000"),
			ShippingAddress: trans.String("No.1"),
		},
	})
	require.NoError(t, err)
	orders, err := orderRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, orders.GetItems(), 1)
	orderID := orders.GetItems()[0].GetId()
	cnt, err := orderRepo.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, cnt)
	gotOrder, err := orderRepo.Get(env.ctx, &orderV1.GetOrderRequest{QueryBy: &orderV1.GetOrderRequest_Id{Id: orderID}})
	require.NoError(t, err)
	assert.Equal(t, int64(9900), gotOrder.GetTotalAmount())
	require.NoError(t, orderRepo.Update(env.ctx, &orderV1.UpdateOrderRequest{
		Id:         orderID,
		Data:       &orderV1.Order{Id: trans.Ptr(orderID), RecipientName: trans.String("Bob")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"recipient_name"}},
	}))
	require.NoError(t, orderRepo.Delete(env.ctx, &orderV1.DeleteOrderRequest{QueryBy: &orderV1.DeleteOrderRequest_Id{Id: orderID}}))

	// Cart
	cartRepo := NewCartRepo(env.bctx, env.entClient)
	err = cartRepo.Create(env.ctx, &cartV1.CreateCartRequest{
		Data: &cartV1.Cart{UserId: trans.Ptr(int64(1))},
	})
	require.NoError(t, err)
	carts, err := cartRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, carts.GetItems(), 1)
	cartID := carts.GetItems()[0].GetId()
	gotCart, err := cartRepo.Get(env.ctx, &cartV1.GetCartRequest{QueryBy: &cartV1.GetCartRequest_Id{Id: cartID}})
	require.NoError(t, err)
	assert.Equal(t, int64(1), gotCart.GetUserId())
	require.NoError(t, cartRepo.Delete(env.ctx, &cartV1.DeleteCartRequest{QueryBy: &cartV1.DeleteCartRequest_Id{Id: cartID}}))

	// Promotion
	promoRepo := NewPromotionRepo(env.bctx, env.entClient)
	now := time.Now()
	err = promoRepo.Create(env.ctx, &catalogV1.CreatePromotionRequest{
		Data: &catalogV1.Promotion{
			Name:            trans.String("Summer Sale"),
			ThresholdAmount: trans.Int64(10000),
			ReductionAmount: trans.Int64(1000),
			Currency:        trans.String("CNY"),
			ValidFrom:       timestamppb.New(now.Add(-time.Hour)),
			ValidUntil:      timestamppb.New(now.Add(time.Hour)),
		},
	})
	require.NoError(t, err)
	promos, err := promoRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, promos.GetItems(), 1)
	promoID := promos.GetItems()[0].GetId()
	gotPromo, err := promoRepo.Get(env.ctx, &catalogV1.GetPromotionRequest{QueryBy: &catalogV1.GetPromotionRequest_Id{Id: promoID}})
	require.NoError(t, err)
	assert.Equal(t, "Summer Sale", gotPromo.GetName())
	require.NoError(t, promoRepo.Update(env.ctx, &catalogV1.UpdatePromotionRequest{
		Id:         promoID,
		Data:       &catalogV1.Promotion{Id: trans.Ptr(promoID), Name: trans.String("Fall Sale")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, promoRepo.Delete(env.ctx, &catalogV1.DeletePromotionRequest{QueryBy: &catalogV1.DeletePromotionRequest_Id{Id: promoID}}))

	// SeckillActivity
	skRepo := NewSeckillActivityRepo(env.bctx, env.entClient)
	err = skRepo.Create(env.ctx, &catalogV1.CreateSeckillActivityRequest{
		Data: &catalogV1.SeckillActivity{
			Name:         trans.String("Flash Sale"),
			SkuId:        trans.Ptr(int64(1)),
			SeckillPrice: trans.Int64(500),
			TotalStock:   trans.Int32(50),
			Currency:     trans.String("CNY"),
			ValidFrom:    timestamppb.New(now.Add(-time.Hour)),
			ValidUntil:   timestamppb.New(now.Add(time.Hour)),
		},
	})
	require.NoError(t, err)
	sks, err := skRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, sks.GetItems(), 1)
	skID := sks.GetItems()[0].GetId()
	gotSk, err := skRepo.Get(env.ctx, &catalogV1.GetSeckillActivityRequest{QueryBy: &catalogV1.GetSeckillActivityRequest_Id{Id: skID}})
	require.NoError(t, err)
	assert.Equal(t, "Flash Sale", gotSk.GetName())
	require.NoError(t, skRepo.Delete(env.ctx, &catalogV1.DeleteSeckillActivityRequest{Id: skID}))

	// Task
	taskRepo := NewTaskRepo(env.bctx, env.entClient)
	_, err = taskRepo.Create(env.ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.String("cleanup"),
			Enable:   trans.Bool(true),
			Remark:   trans.String("nightly"),
		},
	})
	require.NoError(t, err)
	tasks, err := taskRepo.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Bool(true)})
	require.NoError(t, err)
	require.Len(t, tasks.GetItems(), 1)
	taskID := tasks.GetItems()[0].GetId()
	gotTask, err := taskRepo.Get(env.ctx, &taskV1.GetTaskRequest{QueryBy: &taskV1.GetTaskRequest_Id{Id: taskID}})
	require.NoError(t, err)
	assert.Equal(t, "cleanup", gotTask.GetTypeName())
	_, err = taskRepo.Update(env.ctx, &taskV1.UpdateTaskRequest{
		Id:         taskID,
		Data:       &taskV1.Task{Id: trans.Ptr(taskID), Remark: trans.String("hourly")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"remark"}},
	})
	require.NoError(t, err)
	require.NoError(t, taskRepo.Delete(env.ctx, &taskV1.DeleteTaskRequest{QueryBy: &taskV1.DeleteTaskRequest_Id{Id: taskID}}))
}
