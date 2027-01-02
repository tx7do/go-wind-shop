package service

import (
	"context"
	"go-wind-shop/pkg/logx"
	"strings"
	"time"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-shop/app/core/service/internal/data"
	"go-wind-shop/app/core/service/internal/data/ent/privacy"

	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	"go-wind-shop/pkg/constants"
	"go-wind-shop/pkg/metadata"
)

func normalizeLoginVerifyError(err error) error {
	switch {
	case authenticationV1.IsUserNotFound(err),
		authenticationV1.IsUserFreeze(err),
		authenticationV1.IsInvalidPassword(err):
		return authenticationV1.ErrorInvalidPassword("invalid username or password")
	default:
		return err
	}
}

type AuthenticationService struct {
	authenticationV1.UnimplementedAuthenticationServiceServer

	userRepo   data.UserRepo
	roleRepo   *data.RoleRepo
	tenantRepo *data.TenantRepo

	permissionRepo *data.PermissionRepo

	userCredentialRepo *data.UserCredentialRepo

	authenticator     *data.Authenticator
	mfaFactorRepo     *data.UserMfaFactorRepo
	mfaChallengeCache *data.MfaChallengeCache
	rateLimiter       *data.LoginRateLimiter

	log *logx.Helper
}

func NewAuthenticationService(
	ctx *bootstrap.Context,
	authenticator *data.Authenticator,
	mfaFactorRepo *data.UserMfaFactorRepo,
	mfaChallengeCache *data.MfaChallengeCache,
	rateLimiter *data.LoginRateLimiter,
	userCredentialRepo *data.UserCredentialRepo,
	userRepo data.UserRepo,
	roleRepo *data.RoleRepo,
	tenantRepo *data.TenantRepo,
	permissionRepo *data.PermissionRepo,
) *AuthenticationService {
	l := logx.NewFromLogger(ctx.GetLogger().With("module", "authn/service/core-service"))
	return &AuthenticationService{
		log:                l,
		userRepo:           userRepo,
		userCredentialRepo: userCredentialRepo,
		tenantRepo:         tenantRepo,
		roleRepo:           roleRepo,
		permissionRepo:     permissionRepo,
		authenticator:      authenticator,
		mfaFactorRepo:      mfaFactorRepo,
		mfaChallengeCache:  mfaChallengeCache,
		rateLimiter:        rateLimiter,
	}
}

// Login 登录
func (s *AuthenticationService) Login(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	// 没有 viewer 信息，使用空的 NoopContext
	ctx = viewer.WithContext(ctx, viewer.NewNoopContext())
	// 绕过隐私保护中间件
	ctx = privacy.DecisionContext(ctx, privacy.Allow)
	ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))

	switch req.GetGrantType() {
	case authenticationV1.GrantType_password:
		return s.doGrantTypePassword(ctx, req)

	case authenticationV1.GrantType_refresh_token:
		return s.doGrantTypeRefreshToken(ctx, req)

	case authenticationV1.GrantType_client_credentials:
		return s.doGrantTypeClientCredentials(ctx, req)

	default:
		return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
	}
}

// containsPermission 检查权限代码列表中是否包含指定权限代码
func containsPermission(perms []string, target string) bool {
	for _, p := range perms {
		if p == target {
			return true
		}
	}
	return false
}

// authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne 一对一用户-租户关系的授权与丰富
func (s *AuthenticationService) authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(ctx context.Context, userID, tenantID int64, tokenPayload *authenticationV1.UserTokenPayload) error {
	hasBackendAccess := false

	if tenantID > 0 {
		// 检查租户状态
		tenant, _ := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Id{Id: tenantID},
		})
		if tenant == nil || tenant.GetStatus() != identityV1.Tenant_ON {
			return authenticationV1.ErrorForbidden("insufficient authority")
		}
	}

	// 获取角色 ID 列表
	roleIDs, err := s.userRepo.ListRoleIDsByUserID(ctx, userID)
	if err != nil || len(roleIDs) == 0 {
		s.log.Errorf("get roles by user [%d] failed [%v]", userID, err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取权限 ID 列表
	permissionIDs, err := s.roleRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
	if err != nil || len(permissionIDs) == 0 {
		s.log.Errorf("get permissions by role ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取权限代码列表
	permissionCodes, err := s.permissionRepo.ListPermissionCodesByIds(ctx, permissionIDs)
	if err != nil || len(permissionCodes) == 0 {
		s.log.Errorf("get permission codes by ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 检查是否包含系统访问后台权限
	if containsPermission(permissionCodes, constants.SystemAccessBackendPermissionCode) {
		hasBackendAccess = true
	}

	// 授权决策
	if !hasBackendAccess {
		s.log.Errorf("user [%d] has no backend access permission", userID)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取角色代码列表
	roleCodes, err := s.roleRepo.ListRoleCodesByIds(ctx, roleIDs)
	if err != nil || len(roleCodes) == 0 {
		s.log.Errorf("list role codes by role ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}
	tokenPayload.Roles = roleCodes

	return nil
}

// authorizeAndEnrichUserTokenPayload 授权并丰富用户令牌载荷
//
// 当前用户-租户关系固定为一对一（constants.DefaultUserTenantType），
// 直接委托一对一实现。一对多实现保留在 repo 层作为预留，待启用时
// 在此处分流。
func (s *AuthenticationService) authorizeAndEnrichUserTokenPayload(ctx context.Context, userID, tenantID int64, tokenPayload *authenticationV1.UserTokenPayload) error {
	return s.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(ctx, userID, tenantID, tokenPayload)
}

// fillAdminFlags 按角色码填充 token 的平台/租户管理员标志。
// 该标志此前从未被赋值（仅消费无生产），导致下游 GetIsPlatformAdmin 判定
// （任务监控守卫、MFA 重置、用户管理越权校验等）形同虚设。（对齐上游）
func fillAdminFlags(tokenPayload *authenticationV1.UserTokenPayload, roleCodes []string) {
	for _, rc := range roleCodes {
		if rc == constants.PlatformAdminRoleCode && tokenPayload.GetTenantId() == 0 {
			tokenPayload.IsPlatformAdmin = trans.Ptr(true)
		}
		if rc == constants.TenantAdminRoleCode {
			tokenPayload.IsTenantAdmin = trans.Ptr(true)
		}
	}
}

// resolveUserAuthority 解析用户权限信息
func (s *AuthenticationService) resolveUserAuthority(ctx context.Context, user *identityV1.User, tokenPayload *authenticationV1.UserTokenPayload) error {
	if user.GetStatus() != identityV1.User_NORMAL {
		s.log.Errorf("user [%d] is [%v]", user.GetId(), user.GetStatus())
		return authenticationV1.ErrorForbidden("user is disabled")
	}

	if err := s.authorizeAndEnrichUserTokenPayload(ctx, user.GetId(), user.GetTenantId(), tokenPayload); err != nil {
		return err
	}

	return nil
}

// doGrantTypePassword 处理授权类型 - 密码
func (s *AuthenticationService) doGrantTypePassword(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	// ===== 租户解析：tenant_code 留空视为平台（tenant 0），非空则按编号定位租户 =====
	// 解析后的 tenantID 限定后续凭证查询范围，消除同名 identifier 跨租户歧义。
	var tenantID int64 = 0
	if code := req.GetTenantCode(); strings.TrimSpace(code) != "" {
		tenant, _ := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Code{Code: code},
		})
		// 查不到、或租户非启用状态，统一返回同一文案，防止通过返回差异枚举有效租户编号
		if tenant == nil || tenant.GetStatus() != identityV1.Tenant_ON {
			return nil, authenticationV1.ErrorBadRequest("invalid tenant")
		}
		tenantID = tenant.GetId()
	}

	// ===== 凭证校验：在解析出的 tenant 范围内查单条凭证并校验密码 =====
	var matchedUserID int64
	var err error
	matchedUserID, err = s.userCredentialRepo.FindUserCredential(ctx, tenantID, authenticationV1.UserCredential_USERNAME, req.GetUsername(), req.GetPassword(), true)
	if err != nil {
		// 服务端日志保留真实原因（USER_NOT_FOUND / USER_FREEZE / INVALID_PASSWORD），便于运维排查
		s.log.Errorf("verify user credential failed for username [%s]: %s", req.GetUsername(), err.Error())

		return nil, normalizeLoginVerifyError(err)
	}

	// 获取用户信息（按凭证归属的 user_id 精确查找，避免同 identifier 多租户歧义）
	var user *identityV1.User
	user, err = s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: matchedUserID},
	})
	if err != nil {
		s.log.Errorf("get user by id [%d] failed [%s]", matchedUserID, err.Error())
		return nil, err
	}

	// 纵深防御：凭证行的 tenant 必须与用户行的 tenant 一致，否则拒绝登录
	if user.GetTenantId() != tenantID {
		s.log.Errorf("tenant mismatch for user [%d]: credential tenant [%d] vs user tenant [%d]",
			matchedUserID, tenantID, user.GetTenantId())
		return nil, authenticationV1.ErrorBadRequest("invalid tenant")
	}

	tokenPayload := &authenticationV1.UserTokenPayload{
		UserId:   user.GetId(),
		TenantId: user.TenantId,
		Username: user.Username,
		ClientId: req.ClientId,
		DeviceId: req.DeviceId,
	}

	// 验证权限
	if err = s.resolveUserAuthority(ctx, user, tokenPayload); err != nil {
		return nil, err
	}

	roleCodes, err := s.roleRepo.ListRoleCodesByIds(ctx, user.GetRoleIds())
	if err != nil {
		s.log.Errorf("get user role codes failed [%s]", err.Error())
	}
	if roleCodes != nil {
		user.Roles = roleCodes
	}
	fillAdminFlags(tokenPayload, roleCodes)

	// 生成令牌
	// ===== MFA 闸门：若该用户绑定了 ENABLED 的 TOTP 因子，则不签发 token， =====
	// ===== 改为签发 operation_id，要求前端走二次验证（MfaService.VerifyMFAChallenge）。
	if s.mfaFactorRepo != nil {
		needMfa, merr := s.mfaFactorRepo.HasEnabledTotp(ctx, user.GetTenantId(), user.GetId())
		if merr != nil {
			s.log.Errorf("check mfa factor failed for user [%d]: %s", user.GetId(), merr.Error())
			return nil, authenticationV1.ErrorInternalServerError("mfa check failed")
		}
		if needMfa && s.mfaChallengeCache != nil {
			opId, cerr := s.mfaChallengeCache.SetLoginChallenge(ctx, tokenPayload, req.GetClientType())
			if cerr != nil {
				s.log.Errorf("set mfa login challenge failed for user [%d]: %s", user.GetId(), cerr.Error())
				return nil, authenticationV1.ErrorInternalServerError("mfa challenge failed")
			}
			return &authenticationV1.LoginResponse{
				TokenType:      authenticationV1.TokenType_bearer,
				AccessToken:    "",
				MfaOperationId: trans.Ptr(opId),
			}, nil
		}
	}

	accessToken, refreshToken, _, err := s.authenticator.CreateUserToken(ctx, req.GetClientType(), tokenPayload)
	if err != nil {
		return nil, err
	}

	return &authenticationV1.LoginResponse{
		TokenType:        authenticationV1.TokenType_bearer,
		AccessToken:      accessToken,
		RefreshToken:     trans.Ptr(refreshToken),
		ExpiresIn:        int64(s.authenticator.GetAccessTokenExpires(req.GetClientType()).Seconds()),
		RefreshExpiresIn: trans.Ptr(int64(s.authenticator.GetRefreshTokenExpires(req.GetClientType()).Seconds())),
	}, nil
}

// doGrantTypeRefreshToken 处理授权类型 - 刷新令牌
func (s *AuthenticationService) doGrantTypeRefreshToken(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	// 本端点在 BFF 侧为鉴权白名单（AT 过期是刷新的前提），ctx 无 operator 元数据。
	// 与 doGrantTypePassword 同理：无 viewer 信息使用空 NoopContext 并绕过隐私
	// 保护中间件，否则下方 userRepo.Get 等查询因缺 ViewerContext 直接失败。
	// RT 与 user_id/jti 的值比对已由 VerifyRefreshToken 完成真实鉴权。
	ctx = viewer.WithContext(ctx, viewer.NewNoopContext())
	ctx = privacy.DecisionContext(ctx, privacy.Allow)
	ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))

	// 先验证刷新令牌再查用户信息/权限，防止未鉴权调用方通过错误差异枚举有效用户ID与账号状态。
	if err := s.authenticator.VerifyRefreshToken(ctx, req.GetClientType(), req.GetUserId(), req.GetJti(), req.GetRefreshToken()); err != nil {
		s.log.Errorf("verify refresh token failed for user [%d]: [%s]", req.GetUserId(), err)
		return nil, authenticationV1.ErrorIncorrectRefreshToken("invalid refresh token")
	}

	// 获取用户信息
	user, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: req.GetUserId(),
		},
	})
	if err != nil {
		return nil, err
	}

	tokenPayload := &authenticationV1.UserTokenPayload{
		UserId:   user.GetId(),
		TenantId: user.TenantId,
		Username: user.Username,
		ClientId: req.ClientId,
		DeviceId: req.DeviceId,
	}

	// 解析用户权限信息
	err = s.resolveUserAuthority(ctx, user, tokenPayload)
	if err != nil {
		s.log.Errorf("resolve user [%d] authority failed [%s]", user.GetId(), err.Error())
		return nil, err
	}

	roleCodes, err := s.roleRepo.ListRoleCodesByIds(ctx, user.GetRoleIds())
	if err != nil {
		s.log.Errorf("get user role codes failed [%s]", err.Error())
	}
	if roleCodes != nil {
		user.Roles = roleCodes
	}
	fillAdminFlags(tokenPayload, roleCodes)

	// 生成令牌
	accessToken, refreshToken, _, err := s.authenticator.CreateUserToken(ctx, req.GetClientType(), tokenPayload)
	if err != nil {
		return nil, authenticationV1.ErrorServiceUnavailable("generate token failed")
	}

	return &authenticationV1.LoginResponse{
		TokenType:        authenticationV1.TokenType_bearer,
		AccessToken:      accessToken,
		RefreshToken:     trans.Ptr(refreshToken),
		ExpiresIn:        int64(s.authenticator.GetAccessTokenExpires(req.GetClientType()).Seconds()),
		RefreshExpiresIn: trans.Ptr(int64(s.authenticator.GetRefreshTokenExpires(req.GetClientType()).Seconds())),
	}, nil
}

// doGrantTypeClientCredentials 处理授权类型 - 客户端凭据
func (s *AuthenticationService) doGrantTypeClientCredentials(_ context.Context, _ *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
}

// Logout 登出
func (s *AuthenticationService) Logout(ctx context.Context, req *authenticationV1.LogoutRequest) (*emptypb.Empty, error) {
	if err := s.authenticator.RevokeUserToken(ctx, req.GetClientType(), req.GetUserId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// RegisterUser 注册用户
func (s *AuthenticationService) RegisterUser(ctx context.Context, req *authenticationV1.RegisterUserRequest) (*authenticationV1.RegisterUserResponse, error) {
	var err error

	var tenantId *int64
	if constants.IsTenantModeEnabled {
		var tenant *identityV1.Tenant
		tenant, err = s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Code{Code: req.GetTenantCode()},
		})
		if err != nil {
			s.log.Errorf("get tenant by code [%s] failed: %v", req.GetTenantCode(), err)
			return nil, authenticationV1.ErrorServiceUnavailable("failed to get tenant information")
		}

		if tenant != nil {
			tenantId = tenant.Id
		}
	}

	user, err := s.userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId: tenantId,
			Username: trans.Ptr(req.Username),
			Email:    req.Email,
			Status:   trans.Ptr(identityV1.User_NORMAL),
		},
	})
	if err != nil {
		s.log.Errorf("create user error: %v", err)
		return nil, err
	}

	if err = s.userCredentialRepo.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:   user.Id,
			TenantId: user.TenantId,

			IdentityType: authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:   trans.Ptr(req.GetUsername()),

			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr(req.GetPassword()),

			IsPrimary: trans.Ptr(true),
			Status:    authenticationV1.UserCredential_ENABLED.Enum(),
		},
	}); err != nil {
		s.log.Errorf("create user credentials error: %v", err)
		return nil, err
	}

	return &authenticationV1.RegisterUserResponse{
		UserId: user.GetId(),
	}, nil
}

// RefreshToken 刷新令牌
func (s *AuthenticationService) RefreshToken(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	// 校验授权类型
	if req.GetGrantType() != authenticationV1.GrantType_refresh_token {
		return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
	}

	return s.doGrantTypeRefreshToken(ctx, req)
}

// ValidateToken 验证令牌
func (s *AuthenticationService) ValidateToken(ctx context.Context, req *authenticationV1.ValidateTokenRequest) (*authenticationV1.ValidateTokenResponse, error) {
	return s.authenticator.Authenticate(ctx, req)
}

func (s *AuthenticationService) GetAccessTokens(ctx context.Context, req *authenticationV1.GetAccessTokensRequest) (*authenticationV1.GetAccessTokensResponse, error) {
	accessTokens := s.authenticator.GetAccessTokens(ctx, req.GetClientType(), req.GetUserId())
	return &authenticationV1.GetAccessTokensResponse{
		AccessTokens: accessTokens,
	}, nil
}

func (s *AuthenticationService) BlockToken(ctx context.Context, req *authenticationV1.BlockTokenRequest) (*authenticationV1.BlockTokenResponse, error) {
	if err := s.authenticator.BlockToken(ctx, req); err != nil {
		return nil, err
	}

	var blockedUntil time.Time
	if d := req.GetDuration(); d != nil && d.AsDuration() > 0 {
		blockedUntil = time.Now().Add(d.AsDuration())
	}

	return &authenticationV1.BlockTokenResponse{
		BlockedUntil: timeutil.TimeToTimestamppb(trans.Ptr(blockedUntil)),
	}, nil
}

func (s *AuthenticationService) UnblockToken(ctx context.Context, req *authenticationV1.UnblockTokenRequest) (*emptypb.Empty, error) {
	if err := s.authenticator.UnblockToken(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *AuthenticationService) RevokeTokenById(ctx context.Context, req *authenticationV1.RevokeTokenByIdRequest) (*emptypb.Empty, error) {
	if err := s.authenticator.RevokeTokenByJti(ctx, req.ClientType, req.GetUserId(), req.GetJti()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
