package oss

import (
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"

	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func createTestClient(t *testing.T) *MinIOClient {
	t.Helper()
	endpoint := envOrDefault("OSS_TEST_ENDPOINT", "127.0.0.1:9000")
	conn, err := net.DialTimeout("tcp", endpoint, 500*time.Millisecond)
	if err != nil {
		t.Skipf("skipping MinIO test: %s unreachable (%v)", endpoint, err)
	}
	_ = conn.Close()

	return NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     endpoint,
				UploadHost:   endpoint,
				DownloadHost: endpoint,
				AccessKey:    envOrDefault("OSS_TEST_ACCESS_KEY", "root"),
				SecretKey:    envOrDefault("OSS_TEST_SECRET_KEY", "*Abcd123456"),
			},
		},
	}, bLogger.GetLogger())
}

func TestMinIoClient(t *testing.T) {
	cli := createTestClient(t)
	assert.NotNil(t, cli)

	resp, err := cli.GetUploadPresignedUrl(t.Context(), &storageV1.GetUploadPresignedUrlRequest{
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
		ContentType:   trans.String("image/jpeg"),
		BucketName:    trans.String("images"),
		FileDirectory: trans.String("20221010"),
	})
	assert.Nil(t, err)
	assert.NotNil(t, resp)
}

func TestListFile(t *testing.T) {
	cli := createTestClient(t)
	assert.NotNil(t, cli)

	req := &storageV1.ListOssFileRequest{
		BucketName: trans.Ptr("users"),
		Folder:     trans.Ptr("1"),
		Recursive:  trans.Ptr(true),
	}
	files, err := cli.ListFile(t.Context(), req)
	assert.Nil(t, err)
	fmt.Println(files)
}

func TestDownloadFile(t *testing.T) {
	objectName := os.Getenv("OSS_TEST_DOWNLOAD_OBJECT")
	if objectName == "" {
		t.Skip("skipping download test: set OSS_TEST_DOWNLOAD_OBJECT to an existing object in bucket images")
	}
	cli := createTestClient(t)
	assert.NotNil(t, cli)

	resp, err := cli.DownloadFile(t.Context(), &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr(envOrDefault("OSS_TEST_DOWNLOAD_BUCKET", "images")),
				ObjectName: trans.Ptr(objectName),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	if err != nil {
		t.Error(err)
	}
	fmt.Println(resp)
}
