package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCommentVerdict_AndNilGuards(t *testing.T) {
	v, err := parseCommentVerdict(`{"spam":true,"reason":"seo link"}`)
	require.NoError(t, err)
	assert.True(t, v.Spam)
	assert.Equal(t, "seo link", v.Reason)

	// Tolerates markdown fences and surrounding prose
	v, err = parseCommentVerdict("Here is the result:\n```json\n{\"spam\":false,\"reason\":\"ok\"}\n```")
	require.NoError(t, err)
	assert.False(t, v.Spam)

	_, err = parseCommentVerdict("not json at all")
	assert.Error(t, err)

	ctx := context.Background()
	cSvc := &CommentService{}
	_, err = cSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = cSvc.Update(ctx, nil)
	assert.Error(t, err)

	wSvc := &WishlistService{}
	_, err = wSvc.Create(ctx, nil)
	assert.Error(t, err)

	oiSvc := &OrderItemService{}
	_, err = oiSvc.Create(ctx, nil)
	assert.Error(t, err)
	_, err = oiSvc.Update(ctx, nil)
	assert.Error(t, err)
}
