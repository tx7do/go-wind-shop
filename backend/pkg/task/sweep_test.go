package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSweepTaskDataGetName(t *testing.T) {
	var nilGroupon *GrouponSweepTaskData
	assert.Equal(t, "", nilGroupon.GetName())
	assert.Equal(t, "g1", (&GrouponSweepTaskData{Name: "g1"}).GetName())
	assert.Equal(t, "groupon_sweep", GrouponSweepTaskType)

	var nilOrder *OrderSweepTaskData
	assert.Equal(t, "", nilOrder.GetName())
	assert.Equal(t, "o1", (&OrderSweepTaskData{Name: "o1"}).GetName())
	assert.Equal(t, "order_sweep", OrderSweepTaskType)

	var nilPay *PaymentReconcileTaskData
	assert.Equal(t, "", nilPay.GetName())
	assert.Equal(t, "p1", (&PaymentReconcileTaskData{Name: "p1"}).GetName())
	assert.Equal(t, "payment_reconcile", PaymentReconcileTaskType)
}
