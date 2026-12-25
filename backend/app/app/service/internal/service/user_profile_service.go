package service

import (
	"context"

	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"
	"google.golang.org/protobuf/types/known/emptypb"

	appV1 "go-wind-shop/api/gen/go/app/service/v1"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"

	"go-wind-shop/pkg/middleware/auth"
)

type UserProfileService struct {
	appV1.UserProfileServiceHTTPServer

	log *logx.Helper

	userServiceClient     identityV1.UserServiceClient
	tenantServiceClient   identityV1.TenantServiceClient
	orgUnitServiceClient  identityV1.OrgUnitServiceClient
	positionServiceClient identityV1.PositionServiceClient

	roleServiceClient permissionV1.RoleServiceClient

	userCredentialServiceClient authenticationV1.UserCredentialServiceClient
}

func NewUserProfileService(
	ctx *bootstrap.Context,
	userServiceClient identityV1.UserServiceClient,
	tenantServiceClient identityV1.TenantServiceClient,
	orgUnitServiceClient identityV1.OrgUnitServiceClient,
	positionServiceClient identityV1.PositionServiceClient,
	roleServiceClient permissionV1.RoleServiceClient,
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient,
) *UserProfileService {
	return &UserProfileService{
		log:                         logx.New(ctx.NewLoggerHelper("user-profile/service/app-service")),
		userServiceClient:           userServiceClient,
		tenantServiceClient:         tenantServiceClient,
		orgUnitServiceClient:        orgUnitServiceClient,
		positionServiceClient:       positionServiceClient,
		roleServiceClient:           roleServiceClient,
		userCredentialServiceClient: userCredentialServiceClient,
	}
}

func (s *UserProfileService) GetUser(ctx context.Context, _ *emptypb.Empty) (*identityV1.User, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

var allowedProfileUpdateFields = map[string]bool{
	"nickname":    true,
	"realname":    true,
	"avatar":      true,
	"email":       true,
	"mobile":      true,
	"gender":      true,
	"description": true,
	"address":     true,
	"updated_by":  true,
}

func (s *UserProfileService) UpdateUser(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, appV1.ErrorBadRequest("invalid parameter")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 强制锁定本人 ID，并清空所有特权/归属字段（防越权提权：角色/租户/状态/组织/职位）。
	req.Data.Id = trans.Ptr(operator.UserId)
	req.Id = operator.UserId
	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	req.Data.TenantId = nil
	req.Data.Status = nil
	req.Data.RoleId = nil
	req.Data.RoleIds = nil
	req.Data.Roles = nil
	req.Data.OrgUnitId = nil
	req.Data.OrgUnitIds = nil
	req.Data.PositionId = nil
	req.Data.PositionIds = nil

	if req.UpdateMask != nil {
		filtered := make([]string, 0, len(req.UpdateMask.Paths)+1)
		hasUpdatedBy := false
		for _, p := range req.UpdateMask.Paths {
			if allowedProfileUpdateFields[p] {
				filtered = append(filtered, p)
				if p == "updated_by" {
					hasUpdatedBy = true
				}
			}
		}
		if !hasUpdatedBy {
			filtered = append(filtered, "updated_by")
		}
		req.UpdateMask.Paths = filtered
	}

	return s.userServiceClient.Update(ctx, req)
}

func (s *UserProfileService) ChangePassword(ctx context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	return s.userCredentialServiceClient.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    operator.GetUsername(),
		OldCredential: req.GetOldPassword(),
		NewCredential: req.GetNewPassword(),
	})
}
