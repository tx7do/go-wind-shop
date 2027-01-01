package oss

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/trans"

	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
)

func newMockMinIOClient(t *testing.T) *MinIOClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		switch r.Method {
		case http.MethodHead:
			if strings.Contains(path, "/") {
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Content-Length", "5")
				w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
				w.Header().Set("ETag", `"abc123"`)
				w.WriteHeader(http.StatusOK)
				return
			}
			// bucket existence check
			if path == "missing" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			w.Header().Set("ETag", `"abc123"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			if r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			if r.URL.Query().Get("list-type") == "2" {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult>
  <Name>images</Name>
  <IsTruncated>false</IsTruncated>
  <Contents>
    <Key>a/b.png</Key>
    <LastModified>2026-01-01T00:00:00.000Z</LastModified>
    <ETag>"abc"</ETag>
    <Size>5</Size>
  </Contents>
</ListBucketResult>`))
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", "5")
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			w.Header().Set("ETag", `"abc123"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	return NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     u.Host,
				UploadHost:   u.Host,
				DownloadHost: u.Host,
				AccessKey:    "root",
				SecretKey:    "secret",
				UseSsl:       false,
			},
		},
	}, bLogger.GetLogger())
}

func TestMinIOClient_WithHTTPStub(t *testing.T) {
	cli := newMockMinIOClient(t)
	require.NotNil(t, cli.GetClient())
	ctx := t.Context()

	// BucketExists / EnsureBucketExists / MakeBucket
	exists, err := cli.BucketExists(ctx, "images")
	require.NoError(t, err)
	assert.True(t, exists)

	require.NoError(t, cli.EnsureBucketExists(ctx, "images"))
	require.NoError(t, cli.MakeBucket(ctx, "new-bucket"))
	require.NoError(t, cli.EnsureBucketExists(ctx, "missing"))

	// UploadFile validation & success
	_, _, _, err = cli.UploadFile(ctx, "", "", "", nil)
	assert.Error(t, err)

	info, storagePath, downloadURL, err := cli.UploadFile(ctx, "", "", "", []byte("\x89PNG\r\n\x1a\n12345"))
	require.NoError(t, err)
	assert.NotEmpty(t, info.Key)
	assert.NotEmpty(t, storagePath)
	assert.NotEmpty(t, downloadURL)

	// UploadFile with explicit bucket/object/mime
	_, sp2, dl2, err := cli.UploadFile(ctx, "images", "dir/file.png", "image/png", []byte("12345"))
	require.NoError(t, err)
	assert.Equal(t, "/images/dir/file.png", sp2)
	assert.Contains(t, dl2, "/images/dir/file.png")

	// ListFile
	listResp, err := cli.ListFile(ctx, &storageV1.ListOssFileRequest{
		BucketName: trans.Ptr("images"),
		Folder:     trans.Ptr("a/"),
		Recursive:  trans.Ptr(true),
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"a/b.png"}, listResp.GetFiles())

	// DeleteFile validation & success
	assert.Error(t, cli.DeleteFile(ctx, "", "obj"))
	assert.Error(t, cli.DeleteFile(ctx, "bucket", ""))
	require.NoError(t, cli.DeleteFile(ctx, "images", "a/b.png"))

	// GetUploadPresignedUrl (PUT & POST)
	putResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
		ContentType:   trans.String("image/png"),
		BucketName:    trans.String("images"),
		ExpireSeconds: trans.Int32(60),
	})
	require.NoError(t, err)
	assert.Equal(t, "images", putResp.GetBucketName())
	assert.NotEmpty(t, putResp.GetDownloadUrl())

	postResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:      storageV1.GetUploadPresignedUrlRequest_Post,
		ContentType: trans.String("image/png"),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, postResp.GetFormData())

	// GetDownloadUrl: direct, presigned, fileId (not implemented), invalid selector
	dlInfo, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("a/b.png"),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), dlInfo.GetFile())

	dlPresigned, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("a/b.png"),
			},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Int32(120),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, dlPresigned.GetDownloadUrl())

	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_FileId{FileId: 1},
	})
	assert.Error(t, err)

	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{})
	assert.Error(t, err)

	// DownloadFile: direct, presigned, fileId, invalid selector
	dfDirect, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("a/b.png"),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
		AcceptMime:         trans.Ptr("application/custom"),
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), dfDirect.GetFile())
	assert.Equal(t, "application/custom", dfDirect.GetMime())

	dfPresigned, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("a/b.png"),
			},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Int32(60),
	})
	require.NoError(t, err)
	assert.NotEmpty(t, dfPresigned.GetDownloadUrl())

	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	assert.Error(t, err)

	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
}
