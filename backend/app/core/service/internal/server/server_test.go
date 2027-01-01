package server

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	entCrud "github.com/tx7do/go-crud/entgo"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/durationpb"
	_ "modernc.org/sqlite"

	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/enttest"
	"go-wind-shop/app/core/service/internal/service"
)

var serverTestDBCounter int64

func newTestBootstrapContext(cfg *conf.Bootstrap) *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, cfg, bLogger.NewStdLogger())
}

func newTestTaskService(t *testing.T, bctx *bootstrap.Context) *service.TaskService {
	t.Helper()
	seq := atomic.AddInt64(&serverTestDBCounter, 1)
	dsn := fmt.Sprintf("file:srv_%d_%s?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", seq, strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(ent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })

	entClient := entCrud.NewEntClient(client, nil)
	taskRepo := data.NewTaskRepo(bctx, entClient)
	return service.NewTaskService(bctx, taskRepo, nil)
}

func TestNewGrpcMiddleware(t *testing.T) {
	bctx := newTestBootstrapContext(nil)
	ms := NewGrpcMiddleware(bctx)
	if len(ms) != 2 {
		t.Fatalf("NewGrpcMiddleware len = %d, want 2", len(ms))
	}
}

func strPtr(s string) *string { return &s }

func callNewGrpcServer(bctx *bootstrap.Context, ms []middleware.Middleware) (*grpc.Server, error) {
	return NewGrpcServer(
		bctx, ms,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 10
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 20
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 30
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 40
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 50
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 60
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 70
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, // 80
		nil, nil, nil, nil, nil, // 85
	)
}

func TestNewGrpcServerNilConfigs(t *testing.T) {
	cases := []struct {
		name string
		cfg  *conf.Bootstrap
	}{
		{"nil bootstrap", nil},
		{"nil server", &conf.Bootstrap{}},
		{"nil grpc", &conf.Bootstrap{Server: &conf.Server{}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bctx := newTestBootstrapContext(tc.cfg)
			srv, err := callNewGrpcServer(bctx, nil)
			if err != nil || srv != nil {
				t.Fatalf("NewGrpcServer = (%v, %v), want (nil, nil)", srv, err)
			}
		})
	}
}

func TestNewGrpcServerValid(t *testing.T) {
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{
				Addr:    "127.0.0.1:0",
				Timeout: durationpb.New(5 * time.Second),
			},
		},
	}
	bctx := newTestBootstrapContext(cfg)
	ms := NewGrpcMiddleware(bctx)
	srv, err := NewGrpcServer(
		bctx, ms,
		&service.AuthenticationService{},
		&service.LoginPolicyService{},
		&service.NotificationService{},
		&service.NotificationChannelService{},
		&service.NotificationRuleService{},
		&service.NotificationTemplateService{},
		&service.NotificationPreferenceService{},
		&service.ConfigService{},
		&service.DictTypeService{},
		&service.DictEntryService{},
		&service.MonitorAlertService{},
		&service.OnlineSessionService{},
		&service.AccessKeyService{},
		&service.ServerMonitorService{},
		&service.RedisCacheMonitorService{},
		&service.AiAgentService{},
		&service.AiProviderService{},
		&service.AiChatService{},
		&service.AiConversationService{},
		&service.AiMessageService{},
		&service.AiKnowledgeService{},
		&service.AiUsageLogService{},
		&service.AiQueryService{},
		&service.ScriptService{},
		&service.ScriptLogService{},
		&service.PlanService{},
		&service.PlanModuleService{},
		&service.PlanQuotaService{},
		&service.MfaService{},
		&service.UserCredentialService{},
		&service.TaskService{},
		&service.BackupArchiveService{},
		&service.FileService{},
		&service.LanguageService{},
		&service.TenantService{},
		&service.UserService{},
		&service.RoleService{},
		&service.PositionService{},
		&service.OrgUnitService{},
		&service.MenuService{},
		&service.ApiService{},
		&service.PermissionService{},
		&service.PermissionGroupService{},
		&service.PermissionAuditLogService{},
		&service.PolicyEvaluationLogService{},
		&service.LoginAuditLogService{},
		&service.ApiAuditLogService{},
		&service.OperationAuditLogService{},
		&service.DataAccessAuditLogService{},
		&service.InternalMessageService{},
		&service.InternalMessageCategoryService{},
		&service.InternalMessageRecipientService{},
		&service.CategoryService{},
		&service.BrandService{},
		&service.ProductService{},
		&service.ProductAttributeService{},
		&service.ProductAttributeValueService{},
		&service.SkuService{},
		&service.SkuPriceService{},
		&service.SkuAttributeCombinationService{},
		&service.StockAlertService{},
		&service.CartService{},
		&service.CartItemService{},
		&service.WishlistService{},
		&service.OrderService{},
		&service.OrderItemService{},
		&service.MemberTierService{},
		&service.PointsLedgerService{},
		&service.SeckillActivityService{},
		&service.GrouponService{},
		&service.PaymentChannelConfigService{},
		&service.PaymentTransactionService{},
		&service.PaymentRefundService{},
		&service.ShippingAddressService{},
		&service.ShipmentService{},
		&service.CouponTemplateService{},
		&service.PromotionService{},
		&service.StockOpLogService{},
		&service.UserCouponService{},
		&service.ShippingRateService{},
		&service.TaxRateService{},
		&service.CommentService{},
		&service.InteractionService{},
		&service.InteractionAdminService{},
		&service.InvoiceService{},
	)
	if err != nil {
		t.Fatalf("NewGrpcServer unexpected err: %v", err)
	}
	if srv == nil {
		t.Fatal("NewGrpcServer returned nil server")
	}
}

func TestNewAsynqServerNilConfigs(t *testing.T) {
	cases := []struct {
		name string
		cfg  *conf.Bootstrap
	}{
		{"nil bootstrap", nil},
		{"nil server", &conf.Bootstrap{}},
		{"nil asynq", &conf.Bootstrap{Server: &conf.Server{}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bctx := newTestBootstrapContext(tc.cfg)
			if srv := NewAsynqServer(bctx, nil, nil, nil, nil, nil, nil, nil); srv != nil {
				t.Fatalf("NewAsynqServer = %v, want nil", srv)
			}
		})
	}
}

func TestNewAsynqServerValid(t *testing.T) {
	mr := miniredis.RunT(t)
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Asynq: &conf.Server_Asynq{
				RedisClientOpts: &conf.Server_Asynq_Uri{Uri: "redis://" + mr.Addr()},
				Codec:           strPtr("json"),
				Location:        strPtr("UTC"),
				ShutdownTimeout: durationpb.New(2 * time.Second),
			},
		},
	}
	bctx := newTestBootstrapContext(cfg)
	taskSvc := newTestTaskService(t, bctx)
	orderSvc := &service.OrderService{}
	userCouponSvc := &service.UserCouponService{}
	stockAlertSvc := &service.StockAlertScannerService{}
	productSearchSvc := &service.ProductSearchService{}
	paymentTxSvc := &service.PaymentTransactionService{}
	grouponSvc := &service.GrouponService{}

	srv := NewAsynqServer(bctx, taskSvc, orderSvc, userCouponSvc, stockAlertSvc, productSearchSvc, paymentTxSvc, grouponSvc)
	if srv == nil {
		t.Fatal("NewAsynqServer returned nil server")
	}
}
