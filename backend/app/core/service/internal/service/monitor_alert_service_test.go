package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	monitorAlertV1 "go-wind-shop/api/gen/go/monitor_alert/service/v1"
	notificationV1 "go-wind-shop/api/gen/go/notification/service/v1"
	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/pkg/task"
)

type fakeNotifier struct {
	sent int
	err  error
}

func (f *fakeNotifier) SendDirect(_ context.Context, _ *notificationV1.SendDirectNotificationRequest) (*notificationV1.SendNotificationResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.sent++
	return &notificationV1.SendNotificationResponse{DeliveryId: int64(f.sent), Status: notificationV1.DeliveryStatus_SENT}, nil
}

func TestMonitorAlertService_CRUDAndEvaluate(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	repo := data.NewMonitorAlertRuleRepo(bCtx, env.entClient)
	svc := NewMonitorAlertService(bCtx, repo, env.entClient, nil)
	fn := &fakeNotifier{}
	svc.RegisterNotifier(fn)

	// Validation helpers
	assert.Error(t, validateAlertRule(nil))
	assert.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{}))
	assert.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum()}))
	assert.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Channel: notificationV1.Channel_EMAIL.Enum(), Target: trans.Ptr("a")}))
	assert.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Channel: notificationV1.Channel_EMAIL.Enum(), Target: trans.Ptr("a@b.com")}))
	assert.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Channel: notificationV1.Channel_EMAIL.Enum(), Target: trans.Ptr("a@b.com"), Op: monitorAlertV1.AlertOp_GE.Enum()}))

	// isBreached & alertText & normalizeLocaleTag
	assert.True(t, isBreached(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()}, 1))
	assert.False(t, isBreached(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()}, 0))
	assert.True(t, isBreached(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Op: monitorAlertV1.AlertOp_LE.Enum(), Threshold: trans.Ptr(float64(5))}, 3))
	assert.True(t, isBreached(&monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Op: monitorAlertV1.AlertOp_GE.Enum(), Threshold: trans.Ptr(float64(5))}, 6))
	title, body := alertText(alertLocaleEnUS, &monitorAlertV1.MonitorAlertRule{Name: trans.Ptr("HighG"), Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Op: monitorAlertV1.AlertOp_GE.Enum(), Threshold: trans.Ptr(float64(1))}, 5, false, time.Now())
	assert.Contains(t, title, "Alert")
	assert.Contains(t, body, "GO_GOROUTINES")
	title, _ = alertText(alertLocaleZhCN, &monitorAlertV1.MonitorAlertRule{Name: trans.Ptr("HighG")}, 0, true, time.Now())
	assert.Contains(t, title, "已恢复")
	assert.Equal(t, "en-us", normalizeLocaleTag(" EN_US "))

	// Platform admin context check
	uCtx := newUserCtx(1, 0)
	// Create rule that fires immediately (GO_GOROUTINES >= 1)
	created, err := svc.CreateMonitorAlertRule(uCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:            trans.Ptr("Goroutines > 1"),
			Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
			Op:              monitorAlertV1.AlertOp_GE.Enum(),
			Threshold:       trans.Ptr(float64(1)),
			Channel:         notificationV1.Channel_EMAIL.Enum(),
			Target:          trans.Ptr("ops@example.com"),
			CooldownMinutes: trans.Ptr(uint32(30)),
			IsEnabled:       trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, created.GetId())

	// List / Get / Update
	listResp, err := svc.ListMonitorAlertRule(uCtx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Len(t, listResp.GetItems(), 1)

	got, err := svc.GetMonitorAlertRule(uCtx, &monitorAlertV1.GetMonitorAlertRuleRequest{Id: created.GetId()})
	require.NoError(t, err)
	assert.Equal(t, "Goroutines > 1", got.GetName())

	// Evaluate -> fires alert!
	evalResp, err := svc.EvaluateMonitorAlerts(uCtx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	require.NoError(t, err)
	require.Len(t, evalResp.GetOutcomes(), 1)
	assert.True(t, evalResp.GetOutcomes()[0].GetFiring())
	assert.True(t, evalResp.GetOutcomes()[0].GetNotified())
	assert.Equal(t, 1, fn.sent)

	// Re-evaluate immediately -> still firing, within cooldown -> not notified
	evalResp2, err := svc.EvaluateMonitorAlerts(uCtx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	require.NoError(t, err)
	assert.False(t, evalResp2.GetOutcomes()[0].GetNotified())

	// Update to very high threshold -> recovers!
	_, err = svc.UpdateMonitorAlertRule(uCtx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{
		Id: created.GetId(),
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:            trans.Ptr("Goroutines > 1M"),
			Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
			Op:              monitorAlertV1.AlertOp_GE.Enum(),
			Threshold:       trans.Ptr(float64(1000000)),
			Channel:         notificationV1.Channel_WEBHOOK.Enum(),
			Target:          trans.Ptr("https://example.com/hook"),
			CooldownMinutes: trans.Ptr(uint32(30)),
			IsEnabled:       trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	require.NoError(t, svc.AsyncMonitorAlertScan("monitor.alert.scan", &task.MonitorAlertScanTaskData{}))
	assert.Equal(t, 2, fn.sent)

	// Metric probes
	_, err = svc.metricValue(env.ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_MEM_ALLOC_MB.Enum()})
	require.NoError(t, err)
	_, err = svc.metricValue(env.ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_OPEN_CONNECTIONS.Enum()})
	require.NoError(t, err)
	val, err := svc.metricValue(env.ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()})
	require.NoError(t, err)
	assert.Equal(t, float64(0), val)
	_, err = svc.metricValue(env.ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_REDIS_DB_SIZE.Enum()})
	assert.Error(t, err)

	// Delete
	_, err = svc.DeleteMonitorAlertRule(uCtx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{Id: created.GetId()})
	require.NoError(t, err)
}
