package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestBackupArchiveService_GuardsAndNilMinio(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	backupRepo := data.NewBackupRepo(bCtx, env.entClient)
	svc := NewBackupArchiveService(bCtx, backupRepo, nil)

	// Helpers
	assert.NoError(t, guardBackupKey("shop/2026/01/01/manual.json.gz"))
	assert.Error(t, guardBackupKey("other/manual.json.gz"))
	assert.Error(t, guardBackupKey("shop/../secret.json.gz"))
	assert.Equal(t, "manual.json.gz", backupDisplayName("shop/2026/01/01/manual.json.gz"))
	assert.Equal(t, "x.gz", backupDisplayName("shop/x.gz"))

	// Nil MinIO client behavior
	listResp, err := svc.ListBackupArchives(env.ctx, &taskV1.ListBackupArchivesRequest{})
	require.NoError(t, err)
	assert.False(t, listResp.GetSummary().GetStorageConfigured())
	assert.Empty(t, listResp.GetItems())

	_, err = svc.TriggerBackupArchive(env.ctx, &taskV1.TriggerBackupArchiveRequest{})
	assert.Error(t, err)

	_, err = svc.VerifyBackupArchive(env.ctx, &taskV1.VerifyBackupArchiveRequest{Key: "shop/a.json.gz"})
	assert.Error(t, err)

	_, err = svc.DeleteBackupArchive(env.ctx, &taskV1.DeleteBackupArchiveRequest{Key: "shop/a.json.gz"})
	assert.Error(t, err)

	_, err = svc.DownloadBackupArchive(env.ctx, &taskV1.DownloadBackupArchiveRequest{Key: "shop/a.json.gz"})
	assert.Error(t, err)
}
