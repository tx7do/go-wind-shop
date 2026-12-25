package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/paymentrefund"
	"go-wind-shop/app/core/service/internal/data/ent/paymenttransaction"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-shop/pkg/task"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"

	"github.com/tx7do/go-crud/viewer"

	appViewer "go-wind-shop/pkg/entgo/viewer"
)

type PaymentTransactionService struct {
	paymentV1.UnimplementedPaymentTransactionServiceServer

	log                  *logx.Helper
	repo                 *data.PaymentTransactionRepo
	orderService         *OrderService
	channelConfigService *PaymentChannelConfigService
	gatewayResolver      *PaymentGatewayResolver
	entClient            *entCrud.EntClient[*ent.Client]
	pointsLedgerService  *PointsLedgerService
}

func NewPaymentTransactionService(
	ctx *bootstrap.Context,
	repo *data.PaymentTransactionRepo,
	orderService *OrderService,
	channelConfigService *PaymentChannelConfigService,
	gatewayResolver *PaymentGatewayResolver,
	entClient *entCrud.EntClient[*ent.Client],
	pointsLedgerService *PointsLedgerService,
) *PaymentTransactionService {
	return &PaymentTransactionService{
		log:                  logx.New(ctx.NewLoggerHelper("payment-transaction/service/core-service")),
		repo:                 repo,
		orderService:         orderService,
		channelConfigService: channelConfigService,
		gatewayResolver:      gatewayResolver,
		entClient:            entClient,
		pointsLedgerService:  pointsLedgerService,
	}
}

func (s *PaymentTransactionService) List(ctx context.Context, req *paginationV1.PagingRequest) (*paymentV1.ListPaymentTransactionResponse, error) {
	return s.repo.List(ctx, req)
}

func (s *PaymentTransactionService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*paymentV1.CountPaymentTransactionResponse, error) {
	count, err := s.repo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &paymentV1.CountPaymentTransactionResponse{
		Count: int64(count),
	}, nil
}

func (s *PaymentTransactionService) Get(ctx context.Context, req *paymentV1.GetPaymentTransactionRequest) (*paymentV1.PaymentTransaction, error) {
	return s.repo.Get(ctx, req)
}

// RestoreOrderStockForRefund 转发到 OrderService.RestoreStockForRefund。
//
// 退款成功后需回补下单时扣减的库存。PaymentRefundService 已注入本 service，
// 由本方法转发到 OrderService，避免 PaymentRefundService 直接依赖 OrderService
// （OrderService 已被 PaymentTransactionService 依赖，本转发维持原依赖方向，
// 不引入循环）。
func (s *PaymentTransactionService) RestoreOrderStockForRefund(ctx context.Context, orderId int64) error {
	return s.orderService.RestoreStockForRefund(ctx, orderId)
}

// ForwardRefundPointsDeduct 转发到 PointsLedgerService 退款回冲（best-effort，
// 幂等；失败不影响退款状态）。
func (s *PaymentTransactionService) ForwardRefundPointsDeduct(ctx context.Context, orderId int64) {
	if s.pointsLedgerService == nil {
		return
	}
	if err := s.pointsLedgerService.DeductForOrder(ctx, orderId); err != nil {
		s.log.Errorf("deduct points for refunded order [%d] failed: %v", orderId, err)
	}
}

// NotifyOrderRefundSuccess 转发到 OrderService 发送退款成功站内通知（best-effort，
// 通知失败不影响退款状态）。amount 为最小货币单位（分）。
func (s *PaymentTransactionService) NotifyOrderRefundSuccess(ctx context.Context, orderId int64, amount int64) {
	s.orderService.notifyOrderRefundSuccess(ctx, orderId, amount)
}

// Create 创建支付流水。
//
// MVP 阶段支付网关为 STUB：创建即"成功"——流水状态直接置 SUCCEEDED，
// 并在进程内推进关联订单状态 PENDING_PAYMENT→PAID（带 expected_status 前置条件，
// 乐观并发防覆盖）。真实网关（Stripe/PayPal webhook）接入后，此处改为创建 PENDING 流水，
// 由 webhook 回调更新 SUCCEEDED 再触发 MarkPaid。
func (s *PaymentTransactionService) Create(ctx context.Context, req *paymentV1.CreatePaymentTransactionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, paymentV1.ErrorBadRequest("invalid parameter")
	}

	// 强制置 SUCCEEDED（MVP stub，忽略客户端传入）。
	succeeded := paymentV1.PaymentTransaction_SUCCEEDED
	req.Data.Status = &succeeded

	if err := s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	// 进程内推进关联订单为 PAID（MarkPaid 路径）。
	// 仅当流水携带 order_id 时触发。expected_status 前置条件防并发覆盖终态。
	orderId := req.Data.GetOrderId()
	if orderId != 0 {
		paid := orderV1.Order_PAID
		updateReq := &orderV1.UpdateOrderRequest{
			Id: orderId,
			Data: &orderV1.Order{
				Status: &paid,
			},
			ExpectedStatus: []orderV1.Order_Status{orderV1.Order_PENDING_PAYMENT},
		}
		if _, uErr := s.orderService.Update(ctx, updateReq); uErr != nil {
			s.log.Errorf("mark order [%d] as PAID after payment stub failed: %v", orderId, uErr)
			// 支付已"成功"但订单状态推进失败。MVP 不退款（stub 无真实扣款），
			// 订单保持 PENDING_PAYMENT 由超时任务兜底取消。
		}
	}

	return &emptypb.Empty{}, nil
}

func (s *PaymentTransactionService) Update(ctx context.Context, req *paymentV1.UpdatePaymentTransactionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, paymentV1.ErrorBadRequest("invalid parameter")
	}

	// 支付流水状态机校验：状态变更须先查库确认当前状态，仅允许白名单内转换。
	//   SUCCEEDED → REFUNDED   （退款联动，由 PaymentRefundService.Update 调用）
	//   PENDING → FAILED/SUCCEEDED  （支付回调，真实网关接入后）
	//   SUCCEEDED → FAILED  （仅系统上下文：ExpireOrderByTimeout 的孤儿支付清理，
	//     消除"支付 stub 成功但订单已取消"的遗留流水。普通调用方拒绝此转换。）
	// 其他转换（含 REFUNDED→任意、FAILED→任意）拒绝。
	// 这防止退款联动把流水翻 REFUNDED 后，又被并发 Update 翻回 SUCCEEDED。
	// 系统上下文判断由 isAllowedTxTransition 内 viewer.FromContext 完成，
	// 消除"状态机只守 service.Update 入口、而清理/联动走 ent builder 旁路"的缺口。
	targetStatus := req.Data.GetStatus()
	if targetStatus != paymentV1.PaymentTransaction_STATUS_UNSPECIFIED && req.GetId() != 0 {
		existing, gErr := s.repo.Get(ctx, &paymentV1.GetPaymentTransactionRequest{
			QueryBy: &paymentV1.GetPaymentTransactionRequest_Id{Id: req.GetId()},
		})
		if gErr != nil || existing == nil {
			return nil, paymentV1.ErrorBadRequest("payment transaction not found")
		}
		if !isAllowedTxTransition(ctx, existing.GetStatus(), targetStatus) {
			s.log.Warnf("illegal payment transaction status transition: %v -> %v", existing.GetStatus(), targetStatus)
			return nil, paymentV1.ErrorBadRequest("illegal payment transaction status transition: %v -> %v", existing.GetStatus(), targetStatus)
		}
	}

	if err := s.repo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// isAllowedTxTransition 校验支付流水状态转换是否在允许列表内。
// 普通调用方仅允许：
//
//	PENDING → SUCCEEDED / FAILED   （支付回调）
//	SUCCEEDED → REFUNDED            （退款联动）
//
// 系统上下文（ExpireOrderByTimeout 注入的 SystemViewer）额外允许：
//
//	SUCCEEDED → FAILED  （孤儿支付清理）
//
// 终态 REFUNDED/FAILED 对所有调用方均为吸收态无出边。
func isAllowedTxTransition(ctx context.Context, from, to paymentV1.PaymentTransaction_Status) bool {
	allowed := map[paymentV1.PaymentTransaction_Status]map[paymentV1.PaymentTransaction_Status]bool{
		paymentV1.PaymentTransaction_PENDING: {
			paymentV1.PaymentTransaction_SUCCEEDED: true,
			paymentV1.PaymentTransaction_FAILED:    true,
		},
		paymentV1.PaymentTransaction_SUCCEEDED: {
			paymentV1.PaymentTransaction_REFUNDED: true,
		},
	}
	// 系统上下文口子：ExpireOrderByTimeout 的孤儿支付清理需 SUCCEEDED→FAILED。
	vc, exist := viewer.FromContext(ctx)
	if exist && vc.IsSystemContext() {
		if allowed[paymentV1.PaymentTransaction_SUCCEEDED] == nil {
			allowed[paymentV1.PaymentTransaction_SUCCEEDED] = map[paymentV1.PaymentTransaction_Status]bool{}
		}
		allowed[paymentV1.PaymentTransaction_SUCCEEDED][paymentV1.PaymentTransaction_FAILED] = true
	}
	allowedTo, ok := allowed[from]
	if !ok {
		return false
	}
	return allowedTo[to]
}

func (s *PaymentTransactionService) Delete(ctx context.Context, req *paymentV1.DeletePaymentTransactionRequest) (*emptypb.Empty, error) {
	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// channelPaymentMethod 渠道类型 → 流水支付方式枚举映射。
func channelPaymentMethod(channel paymentV1.PaymentChannelType) paymentV1.PaymentMethod {
	switch channel {
	case paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_NATIVE,
		paymentV1.PaymentChannelType_PAYMENT_CHANNEL_WECHAT_H5:
		return paymentV1.PaymentMethod_WECHAT
	case paymentV1.PaymentChannelType_PAYMENT_CHANNEL_ALIPAY_PAGE:
		return paymentV1.PaymentMethod_ALIPAY
	case paymentV1.PaymentChannelType_PAYMENT_CHANNEL_MOCK:
		return paymentV1.PaymentMethod_MOCK
	default:
		return paymentV1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}
}

// CreatePaymentIntent 创建支付意图：校验订单归属与待支付态 → 幂等落 PENDING 流水
// → 带回渠道配置（凭据解密，仅经 core→BFF gRPC 内网传递）。
//
// 网关下单（二维码/跳转链接）由 BFF 执行；本方法不外联任何网关。
// 金额取服务端订单 total_amount，不信任客户端。
func (s *PaymentTransactionService) CreatePaymentIntent(ctx context.Context, req *paymentV1.CreatePaymentIntentRequest) (*paymentV1.CreatePaymentIntentResponse, error) {
	if req == nil || req.GetOrderId() == 0 || req.GetChannelId() == 0 || req.GetUserId() == 0 {
		return nil, paymentV1.ErrorBadRequest("order_id, channel_id, user_id are required")
	}
	if req.GetIdempotencyKey() == "" {
		return nil, paymentV1.ErrorBadRequest("idempotency_key is required")
	}

	cfg, credJSON, err := s.channelConfigService.GetDecryptedCredentials(ctx, req.GetChannelId())
	if err != nil {
		return nil, err
	}
	// 凭据以内网明文形式经 gRPC 下发 BFF（C 端响应模型不含 credentials 字段）
	cfg.Credentials = trans.Ptr(credJSON)

	order, gErr := s.orderService.Get(ctx, &orderV1.GetOrderRequest{
		QueryBy: &orderV1.GetOrderRequest_Id{Id: req.GetOrderId()},
	})
	if gErr != nil || order == nil {
		return nil, paymentV1.ErrorBadRequest("order not found")
	}
	if order.GetStatus() != orderV1.Order_PENDING_PAYMENT {
		return nil, paymentV1.ErrorBadRequest("order [%d] is not pending payment (current: %v)", order.GetId(), order.GetStatus())
	}
	if order.GetUserId() != req.GetUserId() {
		return nil, paymentV1.ErrorForbidden("order does not belong to current user")
	}
	if order.GetTotalAmount() <= 0 {
		return nil, paymentV1.ErrorBadRequest("order [%d] has non-positive payable amount", order.GetId())
	}

	// 幂等：同租户同幂等键已有流水（重试/回调竞态）须校验归属一致后返回既有流水，
	// 防止猜测他人 idempotency_key 越权读取他人支付流水。
	if existing := s.findByIdempotencyKey(ctx, req.GetIdempotencyKey()); existing != nil {
		if err := validateIdempotentIntentOwner(existing, req.GetUserId(), req.GetOrderId()); err != nil {
			return nil, err
		}
		return &paymentV1.CreatePaymentIntentResponse{
			Transaction: existing,
			Channel:     cfg,
			Subject:     paymentSubject(order),
		}, nil
	}

	currency := order.GetCurrency()
	if currency == "" {
		currency = "CNY"
	}
	status := paymentV1.PaymentTransaction_PENDING
	tx := &paymentV1.PaymentTransaction{
		OrderId:        order.Id,
		UserId:         trans.Ptr(req.GetUserId()),
		Amount:         trans.Ptr(order.GetTotalAmount()),
		Status:         &status,
		Currency:       &currency,
		BusinessRefId:  order.BusinessRefId,
		IdempotencyKey: trans.Ptr(req.GetIdempotencyKey()),
		PaymentMethod:  channelPaymentMethod(cfg.GetChannel()).Enum(),
		BusinessType:   paymentV1.BusinessType_BUSINESS_TYPE_CONSUME.Enum(),
		TenantId:       order.TenantId,
		CreatedBy:      trans.Ptr(req.GetUserId()),
	}
	if err := s.repo.Create(ctx, &paymentV1.CreatePaymentTransactionRequest{Data: tx}); err != nil {
		return nil, err
	}

	// Create 返回 empty，按幂等键回查拿自增 ID（并发下也天然取到唯一行）。
	created := s.findByIdempotencyKey(ctx, req.GetIdempotencyKey())
	if created == nil {
		return nil, paymentV1.ErrorInternalServerError("payment transaction lookup after create failed")
	}

	s.log.Infof("payment intent created: tx=%d order=%d channel=%s amount=%d user=%d",
		created.GetId(), order.GetId(), cfg.GetChannel(), created.GetAmount(), req.GetUserId())

	return &paymentV1.CreatePaymentIntentResponse{
		Transaction: created,
		Channel:     cfg,
		Subject:     paymentSubject(order),
	}, nil
}

// ConfirmPayment 确认支付：BFF 网关回调验签后 / MOCK 渠道确认时调用。
// 幂等：已 SUCCEEDED 直接幂等成功；金额不符拒绝；成功后推进订单 PAID。
func (s *PaymentTransactionService) ConfirmPayment(ctx context.Context, req *paymentV1.ConfirmPaymentRequest) (*paymentV1.ConfirmPaymentResponse, error) {
	if req == nil || req.GetTransactionId() == 0 {
		return nil, paymentV1.ErrorBadRequest("transaction_id is required")
	}

	tx, gErr := s.repo.Get(ctx, &paymentV1.GetPaymentTransactionRequest{
		QueryBy: &paymentV1.GetPaymentTransactionRequest_Id{Id: req.GetTransactionId()},
	})
	if gErr != nil || tx == nil {
		return nil, paymentV1.ErrorBadRequest("payment transaction not found")
	}

	// 幂等重放：网关会重复回调，已成功的流水直接幂等成功。
	if tx.GetStatus() == paymentV1.PaymentTransaction_SUCCEEDED {
		return &paymentV1.ConfirmPaymentResponse{
			TransactionId: tx.GetId(),
			Status:        tx.GetStatus(),
			OrderId:       tx.GetOrderId(),
			FirstSuccess:  false,
		}, nil
	}
	if tx.GetStatus() != paymentV1.PaymentTransaction_PENDING {
		return nil, paymentV1.ErrorBadRequest("payment transaction [%d] is not confirmable (current: %v)", tx.GetId(), tx.GetStatus())
	}

	// 金额核验：回调金额 ≠ 应付金额 → 拒绝确认（保留 PENDING 供人工排查）。
	if req.GetPaidAmount() != tx.GetAmount() {
		s.log.Warnf("payment amount mismatch: tx=%d expect=%d got=%d gateway_no=%s",
			tx.GetId(), tx.GetAmount(), req.GetPaidAmount(), req.GetGatewayTradeNo())
		return nil, paymentV1.ErrorBadRequest("paid amount mismatch")
	}

	// 原子条件更新 PENDING -> SUCCEEDED（SQL 级 CAS）：
	// 并发回调到达时，有且仅有 1 个请求命中 affected==1 并返回 FirstSuccess=true；
	// 其余并发请求回查后幂等返回 FirstSuccess=false，避免重复推进订单与入账积分。
	succeeded := paymentV1.PaymentTransaction_SUCCEEDED
	affected, uErr := s.entClient.Client().PaymentTransaction.Update().
		SetStatus(paymenttransaction.StatusPaymentTransactionStatusSucceeded).
		SetGatewayTradeNo(req.GetGatewayTradeNo()).
		SetUpdatedAt(time.Now()).
		Where(
			paymenttransaction.IDEQ(req.GetTransactionId()),
			paymenttransaction.StatusEQ(paymenttransaction.StatusPaymentTransactionStatusPending),
		).
		Save(ctx)
	if uErr != nil && !ent.IsNotFound(uErr) {
		return nil, uErr
	}
	if isPreconditionMissed(affected, uErr) {
		latest, lErr := s.repo.Get(ctx, &paymentV1.GetPaymentTransactionRequest{
			QueryBy: &paymentV1.GetPaymentTransactionRequest_Id{Id: req.GetTransactionId()},
		})
		if lErr == nil && latest != nil && latest.GetStatus() == paymentV1.PaymentTransaction_SUCCEEDED {
			return &paymentV1.ConfirmPaymentResponse{
				TransactionId: latest.GetId(),
				Status:        latest.GetStatus(),
				OrderId:       latest.GetOrderId(),
				FirstSuccess:  false,
			}, nil
		}
		return nil, paymentV1.ErrorBadRequest("payment transaction [%d] is not confirmable", req.GetTransactionId())
	}

	// 推进关联订单 PENDING_PAYMENT→PAID（expected_status 乐观并发防覆盖，
	// 与超时取消/确认收货的并发路径互斥）。失败不回滚流水——钱已收，订单状态
	// 由人工/对账处理（如订单已被超时取消，走退款流程）。
	orderId := tx.GetOrderId()
	if orderId != 0 {
		paid := orderV1.Order_PAID
		if _, uErr := s.orderService.Update(ctx, &orderV1.UpdateOrderRequest{
			Id:             orderId,
			Data:           &orderV1.Order{Status: &paid},
			ExpectedStatus: []orderV1.Order_Status{orderV1.Order_PENDING_PAYMENT},
		}); uErr != nil {
			s.log.Errorf("mark order [%d] as PAID after payment confirm failed: %v", orderId, uErr)
		} else if tx.GetUserId() != 0 && s.pointsLedgerService != nil {
			// 会员积分入账（best-effort，幂等；失败不影响支付主流程）
			if aErr := s.pointsLedgerService.AwardForOrder(ctx, tx.GetUserId(), orderId, tx.GetAmount()); aErr != nil {
				s.log.Errorf("award points for order [%d] failed: %v", orderId, aErr)
			}
		}
	}

	s.log.Infof("payment confirmed: tx=%d order=%d amount=%d gateway_no=%s first=true",
		tx.GetId(), orderId, tx.GetAmount(), req.GetGatewayTradeNo())

	return &paymentV1.ConfirmPaymentResponse{
		TransactionId: tx.GetId(),
		Status:        succeeded,
		OrderId:       tx.GetOrderId(),
		FirstSuccess:  true,
	}, nil
}

// validateIdempotentIntentOwner 校验幂等命中的既有支付流水与本次请求归属一致。
func validateIdempotentIntentOwner(existing *paymentV1.PaymentTransaction, userId, orderId int64) error {
	if existing == nil {
		return nil
	}
	if existing.GetUserId() != userId || existing.GetOrderId() != orderId {
		return paymentV1.ErrorConflict("idempotency_key already used for another payment intent")
	}
	return nil
}

// buildIdempotencyKeyQuery 使用 json.Marshal 安全构造查询 JSON，防止特殊字符注入。
func buildIdempotencyKeyQuery(key string) string {
	raw, _ := json.Marshal(map[string]string{"idempotency_key": key})
	return string(raw)
}

// findByIdempotencyKey 按幂等键查流水（租户隔离由隐私层按 viewer 注入）。
func (s *PaymentTransactionService) findByIdempotencyKey(ctx context.Context, key string) *paymentV1.PaymentTransaction {
	ret, err := s.repo.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: buildIdempotencyKeyQuery(key),
		},
	})
	if err != nil || ret == nil || len(ret.GetItems()) == 0 {
		return nil
	}
	return ret.Items[0]
}

// paymentSubject 网关商品标题（订单摘要）。
func paymentSubject(order *orderV1.Order) string {
	ref := order.GetBusinessRefId()
	if ref == "" {
		ref = fmt.Sprintf("%d", order.GetId())
	}
	return fmt.Sprintf("订单支付 %s", ref)
}

// reconcileStaleCutoff 陈旧 PENDING 流水的对账门槛：创建超过该时长仍未确认，
// 视为回调可能丢失/延迟，主动查渠道。
const reconcileStaleCutoff = 10 * time.Minute

// reconcileBatchSize 单轮对账扫描的流水上限（防止极端积压拖垮单轮任务）。
const reconcileBatchSize = 100

// refundDriftWindow 退款漂移检测窗口：只核查最近 48 小时内确认的退款
// （微信退款异步失败极少且集中在受理后短时间内；更久远的异常走人工对账）。
const refundDriftWindow = 48 * time.Hour

// refundDriftBatchSize 单轮退款漂移检测上限。
const refundDriftBatchSize = 50

// HandlePaymentReconcile 支付对账周期任务处理器（asynq 注册，SystemViewer 上下文）。
//
// 扫描超过 reconcileStaleCutoff 仍 PENDING 的网关渠道流水，逐条主动查询渠道侧
// 状态并自愈：
//   - 渠道已支付 → ConfirmPayment 补确认（幂等；金额核验不过则保留 PENDING 待人工）
//   - 渠道已关闭/支付失败 → 流水收敛为 FAILED（PENDING→FAILED 白名单内）
//   - 未支付/查不到 → 保持 PENDING（订单超时取消路径会联动关单兜底）
//
// MOCK 渠道与记账型渠道（BALANCE/OFFLINE）无网关查询语义，解析层自然跳过。
func (s *PaymentTransactionService) HandlePaymentReconcile(taskType string, taskData *task.PaymentReconcileTaskData) error {
	ctx := appViewer.NewSystemViewerContext(context.Background())
	s.log.Infow("msg", "payment reconcile started", "task_type", taskType, "name", taskData.GetName())

	cutoff := time.Now().Add(-reconcileStaleCutoff)
	pendingLabel := []paymenttransaction.PaymentMethod{"WECHAT", "ALIPAY"}
	s.log.Infow("msg", "payment reconcile querying stale pendings")

	stales, err := s.entClient.Client().PaymentTransaction.Query().
		Where(
			paymenttransaction.StatusEQ(paymenttransaction.StatusPaymentTransactionStatusPending),
			paymenttransaction.PaymentMethodIn(pendingLabel...),
			paymenttransaction.CreatedAtLT(cutoff),
		).
		Order(ent.Desc(paymenttransaction.FieldID)).
		Limit(reconcileBatchSize).
		All(ctx)
	s.log.Infow("msg", "payment reconcile query returned", "rows", len(stales))
	if err != nil {
		s.log.Errorf("payment reconcile query stale pendings failed: %v", err)
		return err
	}
	if len(stales) == 0 {
		// 无陈旧待查流水也照常跑退款漂移检测（两者独立）
		s.reconcileRefundDrift(ctx)
		return nil
	}

	confirmed, closed, skipped := 0, 0, 0
	for _, txEnt := range stales {
		txId := txEnt.ID
		if txId == 0 {
			continue
		}
		pm := paymentV1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
		if txEnt.PaymentMethod != nil {
			if v, ok := paymentV1.PaymentMethod_value[string(*txEnt.PaymentMethod)]; ok {
				pm = paymentV1.PaymentMethod(v)
			}
		}

		gw, rErr := s.gatewayResolver.ByPaymentMethod(ctx, pm)
		if rErr != nil {
			s.log.Errorf("payment reconcile resolve gateway for tx [%d] failed: %v", txId, rErr)
			skipped++
			continue
		}
		if gw == nil {
			skipped++
			continue
		}

		qr, qErr := gw.QueryOrder(ctx, strconv.FormatInt(int64(txId), 10))
		if qErr != nil {
			s.log.Errorf("payment reconcile query order for tx [%d] failed: %v", txId, qErr)
			skipped++
			continue
		}
		if qr == nil {
			skipped++
			continue
		}

		switch {
		case qr.Success:
			if _, cErr := s.ConfirmPayment(ctx, &paymentV1.ConfirmPaymentRequest{
				TransactionId:  txId,
				GatewayTradeNo: qr.GatewayTradeNo,
				PaidAmount:     qr.PaidCents,
			}); cErr != nil {
				// 金额不符等确认失败：保留 PENDING 待人工排查（日志告警）
				s.log.Errorf("payment reconcile confirm tx [%d] failed: %v", txId, cErr)
				skipped++
				continue
			}
			s.log.Infow("msg", "payment reconcile confirmed stale paid tx",
				"tx_id", txId, "gateway_trade_no", qr.GatewayTradeNo, "amount", qr.PaidCents)
			confirmed++
		case isGatewayClosedState(pm, qr.TradeState):
			failed := paymentV1.PaymentTransaction_FAILED
			if _, uErr := s.Update(ctx, &paymentV1.UpdatePaymentTransactionRequest{
				Id: txId,
				Data: &paymentV1.PaymentTransaction{
					Status:         &failed,
					GatewayTradeNo: trans.Ptr(qr.GatewayTradeNo),
				},
			}); uErr != nil {
				s.log.Errorf("payment reconcile close tx [%d] failed: %v", txId, uErr)
				skipped++
				continue
			}
			s.log.Infow("msg", "payment reconcile closed stale tx", "tx_id", txId, "state", qr.TradeState)
			closed++
		default:
			skipped++
		}
	}

	s.reconcileRefundDrift(ctx)

	s.log.Infow("msg", "payment reconcile done",
		"scanned", len(stales), "confirmed", confirmed, "closed", closed, "skipped", skipped)
	return nil
}

// reconcileRefundDrift 退款漂移检测：渠道已受理（本系统记 SUCCEEDED）的退款，
// 若渠道侧后续异步失败（ABNORMAL/CLOSED），本系统的 REFUNDED 记账与资金实况
// 就会出现漂移。此处只告警不自动改状态——补偿级联太深（库存已回补、站内信
// 已发），自动回滚的风险大于收益，异常单交由人工核对后走管理端处理。
func (s *PaymentTransactionService) reconcileRefundDrift(ctx context.Context) {
	refunds, err := s.entClient.Client().PaymentRefund.Query().
		Where(
			paymentrefund.StatusEQ(paymentrefund.StatusPaymentRefundStatusSucceeded),
			paymentrefund.UpdatedAtGTE(time.Now().Add(-refundDriftWindow)),
		).
		Order(ent.Desc(paymentrefund.FieldID)).
		Limit(refundDriftBatchSize).
		All(ctx)
	if err != nil {
		s.log.Errorf("refund drift query failed: %v", err)
		return
	}
	if len(refunds) == 0 {
		return
	}

	for _, rf := range refunds {
		refundId := rf.ID
		if refundId == 0 || rf.TransactionID == nil || *rf.TransactionID == 0 {
			continue
		}
		txEnt, txErr := s.entClient.Client().PaymentTransaction.Query().
			Where(paymenttransaction.IDEQ(*rf.TransactionID)).
			Only(ctx)
		if txErr != nil || txEnt == nil || txEnt.PaymentMethod == nil {
			continue
		}
		if *txEnt.PaymentMethod != "WECHAT" {
			// 支付宝退款同步受理无独立退款单状态口径；MOCK/记账型无资金
			continue
		}

		gw, rErr := s.gatewayResolver.ByPaymentMethod(ctx, paymentV1.PaymentMethod_WECHAT)
		if rErr != nil || gw == nil {
			s.log.Errorf("refund drift resolve gateway for refund [%d] failed: %v", refundId, rErr)
			continue
		}

		qr, qErr := gw.QueryRefund(ctx, strconv.FormatInt(int64(refundId), 10))
		if qErr != nil {
			s.log.Errorf("refund drift query refund [%d] failed: %v", refundId, qErr)
			continue
		}
		if qr == nil {
			continue
		}
		if qr.Status == "ABNORMAL" || qr.Status == "CLOSED" {
			s.log.Errorf("REFUND DRIFT ALERT: refund [%d] (tx [%d]) is %s at gateway "+
				"but recorded SUCCEEDED locally — 退款渠道侧异常，资金未退回，"+
				"请人工核对后处理（勿自动改状态）", refundId, *rf.TransactionID, qr.Status)
		}
	}
	s.log.Infow("msg", "refund drift scan done", "checked", len(refunds))
}

// isGatewayClosedState 判断渠道侧状态是否为终态关闭/失败（可把 PENDING 收敛为 FAILED）。
func isGatewayClosedState(pm paymentV1.PaymentMethod, state string) bool {
	switch pm {
	case paymentV1.PaymentMethod_WECHAT:
		switch state {
		case "CLOSED", "REVOKED", "PAYERROR":
			return true
		}
		return false
	case paymentV1.PaymentMethod_ALIPAY:
		return state == "TRADE_CLOSED"
	default:
		return false
	}
}
