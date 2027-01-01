package api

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
	lua "github.com/yuin/gopher-lua"

	"go-wind-shop/pkg/oss"
)

func newTestOSSClient(t *testing.T) *oss.MinIOClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			w.Header().Set("ETag", `"abc"`)
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			if r.URL.Query().Get("list-type") == "2" {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult><Name>images</Name><IsTruncated>false</IsTruncated>
<Contents><Key>a.png</Key><LastModified>2026-01-01T00:00:00.000Z</LastModified><ETag>"e1"</ETag><Size>3</Size></Contents>
</ListBucketResult>`))
				return
			}
			if r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	return oss.NewMinIoClient(&conf.Bootstrap{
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
	}, bLogger.NopLogger())
}

func TestModuleOSS_WithHTTPStub(t *testing.T) {
	cli := newTestOSSClient(t)
	logger := bLogger.NewHelper(bLogger.NopLogger())
	mod := ModuleOSS(cli, logger)

	uploadURL := mod.Funcs["uploadUrl"].(func(map[string]any) (map[string]any, error))
	listFiles := mod.Funcs["listFiles"].(func(map[string]any) ([]map[string]any, error))
	deleteFile := mod.Funcs["deleteFile"].(func(string, string) (bool, error))
	uploadFile := mod.Funcs["uploadFile"].(func(string, string, string) (string, error))
	ensureBucket := mod.Funcs["ensureBucket"].(func(string) (bool, error))
	getBucket := mod.Funcs["getBucketForType"].(func(string) string)

	// uploadUrl validation & success
	_, err := uploadURL(map[string]any{})
	assert.Error(t, err)
	res, err := uploadURL(map[string]any{
		"content_type": "image/png",
		"file_name":    "test.png",
		"file_path":    "dir",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, res["upload_url"])
	assert.True(t, strings.HasPrefix(res["download_url"].(string), "/"))

	// listFiles validation & success
	_, err = listFiles(map[string]any{})
	assert.Error(t, err)
	files, err := listFiles(map[string]any{"bucket_name": "images", "folder": "", "recursive": true})
	require.NoError(t, err)
	require.Len(t, files, 1)
	assert.Equal(t, "a.png", files[0]["key"])
	assert.Equal(t, "e1", files[0]["etag"])

	// ensureBucket / uploadFile / deleteFile / getBucketForType
	ok, err := ensureBucket("images")
	require.NoError(t, err)
	assert.True(t, ok)

	dl, err := uploadFile("images", "a.png", "abc")
	require.NoError(t, err)
	assert.Contains(t, dl, "/images/a.png")

	ok, err = deleteFile("images", "a.png")
	require.NoError(t, err)
	assert.True(t, ok)

	assert.NotEmpty(t, getBucket("image/png"))
}

func TestLoaderOSS_WithHTTPStub(t *testing.T) {
	cli := newTestOSSClient(t)
	logger := bLogger.NewHelper(bLogger.NopLogger())

	L := lua.NewState()
	defer L.Close()

	// nil client returns empty table
	L.PreloadModule("empty_oss", LoaderOSS(nil, logger))
	require.NoError(t, L.DoString(`local o = require "empty_oss"; assert(o.upload_url == nil)`))

	RegisterOSS(L, cli, logger)
	require.NoError(t, L.DoString(`
		local o = require "kratos_oss"
		local up = o.upload_url({content_type = "image/png", file_name = "x.png", file_path = "p"})
		assert(up.upload_url ~= nil and up.upload_url ~= "")
		local files = o.list_files({bucket_name = "images", folder = "", recursive = true})
		assert(#files == 1 and files[1].key == "a.png")
		local ok = o.ensure_bucket("images")
		assert(ok == true)
		local uok, url = o.upload_file("images", "b.png", "xyz")
		assert(uok == true and url ~= "")
		local dok = o.delete_file("images", "b.png")
		assert(dok == true)
		local b = o.get_bucket_for_type("image/png")
		assert(b ~= "")
	`))
}
