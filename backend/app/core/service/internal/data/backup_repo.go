package data

import (
	"context"
	"fmt"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"

	"go-wind-shop/app/core/service/internal/data/ent"
)

// BackupCoreTableNames 逻辑备份覆盖的核心表清单（与 ExportCoreTables 顺序一致）。
var BackupCoreTableNames = []string{
	"tenants",
	"users",
	"roles",
	"permissions",
	"memberships",
	"org_units",
	"positions",
	"menus",
	"categories",
	"brands",
	"products",
	"skus",
	"orders",
	"order_items",
	"payment_transactions",
	"payment_refunds",
}

// BackupRepo 负责核心业务表的全量导出，供备份档案服务使用。
type BackupRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *logx.Helper
}

func NewBackupRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *BackupRepo {
	return &BackupRepo{
		entClient: entClient,
		log:       logx.New(ctx.NewLoggerHelper("backup/repo/core-service")),
	}
}

func (r *BackupRepo) IsConfigured() bool {
	return r != nil && r.entClient != nil
}

// ExportCoreTables 逐表导出核心业务记录，任一表失败立即返回错误防止产出残缺备份。
func (r *BackupRepo) ExportCoreTables(ctx context.Context) (map[string]any, error) {
	if !r.IsConfigured() {
		return nil, fmt.Errorf("backup repo ent client unavailable")
	}
	client := r.entClient.Client()
	result := make(map[string]any, len(BackupCoreTableNames))

	type tableExport struct {
		name  string
		query func() (any, error)
	}

	exports := []tableExport{
		{"tenants", func() (any, error) { return client.Tenant.Query().All(ctx) }},
		{"users", func() (any, error) { return client.User.Query().All(ctx) }},
		{"roles", func() (any, error) { return client.Role.Query().All(ctx) }},
		{"permissions", func() (any, error) { return client.Permission.Query().All(ctx) }},
		{"memberships", func() (any, error) { return client.Membership.Query().All(ctx) }},
		{"org_units", func() (any, error) { return client.OrgUnit.Query().All(ctx) }},
		{"positions", func() (any, error) { return client.Position.Query().All(ctx) }},
		{"menus", func() (any, error) { return client.Menu.Query().All(ctx) }},
		{"categories", func() (any, error) { return client.Category.Query().All(ctx) }},
		{"brands", func() (any, error) { return client.Brand.Query().All(ctx) }},
		{"products", func() (any, error) { return client.Product.Query().All(ctx) }},
		{"skus", func() (any, error) { return client.Sku.Query().All(ctx) }},
		{"orders", func() (any, error) { return client.Order.Query().All(ctx) }},
		{"order_items", func() (any, error) { return client.OrderItem.Query().All(ctx) }},
		{"payment_transactions", func() (any, error) { return client.PaymentTransaction.Query().All(ctx) }},
		{"payment_refunds", func() (any, error) { return client.PaymentRefund.Query().All(ctx) }},
	}

	for _, t := range exports {
		rows, err := t.query()
		if err != nil {
			r.log.Errorf("backup: export table %q failed: %s", t.name, err.Error())
			return nil, fmt.Errorf("export table %q failed: %w", t.name, err)
		}
		result[t.name] = rows
	}

	return result, nil
}
