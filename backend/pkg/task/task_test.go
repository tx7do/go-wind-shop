package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateOrderTimeoutTaskID(t *testing.T) {
	assert.Equal(t, "order_timeout:42", CreateOrderTimeoutTaskID(42))
	assert.Equal(t, "order_timeout:0", CreateOrderTimeoutTaskID(0))
	assert.Equal(t, "order_timeout", OrderTimeoutTaskType)
}
