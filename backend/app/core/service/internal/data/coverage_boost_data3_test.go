package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tx7do/go-crud/viewer"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	appViewer "go-wind-shop/pkg/entgo/viewer"
)

func TestInteractionRepo_FullLikeUnlikePurgeFlows(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	repo := NewInteractionRepo(bCtx, env.entClient)

	uCtx := viewer.WithContext(env.ctx, appViewer.NewUserViewer(10, 1, 0, "", 0))
	const targetType = interactionV1.TargetType_TARGET_TYPE_COMMENT
	const targetID int64 = 500
	const uid int64 = 10

	// Like + idempotent second Like
	liked, cnt1, err := repo.Like(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	assert.True(t, liked)
	assert.Equal(t, int32(1), cnt1)

	liked2, cnt2, err := repo.Like(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	assert.True(t, liked2)
	assert.Equal(t, int32(1), cnt2)

	// GetCounts & GetInteractionStatus
	counts, err := repo.GetCounts(uCtx, targetType, []int64{targetID, 999}, []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE})
	require.NoError(t, err)
	assert.NotEmpty(t, counts)

	status, err := repo.GetInteractionStatus(uCtx, uid, targetType, []int64{targetID, 999})
	require.NoError(t, err)
	require.NotNil(t, status[targetID])
	assert.True(t, status[targetID].GetLiked())

	// Unlike + idempotent second Unlike
	ul, ucnt, err := repo.Unlike(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	assert.False(t, ul)
	assert.Equal(t, int32(0), ucnt)

	ul2, ucnt2, err := repo.Unlike(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	assert.False(t, ul2)
	assert.Equal(t, int32(0), ucnt2)

	// Re-like then PurgeUserInteractions & PurgeTargetInteractions & ResetCounter
	_, _, err = repo.Like(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	_, _, err = repo.Like(uCtx, uid, targetType, targetID+1)
	require.NoError(t, err)

	_, err = repo.PurgeUserInteractions(env.ctx, uid)
	require.NoError(t, err)
	_, _, err = repo.Like(uCtx, uid, targetType, targetID)
	require.NoError(t, err)
	_, err = repo.PurgeTargetInteractions(env.ctx, targetType, targetID)
	require.NoError(t, err)
	_, err = repo.ResetCounter(env.ctx, targetType, targetID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
}
