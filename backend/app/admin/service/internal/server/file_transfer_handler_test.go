package server

import (
	"bytes"
	"context"
	"mime/multipart"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/middleware"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
)

func buildMultipartUpload(t *testing.T, content string, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(t, w.WriteField(k, v))
	}
	part, err := w.CreateFormFile("file", "test.txt")
	require.NoError(t, err)
	_, err = part.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return &buf, w.FormDataContentType()
}

func TestFileTransferUploadHandlers(t *testing.T) {
	t.Run("multipart PUT with meta fields", func(t *testing.T) {
		var captured *storageV1.UploadFileRequest
		shortCircuit := func(next middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req interface{}) (interface{}, error) {
				// Run next only up to parsing? We can't easily stop before svc.UploadFile,
				// so parse directly via handler? No, svc is nil -> instead invoke parse via non-nil error?
				// Even simpler: use POST with a real route and call parse inside our own middleware test below.
				_ = next
				captured = req.(*storageV1.UploadFileRequest)
				return &storageV1.UploadFileResponse{}, nil
			}
		}
		srv := kratoshttp.NewServer()
		srv.Use("/admin.service.v1.FileTransferService/PutUploadFile", shortCircuit)
		srv.Route("/").PUT("/upload", _FileTransferService_PutUploadFile_HTTP_Handler(nil), uploadBodyGuard())

		body, ct := buildMultipartUpload(t, "hello", map[string]string{"sourceFileName": "a.txt"})
		req := httptest.NewRequest(nethttp.MethodPut, "/upload", body)
		req.Header.Set("Content-Type", ct)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		assert.Equal(t, nethttp.StatusOK, rec.Code)
		assert.NotNil(t, captured)
	})

	t.Run("parseUploadFileRequest multipart and non-multipart", func(t *testing.T) {
		srv := kratoshttp.NewServer()
		var parsedMeta *storageV1.UploadFileRequest
		var parseErr error

		srv.Route("/").POST("/parse", func(ctx kratoshttp.Context) error {
			var in storageV1.UploadFileRequest
			parseErr = parseUploadFileRequest(ctx, &in)
			parsedMeta = &in
			return ctx.String(200, "ok")
		}, uploadBodyGuard())

		// 1. Multipart with explicit metadata and valid storageObject JSON
		body, ct := buildMultipartUpload(t, "hello world", map[string]string{
			"sourceFileName": "custom.txt",
			"mime":           "text/plain",
			"size":           "11",
			"storageObject":  `{"bucketName":"b1","objectName":"o1"}`,
		})
		req := httptest.NewRequest(nethttp.MethodPost, "/parse", body)
		req.Header.Set("Content-Type", ct)
		srv.ServeHTTP(httptest.NewRecorder(), req)
		require.NoError(t, parseErr)
		assert.Equal(t, "custom.txt", parsedMeta.GetSourceFileName())
		assert.Equal(t, "text/plain", parsedMeta.GetMime())
		assert.Equal(t, int64(11), parsedMeta.GetSize())
		assert.Equal(t, "b1", parsedMeta.GetStorageObject().GetBucketName())

		// 2. Multipart fallback metadata (header defaults)
		body2, ct2 := buildMultipartUpload(t, "abc", nil)
		req2 := httptest.NewRequest(nethttp.MethodPost, "/parse", body2)
		req2.Header.Set("Content-Type", ct2)
		srv.ServeHTTP(httptest.NewRecorder(), req2)
		require.NoError(t, parseErr)
		assert.Equal(t, "test.txt", parsedMeta.GetSourceFileName())
		assert.Equal(t, int64(3), parsedMeta.GetSize())

		// 3. Multipart invalid storageObject JSON
		body3, ct3 := buildMultipartUpload(t, "abc", map[string]string{
			"storageObject": `{invalid-json`,
		})
		req3 := httptest.NewRequest(nethttp.MethodPost, "/parse", body3)
		req3.Header.Set("Content-Type", ct3)
		srv.ServeHTTP(httptest.NewRecorder(), req3)
		assert.Error(t, parseErr)

		// 4. Non-multipart JSON fallback
		req4 := httptest.NewRequest(nethttp.MethodPost, "/parse", strings.NewReader(`{"sourceFileName":"json.txt"}`))
		req4.Header.Set("Content-Type", "application/json")
		srv.ServeHTTP(httptest.NewRecorder(), req4)
		require.NoError(t, parseErr)
		assert.Equal(t, "json.txt", parsedMeta.GetSourceFileName())
	})
}

func TestFileTransferDownloadHandler(t *testing.T) {
	fileBytes := []byte("0123456789abcdef")

	newServer := func(resp *storageV1.DownloadFileResponse) *kratoshttp.Server {
		srv := kratoshttp.NewServer()
		srv.Use("/admin.service.v1.FileTransferService/DownloadFile", func(middleware.Handler) middleware.Handler {
			return func(context.Context, interface{}) (interface{}, error) {
				return resp, nil
			}
		})
		srv.Route("/").GET("/download", _FileTransferService_DownloadFile_HTTP_Handler(nil))
		return srv
	}

	t.Run("full 200 download", func(t *testing.T) {
		srv := newServer(&storageV1.DownloadFileResponse{
			Content:        &storageV1.DownloadFileResponse_File{File: fileBytes},
			Mime:           "text/plain",
			SourceFileName: "demo.txt",
		})
		req := httptest.NewRequest(nethttp.MethodGet, "/download?disposition=inline", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		assert.Equal(t, nethttp.StatusOK, rec.Code)
		assert.Equal(t, fileBytes, rec.Body.Bytes())
		assert.Equal(t, "text/plain", rec.Header().Get("Content-Type"))
		assert.Equal(t, "inline", rec.Header().Get("Content-Disposition"))
	})

	t.Run("range 206 partial download", func(t *testing.T) {
		srv := newServer(&storageV1.DownloadFileResponse{Content: &storageV1.DownloadFileResponse_File{File: fileBytes}})
		req := httptest.NewRequest(nethttp.MethodGet, "/download", nil)
		req.Header.Set("Range", "bytes=2-5")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		assert.Equal(t, nethttp.StatusPartialContent, rec.Code)
		assert.Equal(t, "2345", rec.Body.String())
		assert.Equal(t, "bytes 2-5/16", rec.Header().Get("Content-Range"))
		assert.Equal(t, "application/octet-stream", rec.Header().Get("Content-Type"))
	})

	t.Run("range open-ended and clamp", func(t *testing.T) {
		srv := newServer(&storageV1.DownloadFileResponse{Content: &storageV1.DownloadFileResponse_File{File: fileBytes}})
		req := httptest.NewRequest(nethttp.MethodGet, "/download", nil)
		req.Header.Set("Range", "bytes=12-")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		assert.Equal(t, nethttp.StatusPartialContent, rec.Code)
		assert.Equal(t, "cdef", rec.Body.String())
	})

	t.Run("invalid range headers and 416", func(t *testing.T) {
		srv := newServer(&storageV1.DownloadFileResponse{Content: &storageV1.DownloadFileResponse_File{File: fileBytes}})
		for _, tc := range []struct {
			rng  string
			want int
		}{
			{"bytes=bad", 400},
			{"bytes=abc-5", 400},
			{"bytes=5-2", 400},
			{"bytes=100-200", 416},
		} {
			req := httptest.NewRequest(nethttp.MethodGet, "/download", nil)
			req.Header.Set("Range", tc.rng)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			assert.Equal(t, tc.want, rec.Code, "range=%s", tc.rng)
		}
	})

	t.Run("empty file response", func(t *testing.T) {
		srv := newServer(&storageV1.DownloadFileResponse{})
		req := httptest.NewRequest(nethttp.MethodGet, "/download", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code)
	})
}
