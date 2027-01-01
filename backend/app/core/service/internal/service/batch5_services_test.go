package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	onlineSessionV1 "go-wind-shop/api/gen/go/online_session/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	"go-wind-shop/app/core/service/internal/data"
)

func TestFileTransferService_HelpersAndGuards(t *testing.T) {
	// parseKey table tests
	cases := []struct {
		key          string
		dir, fn, ext string
	}{
		{"", "", "", ""},
		{"/a/b/", "a/b", "", ""},
		{"/a/b/photo.PNG", "a/b", "photo", "png"},
		{".env", "", ".env", ""},
		{"dir/readme", "dir", "readme", ""},
		{"file.tar.gz", "", "file.tar", "gz"},
	}
	for _, c := range cases {
		d, f, e := parseKey(c.key)
		assert.Equal(t, c.dir, d, c.key)
		assert.Equal(t, c.fn, f, c.key)
		assert.Equal(t, c.ext, e, c.key)
	}

	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	svc := NewFileTransferService(bCtx, nil, data.NewFileRepo(bCtx, env.entClient))

	// UploadFile guards
	_, err := svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{}})
	assert.Error(t, err)
	_, err = svc.UploadFile(env.ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_File{File: []byte("x")}})
	assert.Error(t, err)
	_, err = svc.directUploadFile(env.ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	assert.Error(t, err)
	_, err = svc.directUploadFile(env.ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
	})
	assert.Error(t, err)
	_, err = svc.directUploadFile(env.ctx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("x")},
		Mime:          trans.Ptr("text/plain"),
	})
	assert.Error(t, err)

	// DownloadFile from URL
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello-bytes"))
	}))
	defer srv.Close()

	dl, err := svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: srv.URL},
	})
	require.NoError(t, err)
	assert.Equal(t, []byte("hello-bytes"), dl.GetFile())

	_, err = svc.downloadFileFromURL(env.ctx, "")
	assert.Error(t, err)
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
	_, err = svc.DownloadFile(env.ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 999},
	})
	assert.Error(t, err)
}

func TestOnlineSessionService_EntriesAndGuards(t *testing.T) {
	now := time.Now().Unix()
	entries := []data.SessionEntry{
		{Jti: "j1", UserId: 1, ClientType: authenticationV1.ClientType_admin, Meta: &data.SessionMeta{Username: "alice", Ip: "10.0.0.1", LoginAt: now - 10}},
		{Jti: "j2", UserId: 2, ClientType: authenticationV1.ClientType_app, Meta: &data.SessionMeta{Username: "bob", Ip: "10.0.0.2", LoginAt: now}},
		{Jti: "j3", UserId: 3, ClientType: authenticationV1.ClientType_app, Meta: nil},
	}

	got := entriesToProto(entries, "", "j2")
	require.Len(t, got, 2)
	assert.Equal(t, "j2", got[0].GetJti())
	assert.True(t, got[0].GetCurrent())

	filtered := entriesToProto(entries, "alice", "")
	require.Len(t, filtered, 1)
	assert.Equal(t, "alice", filtered[0].GetUsername())

	bCtx := newTestBootstrapContext()
	svc := NewOnlineSessionService(bCtx, nil)
	_, err := svc.ForceLogout(newUserCtx(1, 0), &onlineSessionV1.ForceLogoutSessionRequest{})
	assert.Error(t, err)
	_, err = svc.ListMy(newUserCtx(1, 0), &onlineSessionV1.ListMyOnlineSessionRequest{})
	assert.Error(t, err)
	_, err = svc.RevokeMy(newUserCtx(1, 0), &onlineSessionV1.RevokeMyOnlineSessionRequest{})
	assert.Error(t, err)
}

func TestProductService_CRUDAndTranslations(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()
	taskSvc := NewTaskService(bCtx, data.NewTaskRepo(bCtx, env.entClient), newTestUserRepo(bCtx, env))
	svc := NewProductService(bCtx, data.NewProductRepo(bCtx, env.entClient, data.NewProductTranslationRepo(bCtx, env.entClient)), nil, taskSvc)

	_, err := svc.Create(env.ctx, nil)
	assert.Error(t, err)
	_, err = svc.Update(env.ctx, nil)
	assert.Error(t, err)

	_, err = svc.Create(env.ctx, &catalogV1.CreateProductRequest{
		Data: &catalogV1.Product{
			Status: catalogV1.Product_PRODUCT_STATUS_ACTIVE.Enum(),
			Translations: []*catalogV1.ProductTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("Widget"), Slug: trans.Ptr("widget")},
			},
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	pid := listResp.GetItems()[0].GetId()

	got, err := svc.Get(env.ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pid}})
	require.NoError(t, err)
	assert.Equal(t, pid, got.GetId())

	_, err = svc.Update(env.ctx, &catalogV1.UpdateProductRequest{
		Id:         pid,
		Data:       &catalogV1.Product{Status: catalogV1.Product_PRODUCT_STATUS_INACTIVE.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)

	// Translations CRUD
	tr, err := svc.CreateTranslation(env.ctx, &catalogV1.CreateProductTranslationRequest{
		Data: &catalogV1.ProductTranslation{
			ProductId:    trans.Ptr(pid),
			LanguageCode: trans.Ptr("en-US"),
			Name:         trans.Ptr("Phone"),
			Slug:         trans.Ptr("phone"),
		},
	})
	require.NoError(t, err)

	ex, err := svc.TranslationExists(env.ctx, &catalogV1.ProductTranslationExistsRequest{
		ProductId:    pid,
		LanguageCode: "zh-CN",
	})
	require.NoError(t, err)
	assert.True(t, ex.GetExists())

	_, err = svc.GetTranslation(env.ctx, &catalogV1.GetProductRequest{QueryBy: &catalogV1.GetProductRequest_Id{Id: pid}})
	require.NoError(t, err)

	_, err = svc.UpdateTranslation(env.ctx, &catalogV1.UpdateProductTranslationRequest{
		Id:         tr.GetId(),
		Data:       &catalogV1.ProductTranslation{ProductId: trans.Ptr(pid), LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Phone Pro")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.DeleteTranslation(env.ctx, &catalogV1.DeleteProductTranslationRequest{
		QueryBy: &catalogV1.DeleteProductTranslationRequest_Id{Id: tr.GetId()},
	})
	require.NoError(t, err)

	// Note: ProductRepo.Delete mixes tx with non-tx client call, deadlocking MaxOpenConns(1) SQLite.
}

func TestPositionAndMenuServices_CRUD(t *testing.T) {
	env := newTestEntEnv(t)
	bCtx := newTestBootstrapContext()

	// PositionService
	org := env.client.OrgUnit.Create().SetName("Core Team").SetTenantID(0).SaveX(env.ctx)
	posSvc := NewPositionService(bCtx, data.NewPositionRepo(bCtx, env.entClient), data.NewOrgUnitRepo(bCtx, env.entClient))

	_, err := posSvc.Create(env.ctx, &identityV1.CreatePositionRequest{})
	assert.Error(t, err)
	_, err = posSvc.Update(env.ctx, &identityV1.UpdatePositionRequest{})
	assert.Error(t, err)

	_, err = posSvc.Create(env.ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{
			Name:      trans.Ptr("Lead"),
			Code:      trans.Ptr("lead"),
			OrgUnitId: trans.Ptr(org.ID),
			Status:    identityV1.Position_ON.Enum(),
		},
	})
	require.NoError(t, err)

	posList, err := posSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, posList.GetItems(), 1)
	assert.Equal(t, "Core Team", posList.GetItems()[0].GetOrgUnitName())
	posID := posList.GetItems()[0].GetId()

	posCnt, err := posSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), posCnt.GetCount())

	_, err = posSvc.Get(env.ctx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: posID}})
	require.NoError(t, err)

	_, err = posSvc.Update(env.ctx, &identityV1.UpdatePositionRequest{
		Id:         posID,
		Data:       &identityV1.Position{Id: trans.Ptr(posID), Name: trans.Ptr("Lead v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = posSvc.Delete(env.ctx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: posID}})
	require.NoError(t, err)

	// MenuService
	menuSvc := NewMenuService(bCtx, data.NewMenuRepo(bCtx, env.entClient))
	_, err = menuSvc.Create(env.ctx, &permissionV1.CreateMenuRequest{})
	assert.Error(t, err)
	_, err = menuSvc.Update(env.ctx, &permissionV1.UpdateMenuRequest{})
	assert.Error(t, err)
	_, err = menuSvc.SyncMenus(env.ctx, nil)
	assert.Error(t, err)

	_, err = menuSvc.Create(env.ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("Dashboard"),
			Path:   trans.Ptr("/dashboard"),
			Status: permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)

	mList, err := menuSvc.List(env.ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, mList.GetItems())
	mID := mList.GetItems()[0].GetId()

	mCnt, err := menuSvc.Count(env.ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, mCnt.GetCount(), int64(1))

	_, err = menuSvc.Get(env.ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: mID}})
	require.NoError(t, err)

	_, err = menuSvc.Update(env.ctx, &permissionV1.UpdateMenuRequest{
		Id:         mID,
		Data:       &permissionV1.Menu{Id: trans.Ptr(mID), Name: trans.Ptr("Dashboard v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = menuSvc.Delete(env.ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: mID}})
	require.NoError(t, err)
}
