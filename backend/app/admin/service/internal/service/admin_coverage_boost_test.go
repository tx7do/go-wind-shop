package service

import (
	"context"
	"errors"
	"testing"
	"time"

	kratosHttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/hibiken/asynq"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	"go-wind-shop/pkg/logx"
	"go-wind-shop/pkg/middleware/auth"
)

func boostBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
}

func boostLog() *logx.Helper {
	return logx.New(boostBootstrapCtx().NewLoggerHelper("boost/test"))
}

func boostPlatformAdminCtx() context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
		Roles:           []string{"super"},
	})
}

func boostTenantUserCtx(uid, tid int64, roles ...string) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          uid,
		TenantId:        trans.Ptr(tid),
		IsPlatformAdmin: trans.Ptr(false),
		Roles:           roles,
	})
}

// --- 1. TaskMonitorService ---

func TestBoost_TaskMonitorService(t *testing.T) {
	bctx := boostBootstrapCtx()
	svc := NewTaskMonitorService(bctx)
	require.NotNil(t, svc)
	assert.Empty(t, svc.asynqUri)

	// Non-admin forbidden
	_, err := svc.InspectSystemTasks(boostTenantUserCtx(2, 1, "admin"), &taskV1.InspectSystemTasksRequest{})
	assert.Error(t, err)

	// Missing auth
	_, err = svc.InspectSystemTasks(context.Background(), &taskV1.InspectSystemTasksRequest{})
	assert.Error(t, err)

	// Invalid redis URI -> getInspector error
	svc.asynqUri = "invalid://uri"
	_, err = svc.getInspector()
	assert.Error(t, err)
	_, err = svc.InspectSystemTasks(boostPlatformAdminCtx(), &taskV1.InspectSystemTasksRequest{})
	assert.Error(t, err)

	// Valid URI format (unreachable port) -> getInspector succeeds, cached on second call,
	// InspectSystemTasks fails at SchedulerEntries, summarizeQueues fails at ListActiveTasks
	svc2 := &TaskMonitorService{
		asynqUri: "redis://127.0.0.1:1/0",
		queue:    "default",
		log:      boostLog(),
	}
	insp1, err := svc2.getInspector()
	require.NoError(t, err)
	require.NotNil(t, insp1)
	insp2, err := svc2.getInspector()
	require.NoError(t, err)
	assert.Same(t, insp1, insp2)

	_, err = svc2.InspectSystemTasks(boostPlatformAdminCtx(), &taskV1.InspectSystemTasksRequest{})
	assert.Error(t, err)

	_, err = svc2.summarizeQueues(context.Background(), insp1, map[string]bool{"job_a": true})
	assert.Error(t, err)
}

// --- 2. FileTransferService ---

type boostFileSvcClient struct {
	storageV1.FileServiceClient
	createErr error
	getErr    error
	getResp   *storageV1.File
}

func (c *boostFileSvcClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if c.createErr != nil {
		return nil, c.createErr
	}
	return &storageV1.File{Id: trans.Ptr(int64(10))}, nil
}

func (c *boostFileSvcClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.getResp, nil
}

func TestBoost_FileTransferService(t *testing.T) {
	bctx := boostBootstrapCtx()
	fc := &boostFileSvcClient{}
	svc := NewFileTransferService(bctx, nil, fc)
	require.NotNil(t, svc)

	// mimeTypeToBucketName
	assert.Equal(t, "files", svc.mimeTypeToBucketName(""))
	assert.Equal(t, "images", svc.mimeTypeToBucketName("image/png"))
	assert.Equal(t, "videos", svc.mimeTypeToBucketName("video/mp4"))
	assert.Equal(t, "audios", svc.mimeTypeToBucketName("audio/mpeg"))
	assert.Equal(t, "files", svc.mimeTypeToBucketName("application/octet-stream"))

	// isDocumentMimeType
	assert.True(t, svc.isDocumentMimeType("application/pdf"))
	assert.True(t, svc.isDocumentMimeType("application/msword"))
	assert.True(t, svc.isDocumentMimeType("application/vnd.openxmlformats-officedocument.wordprocessingml.document"))
	assert.True(t, svc.isDocumentMimeType("application/vnd.ms-excel"))
	assert.True(t, svc.isDocumentMimeType("application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"))
	assert.True(t, svc.isDocumentMimeType("application/vnd.ms-powerpoint"))
	assert.True(t, svc.isDocumentMimeType("application/vnd.openxmlformats-officedocument.presentationml.presentation"))
	assert.False(t, svc.isDocumentMimeType("image/jpeg"))

	// isArchiveMimeType
	assert.True(t, svc.isArchiveMimeType("application/zip"))
	assert.True(t, svc.isArchiveMimeType("application/x-7z-compressed"))
	assert.True(t, svc.isArchiveMimeType("application/gzip"))
	assert.True(t, svc.isArchiveMimeType("application/vnd.rar"))
	assert.False(t, svc.isArchiveMimeType("text/plain"))

	// recordFile success and error
	f, err := svc.recordFile(context.Background(), 1, 2, []byte("hello"), "hello.txt", minio.UploadInfo{
		Bucket: "files",
		Key:    "docs/hello.txt",
		Size:   5,
	}, "https://cdn.example.com/hello.txt")
	require.NoError(t, err)
	assert.Equal(t, int64(10), f.GetId())

	fc.createErr = errors.New("db err")
	_, err = svc.recordFile(context.Background(), 1, 2, []byte("hello"), "hello.txt", minio.UploadInfo{Key: "a.txt"}, "u")
	assert.Error(t, err)

	// directUploadFile guards
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{})
	assert.Error(t, err)
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	assert.Error(t, err)
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("data")},
	})
	assert.Error(t, err)
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Source:        &storageV1.UploadFileRequest_File{File: []byte("data")},
		Mime:          trans.Ptr("text/plain"),
	})
	assert.Error(t, err)
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Source:         &storageV1.UploadFileRequest_File{File: []byte("data")},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	assert.Error(t, err) // missing auth

	// DownloadFile FileId not found
	fc.getErr = errors.New("not found")
	_, err = svc.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 99},
	})
	assert.Error(t, err)

	// DownloadFile unknown selector
	_, err = svc.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{})
	assert.Error(t, err)
}

// --- 3. PermissionService ---

type boostPermClient struct {
	permissionV1.PermissionServiceClient
	count       int64
	getResp     *permissionV1.Permission
	getErr      error
	syncedReq   *permissionV1.SyncPermissionsRequest
	createCalls int
	deleteCalls int
}

func (c *boostPermClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: c.count}, nil
}
func (c *boostPermClient) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	return c.getResp, c.getErr
}
func (c *boostPermClient) Create(context.Context, *permissionV1.CreatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	c.createCalls++
	return &emptypb.Empty{}, nil
}
func (c *boostPermClient) Delete(context.Context, *permissionV1.DeletePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	c.deleteCalls++
	return &emptypb.Empty{}, nil
}
func (c *boostPermClient) SyncPermissions(_ context.Context, req *permissionV1.SyncPermissionsRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	c.syncedReq = req
	return &emptypb.Empty{}, nil
}

type boostRoleClient struct {
	permissionV1.RoleServiceClient
	permIDs     []int64
	permIDsErr  error
	roles       []*permissionV1.Role
	rolesErr    error
	getRoleResp *permissionV1.Role
	getRoleErr  error
	userRoles   *permissionV1.GetUserRolesResponse
	assignErr   error
	unassignErr error
}

func (c *boostRoleClient) ListPermissionIds(context.Context, *permissionV1.ListPermissionIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	if c.permIDsErr != nil {
		return nil, c.permIDsErr
	}
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: c.permIDs}, nil
}
func (c *boostRoleClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	if c.rolesErr != nil {
		return nil, c.rolesErr
	}
	return &permissionV1.ListRoleResponse{Items: c.roles}, nil
}
func (c *boostRoleClient) Get(context.Context, *permissionV1.GetRoleRequest, ...grpc.CallOption) (*permissionV1.Role, error) {
	return c.getRoleResp, c.getRoleErr
}
func (c *boostRoleClient) Update(context.Context, *permissionV1.UpdateRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *boostRoleClient) Delete(context.Context, *permissionV1.DeleteRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *boostRoleClient) AssignRolesToUser(context.Context, *permissionV1.AssignRolesToUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, c.assignErr
}
func (c *boostRoleClient) GetUserRoles(context.Context, *permissionV1.GetUserRolesRequest, ...grpc.CallOption) (*permissionV1.GetUserRolesResponse, error) {
	if c.userRoles == nil {
		return &permissionV1.GetUserRolesResponse{}, nil
	}
	return c.userRoles, nil
}
func (c *boostRoleClient) UnassignRolesFromUser(context.Context, *permissionV1.UnassignRolesFromUserRequest, ...grpc.CallOption) (*permissionV1.UnassignRolesFromUserResponse, error) {
	return &permissionV1.UnassignRolesFromUserResponse{}, c.unassignErr
}

type boostMenuClient struct {
	permissionV1.MenuServiceClient
	items   []*permissionV1.Menu
	listErr error
}

func (c *boostMenuClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountMenuResponse, error) {
	return &permissionV1.CountMenuResponse{Count: int64(len(c.items))}, nil
}
func (c *boostMenuClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	if c.listErr != nil {
		return nil, c.listErr
	}
	return &permissionV1.ListMenuResponse{Items: c.items}, nil
}

func TestBoost_PermissionService(t *testing.T) {
	pc := &boostPermClient{getResp: &permissionV1.Permission{Id: trans.Ptr(int64(7))}}
	rc := &boostRoleClient{permIDs: []int64{7, 8}}
	mc := &boostMenuClient{items: []*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), ParentId: trans.Ptr(int64(0)), Name: trans.Ptr("System"), Path: trans.Ptr("/system"), Type: trans.Ptr(permissionV1.Menu_CATALOG), Status: trans.Ptr(permissionV1.Menu_ON)},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Users"), Path: trans.Ptr("/system/users"), Type: trans.Ptr(permissionV1.Menu_MENU), Status: trans.Ptr(permissionV1.Menu_ON)},
		{Id: trans.Ptr(int64(3)), ParentId: trans.Ptr(int64(0)), Name: trans.Ptr(""), Path: trans.Ptr(""), Type: trans.Ptr(permissionV1.Menu_MENU), Status: trans.Ptr(permissionV1.Menu_ON)},
	}}
	bctx := boostBootstrapCtx()
	svc := NewPermissionService(bctx, pc, nil, rc, &boostApiClient{items: []*permissionV1.Api{{Id: trans.Ptr(int64(1))}}}, mc)

	// Get with tenant user: allowed
	got, err := svc.Get(boostTenantUserCtx(2, 1, "r1"), &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 7}})
	require.NoError(t, err)
	assert.Equal(t, int64(7), got.GetId())

	// Get with tenant user: forbidden
	rc.permIDs = []int64{99}
	_, err = svc.Get(boostTenantUserCtx(2, 1, "r1"), &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 7}})
	assert.Error(t, err)

	// Get with tenant user: ListPermissionIds error
	rc.permIDsErr = errors.New("boom")
	_, err = svc.Get(boostTenantUserCtx(2, 1, "r1"), &permissionV1.GetPermissionRequest{})
	assert.Error(t, err)
	rc.permIDsErr = nil

	// Create & Delete
	_, err = svc.Create(boostTenantUserCtx(2, 1), &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{}})
	assert.Error(t, err)
	_, err = svc.Create(boostPlatformAdminCtx(), &permissionV1.CreatePermissionRequest{})
	assert.Error(t, err)
	_, err = svc.Create(boostPlatformAdminCtx(), &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{}})
	assert.NoError(t, err)
	assert.Equal(t, 1, pc.createCalls)

	_, err = svc.Delete(boostTenantUserCtx(2, 1), &permissionV1.DeletePermissionRequest{})
	assert.Error(t, err)
	_, err = svc.Delete(boostPlatformAdminCtx(), &permissionV1.DeletePermissionRequest{})
	assert.NoError(t, err)
	assert.Equal(t, 1, pc.deleteCalls)

	// SyncPermissions
	_, err = svc.SyncPermissions(boostTenantUserCtx(2, 1), &emptypb.Empty{})
	assert.Error(t, err)
	_, err = svc.SyncPermissions(boostPlatformAdminCtx(), &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, pc.syncedReq)
	assert.NotEmpty(t, pc.syncedReq.PermissionGroups)
	assert.NotEmpty(t, pc.syncedReq.Permissions)

	mc.listErr = errors.New("list err")
	_, err = svc.SyncPermissions(boostPlatformAdminCtx(), &emptypb.Empty{})
	assert.Error(t, err)
}

// --- 4. UserService ---

type boostUserClient struct {
	identityV1.UserServiceClient
	getResp *identityV1.User
	getErr  error
}

func (c *boostUserClient) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return c.getResp, c.getErr
}
func (c *boostUserClient) Update(context.Context, *identityV1.UpdateUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *boostUserClient) Delete(context.Context, *identityV1.DeleteUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *boostUserClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{Items: []*identityV1.User{{Id: trans.Ptr(int64(1))}, {Id: trans.Ptr(int64(2))}}}, nil
}

type boostCredClient struct {
	authenticationV1.UserCredentialServiceClient
	resetErr error
}

func (c *boostCredClient) ResetCredential(context.Context, *authenticationV1.ResetCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, c.resetErr
}

func TestBoost_UserService(t *testing.T) {
	uc := &boostUserClient{getResp: &identityV1.User{Id: trans.Ptr(int64(10)), TenantId: trans.Ptr(int64(1)), Username: trans.Ptr("alice")}}
	rc := &boostRoleClient{
		roles:     []*permissionV1.Role{{Id: trans.Ptr(int64(1))}},
		userRoles: &permissionV1.GetUserRolesResponse{Bindings: []*permissionV1.UserRole{{RoleId: trans.Ptr(int64(1))}}},
	}
	cc := &boostCredClient{}
	svc := &UserService{
		log:                         boostLog(),
		userServiceClient:           uc,
		roleServiceClient:           rc,
		userCredentialServiceClient: cc,
	}

	// Update success with password + update mask + roleId
	_, err := svc.Update(boostTenantUserCtx(10, 1), &identityV1.UpdateUserRequest{
		Id:         10,
		Password:   trans.Ptr("new-pass"),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
		Data:       &identityV1.User{Username: trans.Ptr("alice"), RoleId: trans.Ptr(int64(1))},
	})
	require.NoError(t, err)

	// Update missing role_ids
	_, err = svc.Update(boostPlatformAdminCtx(), &identityV1.UpdateUserRequest{
		Id:   10,
		Data: &identityV1.User{Username: trans.Ptr("alice")},
	})
	assert.Error(t, err)

	// Update role count mismatch
	rc.roles = nil
	_, err = svc.Update(boostPlatformAdminCtx(), &identityV1.UpdateUserRequest{
		Id:   10,
		Data: &identityV1.User{Username: trans.Ptr("alice"), RoleIds: []int64{1}},
	})
	assert.Error(t, err)

	// Delete by ID, by Username, and invalid DeleteBy
	_, err = svc.Delete(boostPlatformAdminCtx(), &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 10}})
	require.NoError(t, err)
	_, err = svc.Delete(boostPlatformAdminCtx(), &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "alice"}})
	require.NoError(t, err)
	_, err = svc.Delete(boostPlatformAdminCtx(), &identityV1.DeleteUserRequest{})
	assert.Error(t, err)
	_, err = svc.Delete(boostPlatformAdminCtx(), nil)
	assert.Error(t, err)

	// EditUserPassword success & errors
	_, err = svc.EditUserPassword(context.Background(), &identityV1.EditUserPasswordRequest{UserId: 10, NewPassword: "pw"})
	require.NoError(t, err)
	cc.resetErr = errors.New("reset err")
	_, err = svc.EditUserPassword(context.Background(), &identityV1.EditUserPasswordRequest{UserId: 10, NewPassword: "pw"})
	assert.Error(t, err)
	uc.getErr = errors.New("get err")
	_, err = svc.EditUserPassword(context.Background(), &identityV1.EditUserPasswordRequest{UserId: 10, NewPassword: "pw"})
	assert.Error(t, err)
}

// --- 5. InternalMessageService & InternalMessageRecipientService ---

type boostMsgClient struct {
	internalMessageV1.InternalMessageServiceClient
	getResp *internalMessageV1.InternalMessage
	getErr  error
}

func (c *boostMsgClient) CreateMessage(_ context.Context, req *internalMessageV1.CreateInternalMessageRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(55)), Title: req.GetData().Title, Content: req.GetData().Content}, nil
}
func (c *boostMsgClient) GetMessage(context.Context, *internalMessageV1.GetInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return c.getResp, c.getErr
}

type boostMsgRecipientClient struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	inboxResp *internalMessageV1.ListUserInboxResponse
	inboxErr  error
}

func (c *boostMsgRecipientClient) Create(context.Context, *internalMessageV1.CreateInternalMessageRecipientRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	return &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(77))}, nil
}
func (c *boostMsgRecipientClient) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return c.inboxResp, c.inboxErr
}

type boostAuthClient struct {
	authenticationV1.AuthenticationServiceClient
}

func (c *boostAuthClient) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{}}, nil
}

func TestBoost_InternalMessageServices(t *testing.T) {
	msgCli := &boostMsgClient{getResp: &internalMessageV1.InternalMessage{Title: trans.Ptr("T"), Content: trans.Ptr("C")}}
	recCli := &boostMsgRecipientClient{
		inboxResp: &internalMessageV1.ListUserInboxResponse{
			Items: []*internalMessageV1.InternalMessageRecipient{
				{MessageId: nil},
				{MessageId: trans.Ptr(int64(55))},
			},
		},
	}
	svc := &InternalMessageService{
		log:                                   boostLog(),
		internalMessageServiceClient:          msgCli,
		internalMessageRecipientServiceClient: recCli,
		userServiceClient:                     &boostUserClient{getResp: &identityV1.User{Id: trans.Ptr(int64(1))}},
		authenticationServiceClient:           &boostAuthClient{},
	}

	// SendMessage: TargetAll, RecipientUserId, TargetUserIds
	resp, err := svc.SendMessage(boostPlatformAdminCtx(), &internalMessageV1.SendMessageRequest{Title: trans.Ptr("hi"), TargetAll: trans.Ptr(true)})
	require.NoError(t, err)
	assert.Equal(t, int64(55), resp.GetMessageId())

	_, err = svc.SendMessage(boostPlatformAdminCtx(), &internalMessageV1.SendMessageRequest{Title: trans.Ptr("hi"), RecipientUserId: trans.Ptr(int64(3))})
	require.NoError(t, err)

	_, err = svc.SendMessage(boostPlatformAdminCtx(), &internalMessageV1.SendMessageRequest{Title: trans.Ptr("hi"), TargetUserIds: []int64{4, 5}})
	require.NoError(t, err)

	// Missing auth
	_, err = svc.SendMessage(context.Background(), &internalMessageV1.SendMessageRequest{})
	assert.Error(t, err)

	// InternalMessageRecipientService
	bctx := boostBootstrapCtx()
	rsvc := NewInternalMessageRecipientService(bctx, msgCli, recCli)
	inbox, err := rsvc.ListUserInbox(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, "T", inbox.Items[1].GetTitle())

	msgCli.getErr = errors.New("not found")
	_, err = rsvc.ListUserInbox(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)

	recCli.inboxErr = errors.New("err")
	_, err = rsvc.ListUserInbox(context.Background(), &paginationV1.PagingRequest{})
	assert.Error(t, err)
}

// --- 6. AdminPortalService ---

type boostPortalPermClient struct {
	permissionV1.PermissionServiceClient
}

func (c *boostPortalPermClient) ListPermissionResources(context.Context, *permissionV1.ListPermissionResourcesRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return &permissionV1.ListPermissionResourcesResponse{
		Resources: map[int32]*permissionV1.PermissionResourceIds{
			int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{1, 1, 2}},
		},
	}, nil
}
func (c *boostPortalPermClient) ListPermissionCodesByIds(context.Context, *permissionV1.ListPermissionCodesByIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return &permissionV1.ListPermissionCodesByIdsResponse{PermissionCodes: []string{"sys:user:list"}}, nil
}
func (c *boostPortalPermClient) GetHiddenFieldsByRoleIds(context.Context, *permissionV1.GetHiddenFieldsByRoleIdsRequest, ...grpc.CallOption) (*permissionV1.GetHiddenFieldsByRoleIdsResponse, error) {
	return &permissionV1.GetHiddenFieldsByRoleIdsResponse{HiddenFields: []string{"user.phone"}}, nil
}

func TestBoost_AdminPortalService(t *testing.T) {
	svc := &AdminPortalService{
		log:                     boostLog(),
		roleServiceClient:       &boostRoleClient{permIDs: []int64{10}},
		permissionServiceClient: &boostPortalPermClient{},
		userServiceClient:       &boostUserClient{getResp: &identityV1.User{Id: trans.Ptr(int64(1)), RoleIds: []int64{1}}},
		menuServiceClient: &boostMenuClient{items: []*permissionV1.Menu{
			{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Home"), Path: trans.Ptr("/home"), Status: trans.Ptr(permissionV1.Menu_ON), Type: trans.Ptr(permissionV1.Menu_MENU),
				Children: []*permissionV1.Menu{
					{Id: trans.Ptr(int64(2)), Name: trans.Ptr("Btn"), Status: trans.Ptr(permissionV1.Menu_ON), Type: trans.Ptr(permissionV1.Menu_BUTTON)},
					{Id: trans.Ptr(int64(3)), Name: trans.Ptr("Off"), Status: trans.Ptr(permissionV1.Menu_OFF), Type: trans.Ptr(permissionV1.Menu_MENU)},
					{Id: trans.Ptr(int64(4)), Name: trans.Ptr("Sub"), Path: trans.Ptr("/home/sub"), Status: trans.Ptr(permissionV1.Menu_ON), Type: trans.Ptr(permissionV1.Menu_MENU)},
				},
			},
		}},
	}

	// queryMultipleRolesMenusByRoleIds
	ids, err := svc.queryMultipleRolesMenusByRoleIds(context.Background(), nil)
	require.NoError(t, err)
	assert.Nil(t, ids)
	ids, err = svc.queryMultipleRolesMenusByRoleIds(context.Background(), []int64{1})
	require.NoError(t, err)
	assert.Equal(t, []int64{1, 2}, ids)

	// GetNavigation & GetMyPermissionCode & GetInitialContext
	initCtx, err := svc.GetInitialContext(boostPlatformAdminCtx(), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Len(t, initCtx.GetMenus(), 1)
	assert.Len(t, initCtx.GetMenus()[0].Children, 1)
	assert.Equal(t, []string{"sys:user:list"}, initCtx.GetPermissions())
	assert.Equal(t, []string{"user.phone"}, initCtx.GetHiddenFields())
}

// --- 7. ApiService & ApiAuditLogService ---

type boostApiClient struct {
	permissionV1.ApiServiceClient
	items []*permissionV1.Api
	err   error
}

func (c *boostApiClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	return &permissionV1.CountApiResponse{Count: int64(len(c.items))}, c.err
}
func (c *boostApiClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &permissionV1.ListApiResponse{Items: c.items}, nil
}
func (c *boostApiClient) Delete(context.Context, *permissionV1.DeleteApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, c.err
}
func (c *boostApiClient) SyncApis(context.Context, *permissionV1.SyncApisRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, c.err
}

type boostRouteWalker struct{ err error }

func (w boostRouteWalker) WalkRoute(fn kratosHttp.WalkRouteFunc) error {
	if w.err != nil {
		return w.err
	}
	_ = fn(kratosHttp.RouteInfo{Path: "/b", Method: "POST"})
	_ = fn(kratosHttp.RouteInfo{Path: "/a", Method: "GET"})
	_ = fn(kratosHttp.RouteInfo{Path: "/a", Method: "DELETE"})
	return nil
}

type boostAuditLogClient struct {
	auditV1.ApiAuditLogServiceClient
	items []*auditV1.ApiAuditLog
	err   error
}

func (c *boostAuditLogClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &auditV1.ListApiAuditLogResponse{Items: c.items}, nil
}
func (c *boostAuditLogClient) Get(context.Context, *auditV1.GetApiAuditLogRequest, ...grpc.CallOption) (*auditV1.ApiAuditLog, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.items[0], nil
}

func TestBoost_ApiAndAuditLogServices(t *testing.T) {
	ac := &boostApiClient{items: []*permissionV1.Api{{Path: trans.Ptr("/users"), Method: trans.Ptr("GET"), Description: trans.Ptr("list"), ModuleDescription: trans.Ptr("user")}}}
	apiSvc := &ApiService{log: boostLog(), apiServiceClient: ac, routeWalker: boostRouteWalker{}}

	require.NoError(t, apiSvc.syncWithWalkRoute(boostPlatformAdminCtx()))
	apiSvc.routeWalker = boostRouteWalker{err: errors.New("walk err")}
	assert.Error(t, apiSvc.syncWithWalkRoute(boostPlatformAdminCtx()))
	apiSvc.routeWalker = nil
	assert.Error(t, apiSvc.syncWithWalkRoute(boostPlatformAdminCtx()))

	_, err := apiSvc.Delete(boostPlatformAdminCtx(), &permissionV1.DeleteApiRequest{})
	require.NoError(t, err)
	_, err = apiSvc.Delete(boostTenantUserCtx(2, 1), &permissionV1.DeleteApiRequest{})
	assert.Error(t, err)

	// ApiAuditLogService
	bctx := boostBootstrapCtx()
	alc := &boostAuditLogClient{items: []*auditV1.ApiAuditLog{
		{Path: trans.Ptr("/users"), HttpMethod: trans.Ptr("GET")},
		nil,
	}}
	auditSvc := NewApiAuditLogService(bctx, alc, ac)
	listResp, err := auditSvc.List(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, "list", listResp.Items[0].GetApiDescription())

	getResp, err := auditSvc.Get(context.Background(), &auditV1.GetApiAuditLogRequest{})
	require.NoError(t, err)
	assert.Equal(t, "user", getResp.GetApiModule())
}

// --- 8. RoleService, TenantService, AiProviderService, SkuService, CartService ---

type boostSkuClient struct{ catalogV1.SkuServiceClient }

func (c *boostSkuClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountSkuResponse, error) {
	return &catalogV1.CountSkuResponse{Count: 3}, nil
}
func (c *boostSkuClient) BatchCreate(context.Context, *catalogV1.BatchCreateSkusRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (c *boostSkuClient) AdjustStock(context.Context, *catalogV1.AdjustSkuStockRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type boostCartClient struct{ cartV1.CartServiceClient }

func (c *boostCartClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*cartV1.CountCartResponse, error) {
	return &cartV1.CountCartResponse{Count: 2}, nil
}
func (c *boostCartClient) BatchCreate(context.Context, *cartV1.BatchCreateCartsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestBoost_MiscServices(t *testing.T) {
	bctx := boostBootstrapCtx()

	// RoleService
	rc := &boostRoleClient{getRoleResp: &permissionV1.Role{Type: trans.Ptr(permissionV1.Role_TENANT), IsProtected: trans.Ptr(true)}}
	roleSvc := NewRoleService(bctx, rc, nil)
	_, err := roleSvc.Update(boostTenantUserCtx(2, 1), &permissionV1.UpdateRoleRequest{
		Id:         1,
		Data:       &permissionV1.Role{Code: trans.Ptr("admin"), Status: trans.Ptr(permissionV1.Role_ON)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "code", "status"}},
	})
	require.NoError(t, err)
	_, err = roleSvc.Update(boostTenantUserCtx(2, 1), &permissionV1.UpdateRoleRequest{
		Id:   1,
		Data: &permissionV1.Role{Code: trans.Ptr("admin")},
	})
	require.NoError(t, err)
	rc.getRoleResp = &permissionV1.Role{Type: trans.Ptr(permissionV1.Role_SYSTEM)}
	_, err = roleSvc.Update(boostTenantUserCtx(2, 1), &permissionV1.UpdateRoleRequest{Id: 1, Data: &permissionV1.Role{}})
	assert.Error(t, err)
	_, err = roleSvc.Delete(context.Background(), nil)
	assert.Error(t, err)
	_, err = roleSvc.Delete(context.Background(), &permissionV1.DeleteRoleRequest{})
	require.NoError(t, err)

	// AiProviderService maskApiKey & sealApiKey
	assert.Equal(t, "***", maskApiKey("short"))
	assert.Equal(t, "sk-***7890", maskApiKey("sk-1234567890"))
	aiSvc := NewAiProviderService(bctx, nil)
	p := &aiV1.AiProvider{ApiKey: trans.Ptr("sk-1234567890")}
	require.NoError(t, aiSvc.sealApiKey(p))
	assert.Equal(t, "sk-***7890", p.GetApiKeyHint())
	p2 := &aiV1.AiProvider{}
	require.NoError(t, aiSvc.sealApiKey(p2))
	assert.Nil(t, p2.ApiKey)

	// SkuService
	skuSvc := NewSkuService(bctx, &boostSkuClient{})
	cnt, err := skuSvc.Count(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), cnt.GetCount())
	_, err = skuSvc.BatchCreate(boostPlatformAdminCtx(), &catalogV1.BatchCreateSkusRequest{Items: []*catalogV1.Sku{{}}})
	require.NoError(t, err)
	_, err = skuSvc.BatchCreate(context.Background(), &catalogV1.BatchCreateSkusRequest{})
	assert.Error(t, err)
	_, err = skuSvc.AdjustStock(context.Background(), &catalogV1.AdjustSkuStockRequest{})
	require.NoError(t, err)

	// CartService
	cartSvc := NewCartService(bctx, &boostCartClient{})
	ccnt, err := cartSvc.Count(context.Background(), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), ccnt.GetCount())
	_, err = cartSvc.BatchCreate(boostPlatformAdminCtx(), &cartV1.BatchCreateCartsRequest{Items: []*cartV1.Cart{{}}})
	require.NoError(t, err)
	_, err = cartSvc.BatchCreate(context.Background(), &cartV1.BatchCreateCartsRequest{})
	assert.Error(t, err)

	// TenantService
	tenantSvc := &TenantService{log: boostLog(), tenantServiceClient: &stubTenantCli{}}
	_, err = tenantSvc.Delete(boostTenantUserCtx(2, 1), &identityV1.DeleteTenantRequest{})
	assert.Error(t, err)
	_, err = tenantSvc.Delete(boostPlatformAdminCtx(), &identityV1.DeleteTenantRequest{})
	require.NoError(t, err)
	_, err = tenantSvc.CreateTenantWithAdminUser(boostPlatformAdminCtx(), &identityV1.CreateTenantWithAdminUserRequest{})
	assert.Error(t, err)
	_, err = tenantSvc.CreateTenantWithAdminUser(boostPlatformAdminCtx(), &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{},
		User:   &identityV1.User{},
	})
	require.NoError(t, err)

	// TaskMonitorService helpers extra check
	assert.NotNil(t, zeroTimeToNil(time.Now()))
	_ = timestamppb.Now()
	_ = asynq.TaskInfo{}
}
