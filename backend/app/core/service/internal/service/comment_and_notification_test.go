package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
)

func TestParseCommentVerdict(t *testing.T) {
	v, err := parseCommentVerdict(`{"spam": true, "reason": "ad link"}`)
	assert.NoError(t, err)
	assert.True(t, v.Spam)
	assert.Equal(t, "ad link", v.Reason)

	// Tolerates markdown code fence and surrounding text
	v, err = parseCommentVerdict("Here is the result:\n```json\n{\"spam\":false,\"reason\":\"normal\"}\n```")
	assert.NoError(t, err)
	assert.False(t, v.Spam)
	assert.Equal(t, "normal", v.Reason)

	// Invalid JSON returns error
	_, err = parseCommentVerdict("not json at all")
	assert.Error(t, err)
}

func TestCommentService_ModerateNilDepsFailOpen(t *testing.T) {
	svc := &CommentService{}
	assert.NoError(t, svc.moderateCommentAI(context.Background(), "hello world"))
}

func TestOrderService_NotifyNilMessageServiceNoop(t *testing.T) {
	svc := &OrderService{}
	svc.notifyOrderStatus(context.Background(), 1, orderV1.Order_PAID)
	svc.notifyOrderCustom(context.Background(), 1, "t", "c")
	svc.notifyOrderRefundSuccess(context.Background(), 1, 100)
}
