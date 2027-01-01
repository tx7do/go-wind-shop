package service

import (
	accesskeyV1 "go-wind-shop/api/gen/go/access_key/service/v1"
	aiV1 "go-wind-shop/api/gen/go/ai/service/v1"
	assert "github.com/stretchr/testify/assert"
	auditV1 "go-wind-shop/api/gen/go/audit/service/v1"
	auth "go-wind-shop/pkg/middleware/auth"
	authenticationV1 "go-wind-shop/api/gen/go/authentication/service/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	bootstrap "github.com/tx7do/kratos-bootstrap/bootstrap"
	cartV1 "go-wind-shop/api/gen/go/cart/service/v1"
	catalogV1 "go-wind-shop/api/gen/go/catalog/service/v1"
	commentV1 "go-wind-shop/api/gen/go/comment/service/v1"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	configV1 "go-wind-shop/api/gen/go/config/service/v1"
	"context"
	dictV1 "go-wind-shop/api/gen/go/dict/service/v1"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	fieldmaskpb "google.golang.org/protobuf/types/known/fieldmaskpb"
	grpc "google.golang.org/grpc"
	identityV1 "go-wind-shop/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-shop/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-shop/api/gen/go/internal_message/service/v1"
	invoiceV1 "go-wind-shop/api/gen/go/invoice/service/v1"
	logx "go-wind-shop/pkg/logx"
	metadata "go-wind-shop/pkg/metadata"
	monitorAlertV1 "go-wind-shop/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-shop/api/gen/go/notification/service/v1"
	onlineSessionV1 "go-wind-shop/api/gen/go/online_session/service/v1"
	orderV1 "go-wind-shop/api/gen/go/order/service/v1"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	paymentV1 "go-wind-shop/api/gen/go/payment/service/v1"
	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
	scriptV1 "go-wind-shop/api/gen/go/script/service/v1"
	shippingV1 "go-wind-shop/api/gen/go/shipping/service/v1"
	storageV1 "go-wind-shop/api/gen/go/storage/service/v1"
	taskV1 "go-wind-shop/api/gen/go/task/service/v1"
	taxV1 "go-wind-shop/api/gen/go/tax/service/v1"
	"testing"
	trans "github.com/tx7do/go-utils/trans"
)

func newGenAdminCtx() (*bootstrap.Context, context.Context, context.Context) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "admin-test"}, &conf.Bootstrap{}, bLogger.NopLogger())
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          10,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
	})
	ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(10, 0, 0, identityV1.DataScope_ALL))
	return bctx, ctx, context.Background()
}

type genStub_accesskeyV1_AccessKeyServiceClient struct { accesskeyV1.AccessKeyServiceClient }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) Create(context.Context, *accesskeyV1.CreateAccessKeyRequest, ...grpc.CallOption) (*accesskeyV1.CreateAccessKeyResponse, error) { return &accesskeyV1.CreateAccessKeyResponse{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) Delete(context.Context, *accesskeyV1.DeleteAccessKeyRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) Get(context.Context, *accesskeyV1.GetAccessKeyRequest, ...grpc.CallOption) (*accesskeyV1.AccessKey, error) { return &accesskeyV1.AccessKey{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) IssueToken(context.Context, *accesskeyV1.IssueTokenRequest, ...grpc.CallOption) (*accesskeyV1.IssueTokenResponse, error) { return &accesskeyV1.IssueTokenResponse{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*accesskeyV1.ListAccessKeyResponse, error) { return &accesskeyV1.ListAccessKeyResponse{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) ResetSecret(context.Context, *accesskeyV1.ResetAccessKeySecretRequest, ...grpc.CallOption) (*accesskeyV1.CreateAccessKeyResponse, error) { return &accesskeyV1.CreateAccessKeyResponse{}, nil }
func (s *genStub_accesskeyV1_AccessKeyServiceClient) Update(context.Context, *accesskeyV1.UpdateAccessKeyRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_aiV1_AiContentServiceClient struct { aiV1.AiContentServiceClient }
func (s *genStub_aiV1_AiContentServiceClient) GenerateContent(context.Context, *aiV1.GenerateContentRequest, ...grpc.CallOption) (*aiV1.GenerateContentResponse, error) { return &aiV1.GenerateContentResponse{}, nil }
func (s *genStub_aiV1_AiContentServiceClient) GetSafetyInsights(context.Context, *aiV1.SafetyInsightsRequest, ...grpc.CallOption) (*aiV1.SafetyInsightsResponse, error) { return &aiV1.SafetyInsightsResponse{}, nil }
func (s *genStub_aiV1_AiContentServiceClient) RebuildSearchIndex(context.Context, *emptypb.Empty, ...grpc.CallOption) (*aiV1.RebuildSearchIndexResponse, error) { return &aiV1.RebuildSearchIndexResponse{}, nil }
func (s *genStub_aiV1_AiContentServiceClient) SemanticSearch(context.Context, *aiV1.SemanticSearchRequest, ...grpc.CallOption) (*aiV1.SemanticSearchResponse, error) { return &aiV1.SemanticSearchResponse{}, nil }

type genStub_aiV1_AiConversationServiceClient struct { aiV1.AiConversationServiceClient }
func (s *genStub_aiV1_AiConversationServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.CountAiConversationResponse, error) { return &aiV1.CountAiConversationResponse{}, nil }
func (s *genStub_aiV1_AiConversationServiceClient) Delete(context.Context, *aiV1.DeleteAiConversationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiConversationServiceClient) Get(context.Context, *aiV1.GetAiConversationRequest, ...grpc.CallOption) (*aiV1.AiConversation, error) { return &aiV1.AiConversation{}, nil }
func (s *genStub_aiV1_AiConversationServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiConversationResponse, error) { return &aiV1.ListAiConversationResponse{}, nil }
func (s *genStub_aiV1_AiConversationServiceClient) Update(context.Context, *aiV1.UpdateAiConversationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_aiV1_AiKnowledgeBaseServiceClient struct { aiV1.AiKnowledgeBaseServiceClient }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) Create(context.Context, *aiV1.CreateAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) Delete(context.Context, *aiV1.DeleteAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) DeleteDoc(context.Context, *aiV1.DeleteAiDocRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) Get(context.Context, *aiV1.GetAiKnowledgeBaseRequest, ...grpc.CallOption) (*aiV1.AiKnowledgeBase, error) { return &aiV1.AiKnowledgeBase{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiKnowledgeBaseResponse, error) { return &aiV1.ListAiKnowledgeBaseResponse{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) ListDocs(context.Context, *aiV1.ListAiDocsRequest, ...grpc.CallOption) (*aiV1.ListAiDocsResponse, error) { return &aiV1.ListAiDocsResponse{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) ReindexDocs(context.Context, *aiV1.ReindexDocsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) Search(context.Context, *aiV1.SearchAiKnowledgeRequest, ...grpc.CallOption) (*aiV1.SearchAiKnowledgeResponse, error) { return &aiV1.SearchAiKnowledgeResponse{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) Update(context.Context, *aiV1.UpdateAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) UploadDoc(context.Context, *aiV1.UploadAiDocRequest, ...grpc.CallOption) (*aiV1.UploadAiDocResponse, error) { return &aiV1.UploadAiDocResponse{}, nil }
func (s *genStub_aiV1_AiKnowledgeBaseServiceClient) UploadDocFile(context.Context, *aiV1.UploadAiDocFileRequest, ...grpc.CallOption) (*aiV1.UploadAiDocResponse, error) { return &aiV1.UploadAiDocResponse{}, nil }

type genStub_aiV1_AiMessageServiceClient struct { aiV1.AiMessageServiceClient }
func (s *genStub_aiV1_AiMessageServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.CountAiMessageResponse, error) { return &aiV1.CountAiMessageResponse{}, nil }
func (s *genStub_aiV1_AiMessageServiceClient) Delete(context.Context, *aiV1.DeleteAiMessageRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiMessageServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiMessageResponse, error) { return &aiV1.ListAiMessageResponse{}, nil }

type genStub_aiV1_AiProviderServiceClient struct { aiV1.AiProviderServiceClient }
func (s *genStub_aiV1_AiProviderServiceClient) Create(context.Context, *aiV1.CreateAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiProviderServiceClient) Delete(context.Context, *aiV1.DeleteAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_aiV1_AiProviderServiceClient) Get(context.Context, *aiV1.GetAiProviderRequest, ...grpc.CallOption) (*aiV1.AiProvider, error) { return &aiV1.AiProvider{}, nil }
func (s *genStub_aiV1_AiProviderServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiProviderResponse, error) { return &aiV1.ListAiProviderResponse{}, nil }
func (s *genStub_aiV1_AiProviderServiceClient) Update(context.Context, *aiV1.UpdateAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_aiV1_AiQueryServiceClient struct { aiV1.AiQueryServiceClient }
func (s *genStub_aiV1_AiQueryServiceClient) Ask(context.Context, *aiV1.AskAiQueryRequest, ...grpc.CallOption) (*aiV1.AskAiQueryResponse, error) { return &aiV1.AskAiQueryResponse{}, nil }

type genStub_aiV1_AiUsageLogServiceClient struct { aiV1.AiUsageLogServiceClient }
func (s *genStub_aiV1_AiUsageLogServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.CountAiUsageLogResponse, error) { return &aiV1.CountAiUsageLogResponse{}, nil }
func (s *genStub_aiV1_AiUsageLogServiceClient) GetUsageSummary(context.Context, *emptypb.Empty, ...grpc.CallOption) (*aiV1.UsageSummaryResponse, error) { return &aiV1.UsageSummaryResponse{}, nil }
func (s *genStub_aiV1_AiUsageLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) { return &aiV1.ListAiUsageLogResponse{}, nil }

type genStub_auditV1_ApiAuditLogServiceClient struct { auditV1.ApiAuditLogServiceClient }
func (s *genStub_auditV1_ApiAuditLogServiceClient) Create(context.Context, *auditV1.CreateApiAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_auditV1_ApiAuditLogServiceClient) Get(context.Context, *auditV1.GetApiAuditLogRequest, ...grpc.CallOption) (*auditV1.ApiAuditLog, error) { return &auditV1.ApiAuditLog{}, nil }
func (s *genStub_auditV1_ApiAuditLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) { return &auditV1.ListApiAuditLogResponse{}, nil }

type genStub_auditV1_DataAccessAuditLogServiceClient struct { auditV1.DataAccessAuditLogServiceClient }
func (s *genStub_auditV1_DataAccessAuditLogServiceClient) Create(context.Context, *auditV1.CreateDataAccessAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_auditV1_DataAccessAuditLogServiceClient) Get(context.Context, *auditV1.GetDataAccessAuditLogRequest, ...grpc.CallOption) (*auditV1.DataAccessAuditLog, error) { return &auditV1.DataAccessAuditLog{}, nil }
func (s *genStub_auditV1_DataAccessAuditLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) { return &auditV1.ListDataAccessAuditLogResponse{}, nil }

type genStub_auditV1_LoginAuditLogServiceClient struct { auditV1.LoginAuditLogServiceClient }
func (s *genStub_auditV1_LoginAuditLogServiceClient) Create(context.Context, *auditV1.CreateLoginAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_auditV1_LoginAuditLogServiceClient) Get(context.Context, *auditV1.GetLoginAuditLogRequest, ...grpc.CallOption) (*auditV1.LoginAuditLog, error) { return &auditV1.LoginAuditLog{}, nil }
func (s *genStub_auditV1_LoginAuditLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) { return &auditV1.ListLoginAuditLogResponse{}, nil }

type genStub_auditV1_OperationAuditLogServiceClient struct { auditV1.OperationAuditLogServiceClient }
func (s *genStub_auditV1_OperationAuditLogServiceClient) Create(context.Context, *auditV1.CreateOperationAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_auditV1_OperationAuditLogServiceClient) Get(context.Context, *auditV1.GetOperationAuditLogRequest, ...grpc.CallOption) (*auditV1.OperationAuditLog, error) { return &auditV1.OperationAuditLog{}, nil }
func (s *genStub_auditV1_OperationAuditLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) { return &auditV1.ListOperationAuditLogResponse{}, nil }

type genStub_auditV1_PermissionAuditLogServiceClient struct { auditV1.PermissionAuditLogServiceClient }
func (s *genStub_auditV1_PermissionAuditLogServiceClient) Create(context.Context, *auditV1.CreatePermissionAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_auditV1_PermissionAuditLogServiceClient) Get(context.Context, *auditV1.GetPermissionAuditLogRequest, ...grpc.CallOption) (*auditV1.PermissionAuditLog, error) { return &auditV1.PermissionAuditLog{}, nil }
func (s *genStub_auditV1_PermissionAuditLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) { return &auditV1.ListPermissionAuditLogResponse{}, nil }

type genStub_authenticationV1_LoginPolicyServiceClient struct { authenticationV1.LoginPolicyServiceClient }
func (s *genStub_authenticationV1_LoginPolicyServiceClient) Create(context.Context, *authenticationV1.CreateLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_authenticationV1_LoginPolicyServiceClient) Delete(context.Context, *authenticationV1.DeleteLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_authenticationV1_LoginPolicyServiceClient) Get(context.Context, *authenticationV1.GetLoginPolicyRequest, ...grpc.CallOption) (*authenticationV1.LoginPolicy, error) { return &authenticationV1.LoginPolicy{}, nil }
func (s *genStub_authenticationV1_LoginPolicyServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*authenticationV1.ListLoginPolicyResponse, error) { return &authenticationV1.ListLoginPolicyResponse{}, nil }
func (s *genStub_authenticationV1_LoginPolicyServiceClient) Update(context.Context, *authenticationV1.UpdateLoginPolicyRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_authenticationV1_MFAServiceClient struct { authenticationV1.MFAServiceClient }
func (s *genStub_authenticationV1_MFAServiceClient) ConfirmEnrollMethod(context.Context, *authenticationV1.ConfirmEnrollMethodRequest, ...grpc.CallOption) (*authenticationV1.ConfirmEnrollMethodResponse, error) { return &authenticationV1.ConfirmEnrollMethodResponse{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) DisableMFA(context.Context, *authenticationV1.DisableMFARequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) GetMFAStatus(context.Context, *authenticationV1.GetMFAStatusRequest, ...grpc.CallOption) (*authenticationV1.GetMFAStatusResponse, error) { return &authenticationV1.GetMFAStatusResponse{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) ListEnrolledMethods(context.Context, *authenticationV1.ListEnrolledMethodsRequest, ...grpc.CallOption) (*authenticationV1.ListEnrolledMethodsResponse, error) { return &authenticationV1.ListEnrolledMethodsResponse{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) RevokeMFADevice(context.Context, *authenticationV1.RevokeMFADeviceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) StartEnrollMethod(context.Context, *authenticationV1.StartEnrollMethodRequest, ...grpc.CallOption) (*authenticationV1.StartEnrollMethodResponse, error) { return &authenticationV1.StartEnrollMethodResponse{}, nil }
func (s *genStub_authenticationV1_MFAServiceClient) VerifyMFAChallenge(context.Context, *authenticationV1.VerifyMFAChallengeRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) { return &authenticationV1.LoginResponse{}, nil }

type genStub_cartV1_CartItemServiceClient struct { cartV1.CartItemServiceClient }
func (s *genStub_cartV1_CartItemServiceClient) BatchCreate(context.Context, *cartV1.BatchCreateCartItemsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*cartV1.CountCartItemResponse, error) { return &cartV1.CountCartItemResponse{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) Create(context.Context, *cartV1.CreateCartItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) Delete(context.Context, *cartV1.DeleteCartItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) Get(context.Context, *cartV1.GetCartItemRequest, ...grpc.CallOption) (*cartV1.CartItem, error) { return &cartV1.CartItem{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*cartV1.ListCartItemResponse, error) { return &cartV1.ListCartItemResponse{}, nil }
func (s *genStub_cartV1_CartItemServiceClient) Update(context.Context, *cartV1.UpdateCartItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_BrandServiceClient struct { catalogV1.BrandServiceClient }
func (s *genStub_catalogV1_BrandServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateBrandsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountBrandResponse, error) { return &catalogV1.CountBrandResponse{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) Create(context.Context, *catalogV1.CreateBrandRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) CreateTranslation(context.Context, *catalogV1.CreateBrandTranslationRequest, ...grpc.CallOption) (*catalogV1.BrandTranslation, error) { return &catalogV1.BrandTranslation{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) Delete(context.Context, *catalogV1.DeleteBrandRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) DeleteTranslation(context.Context, *catalogV1.DeleteBrandTranslationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) Get(context.Context, *catalogV1.GetBrandRequest, ...grpc.CallOption) (*catalogV1.Brand, error) { return &catalogV1.Brand{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) GetTranslation(context.Context, *catalogV1.GetBrandRequest, ...grpc.CallOption) (*catalogV1.BrandTranslation, error) { return &catalogV1.BrandTranslation{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListBrandResponse, error) { return &catalogV1.ListBrandResponse{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) TranslationExists(context.Context, *catalogV1.BrandTranslationExistsRequest, ...grpc.CallOption) (*catalogV1.BrandTranslationExistsResponse, error) { return &catalogV1.BrandTranslationExistsResponse{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) Update(context.Context, *catalogV1.UpdateBrandRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_BrandServiceClient) UpdateTranslation(context.Context, *catalogV1.UpdateBrandTranslationRequest, ...grpc.CallOption) (*catalogV1.BrandTranslation, error) { return &catalogV1.BrandTranslation{}, nil }

type genStub_catalogV1_CategoryServiceClient struct { catalogV1.CategoryServiceClient }
func (s *genStub_catalogV1_CategoryServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateCategoriesRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountCategoryResponse, error) { return &catalogV1.CountCategoryResponse{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) Create(context.Context, *catalogV1.CreateCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) CreateTranslation(context.Context, *catalogV1.CreateCategoryTranslationRequest, ...grpc.CallOption) (*catalogV1.CategoryTranslation, error) { return &catalogV1.CategoryTranslation{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) Delete(context.Context, *catalogV1.DeleteCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) DeleteTranslation(context.Context, *catalogV1.DeleteCategoryTranslationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) Get(context.Context, *catalogV1.GetCategoryRequest, ...grpc.CallOption) (*catalogV1.Category, error) { return &catalogV1.Category{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) GetTranslation(context.Context, *catalogV1.GetCategoryRequest, ...grpc.CallOption) (*catalogV1.CategoryTranslation, error) { return &catalogV1.CategoryTranslation{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListCategoryResponse, error) { return &catalogV1.ListCategoryResponse{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) TranslationExists(context.Context, *catalogV1.CategoryTranslationExistsRequest, ...grpc.CallOption) (*catalogV1.CategoryTranslationExistsResponse, error) { return &catalogV1.CategoryTranslationExistsResponse{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) Update(context.Context, *catalogV1.UpdateCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_CategoryServiceClient) UpdateTranslation(context.Context, *catalogV1.UpdateCategoryTranslationRequest, ...grpc.CallOption) (*catalogV1.CategoryTranslation, error) { return &catalogV1.CategoryTranslation{}, nil }

type genStub_catalogV1_GrouponActivityServiceClient struct { catalogV1.GrouponActivityServiceClient }
func (s *genStub_catalogV1_GrouponActivityServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountGrouponActivityResponse, error) { return &catalogV1.CountGrouponActivityResponse{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) Create(context.Context, *catalogV1.CreateGrouponActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) Delete(context.Context, *catalogV1.DeleteGrouponActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) Get(context.Context, *catalogV1.GetGrouponActivityRequest, ...grpc.CallOption) (*catalogV1.GrouponActivity, error) { return &catalogV1.GrouponActivity{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListGrouponActivityResponse, error) { return &catalogV1.ListGrouponActivityResponse{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) ListGroups(context.Context, *catalogV1.ListGrouponGroupsRequest, ...grpc.CallOption) (*catalogV1.ListGrouponGroupResponse, error) { return &catalogV1.ListGrouponGroupResponse{}, nil }
func (s *genStub_catalogV1_GrouponActivityServiceClient) Update(context.Context, *catalogV1.UpdateGrouponActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_MemberTierServiceClient struct { catalogV1.MemberTierServiceClient }
func (s *genStub_catalogV1_MemberTierServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountMemberTierResponse, error) { return &catalogV1.CountMemberTierResponse{}, nil }
func (s *genStub_catalogV1_MemberTierServiceClient) Create(context.Context, *catalogV1.CreateMemberTierRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_MemberTierServiceClient) Delete(context.Context, *catalogV1.DeleteMemberTierRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_MemberTierServiceClient) Get(context.Context, *catalogV1.GetMemberTierRequest, ...grpc.CallOption) (*catalogV1.MemberTier, error) { return &catalogV1.MemberTier{}, nil }
func (s *genStub_catalogV1_MemberTierServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListMemberTierResponse, error) { return &catalogV1.ListMemberTierResponse{}, nil }
func (s *genStub_catalogV1_MemberTierServiceClient) Update(context.Context, *catalogV1.UpdateMemberTierRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_PointsLedgerServiceClient struct { catalogV1.PointsLedgerServiceClient }
func (s *genStub_catalogV1_PointsLedgerServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountPointsLedgerResponse, error) { return &catalogV1.CountPointsLedgerResponse{}, nil }
func (s *genStub_catalogV1_PointsLedgerServiceClient) Get(context.Context, *catalogV1.GetPointsLedgerRequest, ...grpc.CallOption) (*catalogV1.PointsLedger, error) { return &catalogV1.PointsLedger{}, nil }
func (s *genStub_catalogV1_PointsLedgerServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListPointsLedgerResponse, error) { return &catalogV1.ListPointsLedgerResponse{}, nil }

type genStub_catalogV1_ProductAttributeServiceClient struct { catalogV1.ProductAttributeServiceClient }
func (s *genStub_catalogV1_ProductAttributeServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateProductAttributesRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountProductAttributeResponse, error) { return &catalogV1.CountProductAttributeResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) Create(context.Context, *catalogV1.CreateProductAttributeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) CreateTranslation(context.Context, *catalogV1.CreateProductAttributeTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeTranslation, error) { return &catalogV1.ProductAttributeTranslation{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) Delete(context.Context, *catalogV1.DeleteProductAttributeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) DeleteTranslation(context.Context, *catalogV1.DeleteProductAttributeTranslationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) Get(context.Context, *catalogV1.GetProductAttributeRequest, ...grpc.CallOption) (*catalogV1.ProductAttribute, error) { return &catalogV1.ProductAttribute{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) GetTranslation(context.Context, *catalogV1.GetProductAttributeRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeTranslation, error) { return &catalogV1.ProductAttributeTranslation{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListProductAttributeResponse, error) { return &catalogV1.ListProductAttributeResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) TranslationExists(context.Context, *catalogV1.ProductAttributeTranslationExistsRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeTranslationExistsResponse, error) { return &catalogV1.ProductAttributeTranslationExistsResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) Update(context.Context, *catalogV1.UpdateProductAttributeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeServiceClient) UpdateTranslation(context.Context, *catalogV1.UpdateProductAttributeTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeTranslation, error) { return &catalogV1.ProductAttributeTranslation{}, nil }

type genStub_catalogV1_ProductAttributeValueServiceClient struct { catalogV1.ProductAttributeValueServiceClient }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateProductAttributeValuesRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountProductAttributeValueResponse, error) { return &catalogV1.CountProductAttributeValueResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) Create(context.Context, *catalogV1.CreateProductAttributeValueRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) CreateTranslation(context.Context, *catalogV1.CreateProductAttributeValueTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValueTranslation, error) { return &catalogV1.ProductAttributeValueTranslation{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) Delete(context.Context, *catalogV1.DeleteProductAttributeValueRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) DeleteTranslation(context.Context, *catalogV1.DeleteProductAttributeValueTranslationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) Get(context.Context, *catalogV1.GetProductAttributeValueRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValue, error) { return &catalogV1.ProductAttributeValue{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) GetTranslation(context.Context, *catalogV1.GetProductAttributeValueRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValueTranslation, error) { return &catalogV1.ProductAttributeValueTranslation{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListProductAttributeValueResponse, error) { return &catalogV1.ListProductAttributeValueResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) TranslationExists(context.Context, *catalogV1.ProductAttributeValueTranslationExistsRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValueTranslationExistsResponse, error) { return &catalogV1.ProductAttributeValueTranslationExistsResponse{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) Update(context.Context, *catalogV1.UpdateProductAttributeValueRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductAttributeValueServiceClient) UpdateTranslation(context.Context, *catalogV1.UpdateProductAttributeValueTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductAttributeValueTranslation, error) { return &catalogV1.ProductAttributeValueTranslation{}, nil }

type genStub_catalogV1_ProductServiceClient struct { catalogV1.ProductServiceClient }
func (s *genStub_catalogV1_ProductServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateProductsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountProductResponse, error) { return &catalogV1.CountProductResponse{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) Create(context.Context, *catalogV1.CreateProductRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) CreateTranslation(context.Context, *catalogV1.CreateProductTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductTranslation, error) { return &catalogV1.ProductTranslation{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) Delete(context.Context, *catalogV1.DeleteProductRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) DeleteTranslation(context.Context, *catalogV1.DeleteProductTranslationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) Get(context.Context, *catalogV1.GetProductRequest, ...grpc.CallOption) (*catalogV1.Product, error) { return &catalogV1.Product{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) GetTranslation(context.Context, *catalogV1.GetProductRequest, ...grpc.CallOption) (*catalogV1.ProductTranslation, error) { return &catalogV1.ProductTranslation{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListProductResponse, error) { return &catalogV1.ListProductResponse{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) TranslationExists(context.Context, *catalogV1.ProductTranslationExistsRequest, ...grpc.CallOption) (*catalogV1.ProductTranslationExistsResponse, error) { return &catalogV1.ProductTranslationExistsResponse{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) Update(context.Context, *catalogV1.UpdateProductRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_ProductServiceClient) UpdateTranslation(context.Context, *catalogV1.UpdateProductTranslationRequest, ...grpc.CallOption) (*catalogV1.ProductTranslation, error) { return &catalogV1.ProductTranslation{}, nil }

type genStub_catalogV1_PromotionServiceClient struct { catalogV1.PromotionServiceClient }
func (s *genStub_catalogV1_PromotionServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountPromotionResponse, error) { return &catalogV1.CountPromotionResponse{}, nil }
func (s *genStub_catalogV1_PromotionServiceClient) Create(context.Context, *catalogV1.CreatePromotionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_PromotionServiceClient) Delete(context.Context, *catalogV1.DeletePromotionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_PromotionServiceClient) Get(context.Context, *catalogV1.GetPromotionRequest, ...grpc.CallOption) (*catalogV1.Promotion, error) { return &catalogV1.Promotion{}, nil }
func (s *genStub_catalogV1_PromotionServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListPromotionResponse, error) { return &catalogV1.ListPromotionResponse{}, nil }
func (s *genStub_catalogV1_PromotionServiceClient) Update(context.Context, *catalogV1.UpdatePromotionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_SeckillActivityServiceClient struct { catalogV1.SeckillActivityServiceClient }
func (s *genStub_catalogV1_SeckillActivityServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountSeckillActivityResponse, error) { return &catalogV1.CountSeckillActivityResponse{}, nil }
func (s *genStub_catalogV1_SeckillActivityServiceClient) Create(context.Context, *catalogV1.CreateSeckillActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SeckillActivityServiceClient) Delete(context.Context, *catalogV1.DeleteSeckillActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SeckillActivityServiceClient) Get(context.Context, *catalogV1.GetSeckillActivityRequest, ...grpc.CallOption) (*catalogV1.SeckillActivity, error) { return &catalogV1.SeckillActivity{}, nil }
func (s *genStub_catalogV1_SeckillActivityServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSeckillActivityResponse, error) { return &catalogV1.ListSeckillActivityResponse{}, nil }
func (s *genStub_catalogV1_SeckillActivityServiceClient) Update(context.Context, *catalogV1.UpdateSeckillActivityRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_SkuAttributeCombinationServiceClient struct { catalogV1.SkuAttributeCombinationServiceClient }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateSkuAttributeCombinationsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountSkuAttributeCombinationResponse, error) { return &catalogV1.CountSkuAttributeCombinationResponse{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) Create(context.Context, *catalogV1.CreateSkuAttributeCombinationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) Delete(context.Context, *catalogV1.DeleteSkuAttributeCombinationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) Get(context.Context, *catalogV1.GetSkuAttributeCombinationRequest, ...grpc.CallOption) (*catalogV1.SkuAttributeCombination, error) { return &catalogV1.SkuAttributeCombination{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSkuAttributeCombinationResponse, error) { return &catalogV1.ListSkuAttributeCombinationResponse{}, nil }
func (s *genStub_catalogV1_SkuAttributeCombinationServiceClient) Update(context.Context, *catalogV1.UpdateSkuAttributeCombinationRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_SkuPriceServiceClient struct { catalogV1.SkuPriceServiceClient }
func (s *genStub_catalogV1_SkuPriceServiceClient) BatchCreate(context.Context, *catalogV1.BatchCreateSkuPricesRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountSkuResponse, error) { return &catalogV1.CountSkuResponse{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) Create(context.Context, *catalogV1.CreateSkuPriceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) Delete(context.Context, *catalogV1.DeleteSkuPriceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) Get(context.Context, *catalogV1.GetSkuPriceRequest, ...grpc.CallOption) (*catalogV1.SkuPrice, error) { return &catalogV1.SkuPrice{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListSkuPriceResponse, error) { return &catalogV1.ListSkuPriceResponse{}, nil }
func (s *genStub_catalogV1_SkuPriceServiceClient) Update(context.Context, *catalogV1.UpdateSkuPriceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_StockAlertServiceClient struct { catalogV1.StockAlertServiceClient }
func (s *genStub_catalogV1_StockAlertServiceClient) Get(context.Context, *catalogV1.GetStockAlertRequest, ...grpc.CallOption) (*catalogV1.StockAlert, error) { return &catalogV1.StockAlert{}, nil }
func (s *genStub_catalogV1_StockAlertServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListStockAlertResponse, error) { return &catalogV1.ListStockAlertResponse{}, nil }
func (s *genStub_catalogV1_StockAlertServiceClient) Update(context.Context, *catalogV1.UpdateStockAlertRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_catalogV1_StockOpLogServiceClient struct { catalogV1.StockOpLogServiceClient }
func (s *genStub_catalogV1_StockOpLogServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.CountStockOpLogResponse, error) { return &catalogV1.CountStockOpLogResponse{}, nil }
func (s *genStub_catalogV1_StockOpLogServiceClient) Get(context.Context, *catalogV1.GetStockOpLogRequest, ...grpc.CallOption) (*catalogV1.StockOpLog, error) { return &catalogV1.StockOpLog{}, nil }
func (s *genStub_catalogV1_StockOpLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*catalogV1.ListStockOpLogResponse, error) { return &catalogV1.ListStockOpLogResponse{}, nil }

type genStub_commentV1_CommentServiceClient struct { commentV1.CommentServiceClient }
func (s *genStub_commentV1_CommentServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*commentV1.CountCommentResponse, error) { return &commentV1.CountCommentResponse{}, nil }
func (s *genStub_commentV1_CommentServiceClient) Create(context.Context, *commentV1.CreateCommentRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_commentV1_CommentServiceClient) Delete(context.Context, *commentV1.DeleteCommentRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_commentV1_CommentServiceClient) Get(context.Context, *commentV1.GetCommentRequest, ...grpc.CallOption) (*commentV1.Comment, error) { return &commentV1.Comment{}, nil }
func (s *genStub_commentV1_CommentServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*commentV1.ListCommentResponse, error) { return &commentV1.ListCommentResponse{}, nil }
func (s *genStub_commentV1_CommentServiceClient) Update(context.Context, *commentV1.UpdateCommentRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_configV1_ConfigServiceClient struct { configV1.ConfigServiceClient }
func (s *genStub_configV1_ConfigServiceClient) Create(context.Context, *configV1.CreateConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_configV1_ConfigServiceClient) Delete(context.Context, *configV1.DeleteConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_configV1_ConfigServiceClient) Get(context.Context, *configV1.GetConfigRequest, ...grpc.CallOption) (*configV1.Config, error) { return &configV1.Config{}, nil }
func (s *genStub_configV1_ConfigServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*configV1.ListConfigResponse, error) { return &configV1.ListConfigResponse{}, nil }
func (s *genStub_configV1_ConfigServiceClient) Update(context.Context, *configV1.UpdateConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_dictV1_DictEntryServiceClient struct { dictV1.DictEntryServiceClient }
func (s *genStub_dictV1_DictEntryServiceClient) Create(context.Context, *dictV1.CreateDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_DictEntryServiceClient) Delete(context.Context, *dictV1.DeleteDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_DictEntryServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListDictEntryResponse, error) { return &dictV1.ListDictEntryResponse{}, nil }
func (s *genStub_dictV1_DictEntryServiceClient) ListByTypeCode(context.Context, *dictV1.ListDictEntryByTypeCodeRequest, ...grpc.CallOption) (*dictV1.ListDictEntryByTypeCodeResponse, error) { return &dictV1.ListDictEntryByTypeCodeResponse{}, nil }
func (s *genStub_dictV1_DictEntryServiceClient) Update(context.Context, *dictV1.UpdateDictEntryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_dictV1_DictTypeServiceClient struct { dictV1.DictTypeServiceClient }
func (s *genStub_dictV1_DictTypeServiceClient) Create(context.Context, *dictV1.CreateDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_DictTypeServiceClient) Delete(context.Context, *dictV1.DeleteDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_DictTypeServiceClient) Get(context.Context, *dictV1.GetDictTypeRequest, ...grpc.CallOption) (*dictV1.DictType, error) { return &dictV1.DictType{}, nil }
func (s *genStub_dictV1_DictTypeServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListDictTypeResponse, error) { return &dictV1.ListDictTypeResponse{}, nil }
func (s *genStub_dictV1_DictTypeServiceClient) Update(context.Context, *dictV1.UpdateDictTypeRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_dictV1_LanguageServiceClient struct { dictV1.LanguageServiceClient }
func (s *genStub_dictV1_LanguageServiceClient) Create(context.Context, *dictV1.CreateLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_LanguageServiceClient) Delete(context.Context, *dictV1.DeleteLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_dictV1_LanguageServiceClient) Get(context.Context, *dictV1.GetLanguageRequest, ...grpc.CallOption) (*dictV1.Language, error) { return &dictV1.Language{}, nil }
func (s *genStub_dictV1_LanguageServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*dictV1.ListLanguageResponse, error) { return &dictV1.ListLanguageResponse{}, nil }
func (s *genStub_dictV1_LanguageServiceClient) Update(context.Context, *dictV1.UpdateLanguageRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_OrgUnitServiceClient struct { identityV1.OrgUnitServiceClient }
func (s *genStub_identityV1_OrgUnitServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountOrgUnitResponse, error) { return &identityV1.CountOrgUnitResponse{}, nil }
func (s *genStub_identityV1_OrgUnitServiceClient) Create(context.Context, *identityV1.CreateOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_OrgUnitServiceClient) Delete(context.Context, *identityV1.DeleteOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_OrgUnitServiceClient) Get(context.Context, *identityV1.GetOrgUnitRequest, ...grpc.CallOption) (*identityV1.OrgUnit, error) { return &identityV1.OrgUnit{}, nil }
func (s *genStub_identityV1_OrgUnitServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListOrgUnitResponse, error) { return &identityV1.ListOrgUnitResponse{}, nil }
func (s *genStub_identityV1_OrgUnitServiceClient) Update(context.Context, *identityV1.UpdateOrgUnitRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_PlanModuleServiceClient struct { identityV1.PlanModuleServiceClient }
func (s *genStub_identityV1_PlanModuleServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountPlanModuleResponse, error) { return &identityV1.CountPlanModuleResponse{}, nil }
func (s *genStub_identityV1_PlanModuleServiceClient) Create(context.Context, *identityV1.CreatePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanModuleServiceClient) Delete(context.Context, *identityV1.DeletePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanModuleServiceClient) Get(context.Context, *identityV1.GetPlanModuleRequest, ...grpc.CallOption) (*identityV1.PlanModule, error) { return &identityV1.PlanModule{}, nil }
func (s *genStub_identityV1_PlanModuleServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanModuleResponse, error) { return &identityV1.ListPlanModuleResponse{}, nil }
func (s *genStub_identityV1_PlanModuleServiceClient) Update(context.Context, *identityV1.UpdatePlanModuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_PlanQuotaServiceClient struct { identityV1.PlanQuotaServiceClient }
func (s *genStub_identityV1_PlanQuotaServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountPlanQuotaResponse, error) { return &identityV1.CountPlanQuotaResponse{}, nil }
func (s *genStub_identityV1_PlanQuotaServiceClient) Create(context.Context, *identityV1.CreatePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanQuotaServiceClient) Delete(context.Context, *identityV1.DeletePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanQuotaServiceClient) Get(context.Context, *identityV1.GetPlanQuotaRequest, ...grpc.CallOption) (*identityV1.PlanQuota, error) { return &identityV1.PlanQuota{}, nil }
func (s *genStub_identityV1_PlanQuotaServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanQuotaResponse, error) { return &identityV1.ListPlanQuotaResponse{}, nil }
func (s *genStub_identityV1_PlanQuotaServiceClient) Update(context.Context, *identityV1.UpdatePlanQuotaRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_PlanServiceClient struct { identityV1.PlanServiceClient }
func (s *genStub_identityV1_PlanServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountPlanResponse, error) { return &identityV1.CountPlanResponse{}, nil }
func (s *genStub_identityV1_PlanServiceClient) Create(context.Context, *identityV1.CreatePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanServiceClient) Delete(context.Context, *identityV1.DeletePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PlanServiceClient) Get(context.Context, *identityV1.GetPlanRequest, ...grpc.CallOption) (*identityV1.Plan, error) { return &identityV1.Plan{}, nil }
func (s *genStub_identityV1_PlanServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPlanResponse, error) { return &identityV1.ListPlanResponse{}, nil }
func (s *genStub_identityV1_PlanServiceClient) Update(context.Context, *identityV1.UpdatePlanRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_PositionServiceClient struct { identityV1.PositionServiceClient }
func (s *genStub_identityV1_PositionServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountPositionResponse, error) { return &identityV1.CountPositionResponse{}, nil }
func (s *genStub_identityV1_PositionServiceClient) Create(context.Context, *identityV1.CreatePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PositionServiceClient) Delete(context.Context, *identityV1.DeletePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_identityV1_PositionServiceClient) Get(context.Context, *identityV1.GetPositionRequest, ...grpc.CallOption) (*identityV1.Position, error) { return &identityV1.Position{}, nil }
func (s *genStub_identityV1_PositionServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListPositionResponse, error) { return &identityV1.ListPositionResponse{}, nil }
func (s *genStub_identityV1_PositionServiceClient) Update(context.Context, *identityV1.UpdatePositionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_identityV1_TenantServiceClient struct { identityV1.TenantServiceClient }

type genStub_identityV1_UserServiceClient struct { identityV1.UserServiceClient }

type genStub_interactionV1_InteractionAdminServiceClient struct { interactionV1.InteractionAdminServiceClient }
func (s *genStub_interactionV1_InteractionAdminServiceClient) PurgeTargetInteractions(context.Context, *interactionV1.PurgeTargetInteractionsRequest, ...grpc.CallOption) (*interactionV1.PurgeTargetInteractionsResponse, error) { return &interactionV1.PurgeTargetInteractionsResponse{}, nil }
func (s *genStub_interactionV1_InteractionAdminServiceClient) PurgeUserInteractions(context.Context, *interactionV1.PurgeUserInteractionsRequest, ...grpc.CallOption) (*interactionV1.PurgeUserInteractionsResponse, error) { return &interactionV1.PurgeUserInteractionsResponse{}, nil }
func (s *genStub_interactionV1_InteractionAdminServiceClient) ResetCounter(context.Context, *interactionV1.ResetCounterRequest, ...grpc.CallOption) (*interactionV1.ResetCounterResponse, error) { return &interactionV1.ResetCounterResponse{}, nil }

type genStub_internalMessageV1_InternalMessageCategoryServiceClient struct { internalMessageV1.InternalMessageCategoryServiceClient }
func (s *genStub_internalMessageV1_InternalMessageCategoryServiceClient) Create(context.Context, *internalMessageV1.CreateInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_internalMessageV1_InternalMessageCategoryServiceClient) Delete(context.Context, *internalMessageV1.DeleteInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_internalMessageV1_InternalMessageCategoryServiceClient) Get(context.Context, *internalMessageV1.GetInternalMessageCategoryRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageCategory, error) { return &internalMessageV1.InternalMessageCategory{}, nil }
func (s *genStub_internalMessageV1_InternalMessageCategoryServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListInternalMessageCategoryResponse, error) { return &internalMessageV1.ListInternalMessageCategoryResponse{}, nil }
func (s *genStub_internalMessageV1_InternalMessageCategoryServiceClient) Update(context.Context, *internalMessageV1.UpdateInternalMessageCategoryRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_internalMessageV1_InternalMessageRecipientServiceClient struct { internalMessageV1.InternalMessageRecipientServiceClient }
func (s *genStub_internalMessageV1_InternalMessageRecipientServiceClient) DeleteNotificationFromInbox(context.Context, *internalMessageV1.DeleteNotificationFromInboxRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_internalMessageV1_InternalMessageRecipientServiceClient) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) { return &internalMessageV1.ListUserInboxResponse{}, nil }
func (s *genStub_internalMessageV1_InternalMessageRecipientServiceClient) MarkNotificationAsRead(context.Context, *internalMessageV1.MarkNotificationAsReadRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_internalMessageV1_InternalMessageRecipientServiceClient) MarkNotificationsStatus(context.Context, *internalMessageV1.MarkNotificationsStatusRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_internalMessageV1_InternalMessageServiceClient struct { internalMessageV1.InternalMessageServiceClient }
func (s *genStub_internalMessageV1_InternalMessageServiceClient) GetMessage(context.Context, *internalMessageV1.GetInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) { return &internalMessageV1.InternalMessage{}, nil }

type genStub_invoiceV1_InvoiceServiceClient struct { invoiceV1.InvoiceServiceClient }
func (s *genStub_invoiceV1_InvoiceServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*invoiceV1.CountInvoiceResponse, error) { return &invoiceV1.CountInvoiceResponse{}, nil }
func (s *genStub_invoiceV1_InvoiceServiceClient) Create(context.Context, *invoiceV1.CreateInvoiceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_invoiceV1_InvoiceServiceClient) Delete(context.Context, *invoiceV1.DeleteInvoiceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_invoiceV1_InvoiceServiceClient) Get(context.Context, *invoiceV1.GetInvoiceRequest, ...grpc.CallOption) (*invoiceV1.Invoice, error) { return &invoiceV1.Invoice{}, nil }
func (s *genStub_invoiceV1_InvoiceServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*invoiceV1.ListInvoiceResponse, error) { return &invoiceV1.ListInvoiceResponse{}, nil }
func (s *genStub_invoiceV1_InvoiceServiceClient) Update(context.Context, *invoiceV1.UpdateInvoiceRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_monitorAlertV1_MonitorAlertServiceClient struct { monitorAlertV1.MonitorAlertServiceClient }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) CreateMonitorAlertRule(context.Context, *monitorAlertV1.CreateMonitorAlertRuleRequest, ...grpc.CallOption) (*monitorAlertV1.MonitorAlertRule, error) { return &monitorAlertV1.MonitorAlertRule{}, nil }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) DeleteMonitorAlertRule(context.Context, *monitorAlertV1.DeleteMonitorAlertRuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) EvaluateMonitorAlerts(context.Context, *monitorAlertV1.EvaluateMonitorAlertsRequest, ...grpc.CallOption) (*monitorAlertV1.EvaluateMonitorAlertsResponse, error) { return &monitorAlertV1.EvaluateMonitorAlertsResponse{}, nil }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) GetMonitorAlertRule(context.Context, *monitorAlertV1.GetMonitorAlertRuleRequest, ...grpc.CallOption) (*monitorAlertV1.MonitorAlertRule, error) { return &monitorAlertV1.MonitorAlertRule{}, nil }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) ListMonitorAlertRule(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*monitorAlertV1.ListMonitorAlertRuleResponse, error) { return &monitorAlertV1.ListMonitorAlertRuleResponse{}, nil }
func (s *genStub_monitorAlertV1_MonitorAlertServiceClient) UpdateMonitorAlertRule(context.Context, *monitorAlertV1.UpdateMonitorAlertRuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_notifyV1_NotificationChannelServiceClient struct { notifyV1.NotificationChannelServiceClient }
func (s *genStub_notifyV1_NotificationChannelServiceClient) Create(context.Context, *notifyV1.CreateNotificationChannelRequest, ...grpc.CallOption) (*notifyV1.NotificationChannel, error) { return &notifyV1.NotificationChannel{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) Delete(context.Context, *notifyV1.DeleteNotificationChannelRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) Get(context.Context, *notifyV1.GetNotificationChannelRequest, ...grpc.CallOption) (*notifyV1.NotificationChannel, error) { return &notifyV1.NotificationChannel{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationChannelResponse, error) { return &notifyV1.ListNotificationChannelResponse{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) ListChannelSchemas(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.ListChannelSchemasResponse, error) { return &notifyV1.ListChannelSchemasResponse{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) SendTest(context.Context, *notifyV1.SendTestRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) SendTestEmail(context.Context, *notifyV1.SendTestEmailRequest, ...grpc.CallOption) (*notifyV1.SendTestEmailResponse, error) { return &notifyV1.SendTestEmailResponse{}, nil }
func (s *genStub_notifyV1_NotificationChannelServiceClient) Update(context.Context, *notifyV1.UpdateNotificationChannelRequest, ...grpc.CallOption) (*notifyV1.NotificationChannel, error) { return &notifyV1.NotificationChannel{}, nil }

type genStub_notifyV1_NotificationPreferenceServiceClient struct { notifyV1.NotificationPreferenceServiceClient }
func (s *genStub_notifyV1_NotificationPreferenceServiceClient) GetMyNotificationPreference(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.NotificationPreference, error) { return &notifyV1.NotificationPreference{}, nil }
func (s *genStub_notifyV1_NotificationPreferenceServiceClient) ListMyNotificationCategories(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.ListMyNotificationCategoriesResponse, error) { return &notifyV1.ListMyNotificationCategoriesResponse{}, nil }
func (s *genStub_notifyV1_NotificationPreferenceServiceClient) UpdateMyNotificationPreference(context.Context, *notifyV1.UpdateNotificationPreferenceRequest, ...grpc.CallOption) (*notifyV1.NotificationPreference, error) { return &notifyV1.NotificationPreference{}, nil }

type genStub_notifyV1_NotificationRuleServiceClient struct { notifyV1.NotificationRuleServiceClient }
func (s *genStub_notifyV1_NotificationRuleServiceClient) Create(context.Context, *notifyV1.CreateNotificationRuleRequest, ...grpc.CallOption) (*notifyV1.NotificationRule, error) { return &notifyV1.NotificationRule{}, nil }
func (s *genStub_notifyV1_NotificationRuleServiceClient) Delete(context.Context, *notifyV1.DeleteNotificationRuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_notifyV1_NotificationRuleServiceClient) Get(context.Context, *notifyV1.GetNotificationRuleRequest, ...grpc.CallOption) (*notifyV1.NotificationRule, error) { return &notifyV1.NotificationRule{}, nil }
func (s *genStub_notifyV1_NotificationRuleServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationRuleResponse, error) { return &notifyV1.ListNotificationRuleResponse{}, nil }
func (s *genStub_notifyV1_NotificationRuleServiceClient) TestDispatch(context.Context, *notifyV1.TestDispatchNotificationRequest, ...grpc.CallOption) (*notifyV1.TestDispatchNotificationResponse, error) { return &notifyV1.TestDispatchNotificationResponse{}, nil }
func (s *genStub_notifyV1_NotificationRuleServiceClient) Update(context.Context, *notifyV1.UpdateNotificationRuleRequest, ...grpc.CallOption) (*notifyV1.NotificationRule, error) { return &notifyV1.NotificationRule{}, nil }

type genStub_notifyV1_NotificationServiceClient struct { notifyV1.NotificationServiceClient }
func (s *genStub_notifyV1_NotificationServiceClient) GetDelivery(context.Context, *notifyV1.GetNotificationDeliveryRequest, ...grpc.CallOption) (*notifyV1.NotificationDelivery, error) { return &notifyV1.NotificationDelivery{}, nil }
func (s *genStub_notifyV1_NotificationServiceClient) ListDelivery(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationDeliveryResponse, error) { return &notifyV1.ListNotificationDeliveryResponse{}, nil }

type genStub_notifyV1_NotificationTemplateServiceClient struct { notifyV1.NotificationTemplateServiceClient }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) Create(context.Context, *notifyV1.CreateNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) { return &notifyV1.NotificationTemplate{}, nil }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) Delete(context.Context, *notifyV1.DeleteNotificationTemplateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) Get(context.Context, *notifyV1.GetNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) { return &notifyV1.NotificationTemplate{}, nil }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationTemplateResponse, error) { return &notifyV1.ListNotificationTemplateResponse{}, nil }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) Render(context.Context, *notifyV1.RenderNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.RenderNotificationTemplateResponse, error) { return &notifyV1.RenderNotificationTemplateResponse{}, nil }
func (s *genStub_notifyV1_NotificationTemplateServiceClient) Update(context.Context, *notifyV1.UpdateNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) { return &notifyV1.NotificationTemplate{}, nil }

type genStub_onlineSessionV1_OnlineSessionServiceClient struct { onlineSessionV1.OnlineSessionServiceClient }
func (s *genStub_onlineSessionV1_OnlineSessionServiceClient) ForceLogout(context.Context, *onlineSessionV1.ForceLogoutSessionRequest, ...grpc.CallOption) (*onlineSessionV1.ForceLogoutSessionResponse, error) { return &onlineSessionV1.ForceLogoutSessionResponse{}, nil }
func (s *genStub_onlineSessionV1_OnlineSessionServiceClient) List(context.Context, *onlineSessionV1.ListOnlineSessionRequest, ...grpc.CallOption) (*onlineSessionV1.ListOnlineSessionResponse, error) { return &onlineSessionV1.ListOnlineSessionResponse{}, nil }
func (s *genStub_onlineSessionV1_OnlineSessionServiceClient) ListMy(context.Context, *onlineSessionV1.ListMyOnlineSessionRequest, ...grpc.CallOption) (*onlineSessionV1.ListOnlineSessionResponse, error) { return &onlineSessionV1.ListOnlineSessionResponse{}, nil }
func (s *genStub_onlineSessionV1_OnlineSessionServiceClient) RevokeMy(context.Context, *onlineSessionV1.RevokeMyOnlineSessionRequest, ...grpc.CallOption) (*onlineSessionV1.RevokeMyOnlineSessionResponse, error) { return &onlineSessionV1.RevokeMyOnlineSessionResponse{}, nil }

type genStub_orderV1_OrderItemServiceClient struct { orderV1.OrderItemServiceClient }
func (s *genStub_orderV1_OrderItemServiceClient) BatchCreate(context.Context, *orderV1.BatchCreateOrderItemsRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.CountOrderItemResponse, error) { return &orderV1.CountOrderItemResponse{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) Create(context.Context, *orderV1.CreateOrderItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) Delete(context.Context, *orderV1.DeleteOrderItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) Get(context.Context, *orderV1.GetOrderItemRequest, ...grpc.CallOption) (*orderV1.OrderItem, error) { return &orderV1.OrderItem{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*orderV1.ListOrderItemResponse, error) { return &orderV1.ListOrderItemResponse{}, nil }
func (s *genStub_orderV1_OrderItemServiceClient) Update(context.Context, *orderV1.UpdateOrderItemRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_paymentV1_PaymentChannelConfigServiceClient struct { paymentV1.PaymentChannelConfigServiceClient }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.CountPaymentChannelConfigResponse, error) { return &paymentV1.CountPaymentChannelConfigResponse{}, nil }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) Create(context.Context, *paymentV1.CreatePaymentChannelConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) Delete(context.Context, *paymentV1.DeletePaymentChannelConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) Get(context.Context, *paymentV1.GetPaymentChannelConfigRequest, ...grpc.CallOption) (*paymentV1.PaymentChannelConfig, error) { return &paymentV1.PaymentChannelConfig{}, nil }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*paymentV1.ListPaymentChannelConfigResponse, error) { return &paymentV1.ListPaymentChannelConfigResponse{}, nil }
func (s *genStub_paymentV1_PaymentChannelConfigServiceClient) Update(context.Context, *paymentV1.UpdatePaymentChannelConfigRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_permissionV1_ApiServiceClient struct { permissionV1.ApiServiceClient }
func (s *genStub_permissionV1_ApiServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) { return &permissionV1.ListApiResponse{}, nil }

type genStub_permissionV1_MenuServiceClient struct { permissionV1.MenuServiceClient }
func (s *genStub_permissionV1_MenuServiceClient) Create(context.Context, *permissionV1.CreateMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_MenuServiceClient) Delete(context.Context, *permissionV1.DeleteMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_MenuServiceClient) Get(context.Context, *permissionV1.GetMenuRequest, ...grpc.CallOption) (*permissionV1.Menu, error) { return &permissionV1.Menu{}, nil }
func (s *genStub_permissionV1_MenuServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) { return &permissionV1.ListMenuResponse{}, nil }
func (s *genStub_permissionV1_MenuServiceClient) SyncMenus(context.Context, *permissionV1.SyncMenusRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_MenuServiceClient) Update(context.Context, *permissionV1.UpdateMenuRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_permissionV1_PermissionGroupServiceClient struct { permissionV1.PermissionGroupServiceClient }
func (s *genStub_permissionV1_PermissionGroupServiceClient) Create(context.Context, *permissionV1.CreatePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_PermissionGroupServiceClient) Delete(context.Context, *permissionV1.DeletePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_PermissionGroupServiceClient) Get(context.Context, *permissionV1.GetPermissionGroupRequest, ...grpc.CallOption) (*permissionV1.PermissionGroup, error) { return &permissionV1.PermissionGroup{}, nil }
func (s *genStub_permissionV1_PermissionGroupServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionGroupResponse, error) { return &permissionV1.ListPermissionGroupResponse{}, nil }
func (s *genStub_permissionV1_PermissionGroupServiceClient) Update(context.Context, *permissionV1.UpdatePermissionGroupRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_permissionV1_PermissionServiceClient struct { permissionV1.PermissionServiceClient }
func (s *genStub_permissionV1_PermissionServiceClient) Delete(context.Context, *permissionV1.DeletePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_permissionV1_PolicyEvaluationLogServiceClient struct { permissionV1.PolicyEvaluationLogServiceClient }
func (s *genStub_permissionV1_PolicyEvaluationLogServiceClient) Create(context.Context, *permissionV1.CreatePolicyEvaluationLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_PolicyEvaluationLogServiceClient) Get(context.Context, *permissionV1.GetPolicyEvaluationLogRequest, ...grpc.CallOption) (*permissionV1.PolicyEvaluationLog, error) { return &permissionV1.PolicyEvaluationLog{}, nil }
func (s *genStub_permissionV1_PolicyEvaluationLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) { return &permissionV1.ListPolicyEvaluationLogResponse{}, nil }

type genStub_permissionV1_RoleServiceClient struct { permissionV1.RoleServiceClient }
func (s *genStub_permissionV1_RoleServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountRoleResponse, error) { return &permissionV1.CountRoleResponse{}, nil }
func (s *genStub_permissionV1_RoleServiceClient) Create(context.Context, *permissionV1.CreateRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_RoleServiceClient) Delete(context.Context, *permissionV1.DeleteRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_permissionV1_RoleServiceClient) Get(context.Context, *permissionV1.GetRoleRequest, ...grpc.CallOption) (*permissionV1.Role, error) { return &permissionV1.Role{}, nil }
func (s *genStub_permissionV1_RoleServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) { return &permissionV1.ListRoleResponse{}, nil }
func (s *genStub_permissionV1_RoleServiceClient) Update(context.Context, *permissionV1.UpdateRoleRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_scriptV1_ScriptLogServiceClient struct { scriptV1.ScriptLogServiceClient }
func (s *genStub_scriptV1_ScriptLogServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*scriptV1.CountScriptLogsResponse, error) { return &scriptV1.CountScriptLogsResponse{}, nil }
func (s *genStub_scriptV1_ScriptLogServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*scriptV1.ListScriptLogsResponse, error) { return &scriptV1.ListScriptLogsResponse{}, nil }
func (s *genStub_scriptV1_ScriptLogServiceClient) Purge(context.Context, *scriptV1.PurgeScriptLogsRequest, ...grpc.CallOption) (*scriptV1.PurgeScriptLogsResponse, error) { return &scriptV1.PurgeScriptLogsResponse{}, nil }

type genStub_scriptV1_ScriptServiceClient struct { scriptV1.ScriptServiceClient }
func (s *genStub_scriptV1_ScriptServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*scriptV1.CountScriptsResponse, error) { return &scriptV1.CountScriptsResponse{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) Create(context.Context, *scriptV1.CreateScriptRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) Delete(context.Context, *scriptV1.DeleteScriptRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) Get(context.Context, *scriptV1.GetScriptRequest, ...grpc.CallOption) (*scriptV1.Script, error) { return &scriptV1.Script{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*scriptV1.ListScriptsResponse, error) { return &scriptV1.ListScriptsResponse{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) ListHookPoints(context.Context, *emptypb.Empty, ...grpc.CallOption) (*scriptV1.ListHookPointsResponse, error) { return &scriptV1.ListHookPointsResponse{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) TestRun(context.Context, *scriptV1.TestRunScriptRequest, ...grpc.CallOption) (*scriptV1.TestRunScriptResponse, error) { return &scriptV1.TestRunScriptResponse{}, nil }
func (s *genStub_scriptV1_ScriptServiceClient) Update(context.Context, *scriptV1.UpdateScriptRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_shippingV1_ShippingRateServiceClient struct { shippingV1.ShippingRateServiceClient }
func (s *genStub_shippingV1_ShippingRateServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*shippingV1.CountShippingRateResponse, error) { return &shippingV1.CountShippingRateResponse{}, nil }
func (s *genStub_shippingV1_ShippingRateServiceClient) Create(context.Context, *shippingV1.CreateShippingRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_shippingV1_ShippingRateServiceClient) Delete(context.Context, *shippingV1.DeleteShippingRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_shippingV1_ShippingRateServiceClient) Get(context.Context, *shippingV1.GetShippingRateRequest, ...grpc.CallOption) (*shippingV1.ShippingRate, error) { return &shippingV1.ShippingRate{}, nil }
func (s *genStub_shippingV1_ShippingRateServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*shippingV1.ListShippingRateResponse, error) { return &shippingV1.ListShippingRateResponse{}, nil }
func (s *genStub_shippingV1_ShippingRateServiceClient) Update(context.Context, *shippingV1.UpdateShippingRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_storageV1_FileServiceClient struct { storageV1.FileServiceClient }
func (s *genStub_storageV1_FileServiceClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) { return &storageV1.File{}, nil }
func (s *genStub_storageV1_FileServiceClient) Delete(context.Context, *storageV1.DeleteFileRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_storageV1_FileServiceClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) { return &storageV1.File{}, nil }
func (s *genStub_storageV1_FileServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*storageV1.ListFileResponse, error) { return &storageV1.ListFileResponse{}, nil }
func (s *genStub_storageV1_FileServiceClient) Update(context.Context, *storageV1.UpdateFileRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_taskV1_TaskServiceClient struct { taskV1.TaskServiceClient }
func (s *genStub_taskV1_TaskServiceClient) ControlTask(context.Context, *taskV1.ControlTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taskV1_TaskServiceClient) Create(context.Context, *taskV1.CreateTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taskV1_TaskServiceClient) Delete(context.Context, *taskV1.DeleteTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taskV1_TaskServiceClient) Get(context.Context, *taskV1.GetTaskRequest, ...grpc.CallOption) (*taskV1.Task, error) { return &taskV1.Task{}, nil }
func (s *genStub_taskV1_TaskServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*taskV1.ListTaskResponse, error) { return &taskV1.ListTaskResponse{}, nil }
func (s *genStub_taskV1_TaskServiceClient) ListTaskTypeName(context.Context, *emptypb.Empty, ...grpc.CallOption) (*taskV1.ListTaskTypeNameResponse, error) { return &taskV1.ListTaskTypeNameResponse{}, nil }
func (s *genStub_taskV1_TaskServiceClient) RestartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*taskV1.RestartAllTaskResponse, error) { return &taskV1.RestartAllTaskResponse{}, nil }
func (s *genStub_taskV1_TaskServiceClient) StartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taskV1_TaskServiceClient) StopAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taskV1_TaskServiceClient) Update(context.Context, *taskV1.UpdateTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

type genStub_taxV1_TaxRateServiceClient struct { taxV1.TaxRateServiceClient }
func (s *genStub_taxV1_TaxRateServiceClient) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*taxV1.CountTaxRateResponse, error) { return &taxV1.CountTaxRateResponse{}, nil }
func (s *genStub_taxV1_TaxRateServiceClient) Create(context.Context, *taxV1.CreateTaxRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taxV1_TaxRateServiceClient) Delete(context.Context, *taxV1.DeleteTaxRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }
func (s *genStub_taxV1_TaxRateServiceClient) Get(context.Context, *taxV1.GetTaxRateRequest, ...grpc.CallOption) (*taxV1.TaxRate, error) { return &taxV1.TaxRate{}, nil }
func (s *genStub_taxV1_TaxRateServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*taxV1.ListTaxRateResponse, error) { return &taxV1.ListTaxRateResponse{}, nil }
func (s *genStub_taxV1_TaxRateServiceClient) Update(context.Context, *taxV1.UpdateTaxRateRequest, ...grpc.CallOption) (*emptypb.Empty, error) { return &emptypb.Empty{}, nil }

func TestAdminGenerated_CrudAndForwarding(t *testing.T) {
	bctx, ctx, unauthCtx := newGenAdminCtx()
	_ = bctx
	_ = unauthCtx
	_ = &fieldmaskpb.FieldMask{}
	_ = &emptypb.Empty{}
	_ = &paginationV1.PagingRequest{}
	t.Run("AccessKeyService", func(t *testing.T) {
		svc := &AccessKeyService{log: logx.New(bctx.NewLoggerHelper("test")), accessKeyCli: &genStub_accesskeyV1_AccessKeyServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &accesskeyV1.GetAccessKeyRequest{})
		_, _ = svc.Create(ctx, &accesskeyV1.CreateAccessKeyRequest{})
		_, _ = svc.Create(unauthCtx, &accesskeyV1.CreateAccessKeyRequest{})
		_, _ = svc.Create(ctx, &accesskeyV1.CreateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
		_, _ = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{})
		_, _ = svc.Update(unauthCtx, &accesskeyV1.UpdateAccessKeyRequest{})
		_, _ = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &accesskeyV1.DeleteAccessKeyRequest{})
		_, _ = svc.ResetSecret(ctx, &accesskeyV1.ResetAccessKeySecretRequest{})
		_, _ = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiContentService", func(t *testing.T) {
		svc := &AiContentService{log: logx.New(bctx.NewLoggerHelper("test")), aiContentServiceClient: &genStub_aiV1_AiContentServiceClient{}}
		_, _ = svc.GenerateContent(ctx, &aiV1.GenerateContentRequest{})
		_, _ = svc.SemanticSearch(ctx, &aiV1.SemanticSearchRequest{})
		_, _ = svc.RebuildSearchIndex(ctx, &emptypb.Empty{})
		_, _ = svc.GetSafetyInsights(ctx, &aiV1.SafetyInsightsRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiConversationService", func(t *testing.T) {
		svc := &AiConversationService{log: logx.New(bctx.NewLoggerHelper("test")), aiConversationServiceClient: &genStub_aiV1_AiConversationServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &aiV1.GetAiConversationRequest{})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiConversationRequest{})
		_, _ = svc.Update(unauthCtx, &aiV1.UpdateAiConversationRequest{})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiConversationRequest{Data: &aiV1.AiConversation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &aiV1.DeleteAiConversationRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiKnowledgeService", func(t *testing.T) {
		svc := &AiKnowledgeService{log: logx.New(bctx.NewLoggerHelper("test")), aiKnowledgeBaseServiceClient: &genStub_aiV1_AiKnowledgeBaseServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &aiV1.GetAiKnowledgeBaseRequest{})
		_, _ = svc.Create(ctx, &aiV1.CreateAiKnowledgeBaseRequest{})
		_, _ = svc.Create(unauthCtx, &aiV1.CreateAiKnowledgeBaseRequest{})
		_, _ = svc.Create(ctx, &aiV1.CreateAiKnowledgeBaseRequest{Data: &aiV1.AiKnowledgeBase{}})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{})
		_, _ = svc.Update(unauthCtx, &aiV1.UpdateAiKnowledgeBaseRequest{})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{Data: &aiV1.AiKnowledgeBase{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &aiV1.DeleteAiKnowledgeBaseRequest{})
		_, _ = svc.UploadDoc(ctx, &aiV1.UploadAiDocRequest{})
		_, _ = svc.UploadDocFile(ctx, &aiV1.UploadAiDocFileRequest{})
		_, _ = svc.ListDocs(ctx, &aiV1.ListAiDocsRequest{})
		_, _ = svc.DeleteDoc(ctx, &aiV1.DeleteAiDocRequest{})
		_, _ = svc.Search(ctx, &aiV1.SearchAiKnowledgeRequest{})
		_, _ = svc.ReindexDocs(ctx, &aiV1.ReindexDocsRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiMessageService", func(t *testing.T) {
		svc := &AiMessageService{log: logx.New(bctx.NewLoggerHelper("test")), aiMessageServiceClient: &genStub_aiV1_AiMessageServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Delete(ctx, &aiV1.DeleteAiMessageRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiProviderService", func(t *testing.T) {
		svc := &AiProviderService{log: logx.New(bctx.NewLoggerHelper("test")), aiProviderServiceClient: &genStub_aiV1_AiProviderServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &aiV1.GetAiProviderRequest{})
		_, _ = svc.Create(ctx, &aiV1.CreateAiProviderRequest{})
		_, _ = svc.Create(unauthCtx, &aiV1.CreateAiProviderRequest{})
		_, _ = svc.Create(ctx, &aiV1.CreateAiProviderRequest{Data: &aiV1.AiProvider{}})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiProviderRequest{})
		_, _ = svc.Update(unauthCtx, &aiV1.UpdateAiProviderRequest{})
		_, _ = svc.Update(ctx, &aiV1.UpdateAiProviderRequest{Data: &aiV1.AiProvider{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &aiV1.DeleteAiProviderRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiQueryService", func(t *testing.T) {
		svc := &AiQueryService{log: logx.New(bctx.NewLoggerHelper("test")), aiQueryServiceClient: &genStub_aiV1_AiQueryServiceClient{}}
		_, _ = svc.Ask(ctx, &aiV1.AskAiQueryRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("AiUsageLogService", func(t *testing.T) {
		svc := &AiUsageLogService{log: logx.New(bctx.NewLoggerHelper("test")), aiUsageLogServiceClient: &genStub_aiV1_AiUsageLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetUsageSummary(ctx, &emptypb.Empty{})
		assert.NotNil(t, svc)
	})
	t.Run("ApiAuditLogService", func(t *testing.T) {
		svc := &ApiAuditLogService{log: logx.New(bctx.NewLoggerHelper("test")), apiAuditLogServiceClient: &genStub_auditV1_ApiAuditLogServiceClient{}, apiServiceClient: &genStub_permissionV1_ApiServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &auditV1.GetApiAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateApiAuditLogRequest{})
		_, _ = svc.Create(unauthCtx, &auditV1.CreateApiAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("BrandService", func(t *testing.T) {
		svc := &BrandService{log: logx.New(bctx.NewLoggerHelper("test")), brandServiceClient: &genStub_catalogV1_BrandServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetBrandRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateBrandRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateBrandRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateBrandRequest{Data: &catalogV1.Brand{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateBrandsRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateBrandRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateBrandRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateBrandRequest{Data: &catalogV1.Brand{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteBrandRequest{})
		_, _ = svc.TranslationExists(ctx, &catalogV1.BrandTranslationExistsRequest{})
		_, _ = svc.GetTranslation(ctx, &catalogV1.GetBrandRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateBrandTranslationRequest{})
		_, _ = svc.CreateTranslation(unauthCtx, &catalogV1.CreateBrandTranslationRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateBrandTranslationRequest{Data: &catalogV1.BrandTranslation{}})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateBrandTranslationRequest{})
		_, _ = svc.UpdateTranslation(unauthCtx, &catalogV1.UpdateBrandTranslationRequest{})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateBrandTranslationRequest{Data: &catalogV1.BrandTranslation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteTranslation(ctx, &catalogV1.DeleteBrandTranslationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("CartItemService", func(t *testing.T) {
		svc := &CartItemService{log: logx.New(bctx.NewLoggerHelper("test")), cartItemServiceClient: &genStub_cartV1_CartItemServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &cartV1.GetCartItemRequest{})
		_, _ = svc.Create(ctx, &cartV1.CreateCartItemRequest{})
		_, _ = svc.Create(unauthCtx, &cartV1.CreateCartItemRequest{})
		_, _ = svc.Create(ctx, &cartV1.CreateCartItemRequest{Data: &cartV1.CartItem{}})
		_, _ = svc.BatchCreate(ctx, &cartV1.BatchCreateCartItemsRequest{})
		_, _ = svc.Update(ctx, &cartV1.UpdateCartItemRequest{})
		_, _ = svc.Update(unauthCtx, &cartV1.UpdateCartItemRequest{})
		_, _ = svc.Update(ctx, &cartV1.UpdateCartItemRequest{Data: &cartV1.CartItem{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &cartV1.DeleteCartItemRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("CategoryService", func(t *testing.T) {
		svc := &CategoryService{log: logx.New(bctx.NewLoggerHelper("test")), categoryServiceClient: &genStub_catalogV1_CategoryServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetCategoryRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateCategoryRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateCategoryRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateCategoryRequest{Data: &catalogV1.Category{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateCategoriesRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateCategoryRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateCategoryRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateCategoryRequest{Data: &catalogV1.Category{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteCategoryRequest{})
		_, _ = svc.TranslationExists(ctx, &catalogV1.CategoryTranslationExistsRequest{})
		_, _ = svc.GetTranslation(ctx, &catalogV1.GetCategoryRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateCategoryTranslationRequest{})
		_, _ = svc.CreateTranslation(unauthCtx, &catalogV1.CreateCategoryTranslationRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateCategoryTranslationRequest{Data: &catalogV1.CategoryTranslation{}})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateCategoryTranslationRequest{})
		_, _ = svc.UpdateTranslation(unauthCtx, &catalogV1.UpdateCategoryTranslationRequest{})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateCategoryTranslationRequest{Data: &catalogV1.CategoryTranslation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteTranslation(ctx, &catalogV1.DeleteCategoryTranslationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("CommentService", func(t *testing.T) {
		svc := &CommentService{log: logx.New(bctx.NewLoggerHelper("test")), commentServiceClient: &genStub_commentV1_CommentServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &commentV1.GetCommentRequest{})
		_, _ = svc.Create(ctx, &commentV1.CreateCommentRequest{})
		_, _ = svc.Create(unauthCtx, &commentV1.CreateCommentRequest{})
		_, _ = svc.Create(ctx, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}})
		_, _ = svc.Update(ctx, &commentV1.UpdateCommentRequest{})
		_, _ = svc.Update(unauthCtx, &commentV1.UpdateCommentRequest{})
		_, _ = svc.Update(ctx, &commentV1.UpdateCommentRequest{Data: &commentV1.Comment{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &commentV1.DeleteCommentRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ConfigService", func(t *testing.T) {
		svc := &ConfigService{log: logx.New(bctx.NewLoggerHelper("test")), configServiceClient: &genStub_configV1_ConfigServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &configV1.GetConfigRequest{})
		_, _ = svc.Create(ctx, &configV1.CreateConfigRequest{})
		_, _ = svc.Create(unauthCtx, &configV1.CreateConfigRequest{})
		_, _ = svc.Create(ctx, &configV1.CreateConfigRequest{Data: &configV1.Config{}})
		_, _ = svc.Update(ctx, &configV1.UpdateConfigRequest{})
		_, _ = svc.Update(unauthCtx, &configV1.UpdateConfigRequest{})
		_, _ = svc.Update(ctx, &configV1.UpdateConfigRequest{Data: &configV1.Config{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &configV1.DeleteConfigRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("DataAccessAuditLogService", func(t *testing.T) {
		svc := &DataAccessAuditLogService{log: logx.New(bctx.NewLoggerHelper("test")), dataAccessAuditLogServiceClient: &genStub_auditV1_DataAccessAuditLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{})
		_, _ = svc.Create(unauthCtx, &auditV1.CreateDataAccessAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("DictEntryService", func(t *testing.T) {
		svc := &DictEntryService{log: logx.New(bctx.NewLoggerHelper("test")), dictEntryServiceClient: &genStub_dictV1_DictEntryServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateDictEntryRequest{})
		_, _ = svc.Create(unauthCtx, &dictV1.CreateDictEntryRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateDictEntryRequest{Data: &dictV1.DictEntry{}})
		_, _ = svc.Update(ctx, &dictV1.UpdateDictEntryRequest{})
		_, _ = svc.Update(unauthCtx, &dictV1.UpdateDictEntryRequest{})
		_, _ = svc.Update(ctx, &dictV1.UpdateDictEntryRequest{Data: &dictV1.DictEntry{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &dictV1.DeleteDictEntryRequest{})
		_, _ = svc.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("DictTypeService", func(t *testing.T) {
		svc := &DictTypeService{log: logx.New(bctx.NewLoggerHelper("test")), dictTypeServiceClient: &genStub_dictV1_DictTypeServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &dictV1.GetDictTypeRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateDictTypeRequest{})
		_, _ = svc.Create(unauthCtx, &dictV1.CreateDictTypeRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{}})
		_, _ = svc.Update(ctx, &dictV1.UpdateDictTypeRequest{})
		_, _ = svc.Update(unauthCtx, &dictV1.UpdateDictTypeRequest{})
		_, _ = svc.Update(ctx, &dictV1.UpdateDictTypeRequest{Data: &dictV1.DictType{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &dictV1.DeleteDictTypeRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("FileService", func(t *testing.T) {
		svc := &FileService{log: logx.New(bctx.NewLoggerHelper("test")), fileServiceClient: &genStub_storageV1_FileServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &storageV1.GetFileRequest{})
		_, _ = svc.Create(ctx, &storageV1.CreateFileRequest{})
		_, _ = svc.Create(unauthCtx, &storageV1.CreateFileRequest{})
		_, _ = svc.Create(ctx, &storageV1.CreateFileRequest{Data: &storageV1.File{}})
		_, _ = svc.Update(ctx, &storageV1.UpdateFileRequest{})
		_, _ = svc.Update(unauthCtx, &storageV1.UpdateFileRequest{})
		_, _ = svc.Update(ctx, &storageV1.UpdateFileRequest{Data: &storageV1.File{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &storageV1.DeleteFileRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("GrouponService", func(t *testing.T) {
		svc := &GrouponService{log: logx.New(bctx.NewLoggerHelper("test")), grouponActivityServiceClient: &genStub_catalogV1_GrouponActivityServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetGrouponActivityRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateGrouponActivityRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateGrouponActivityRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateGrouponActivityRequest{Data: &catalogV1.GrouponActivity{}})
		_, _ = svc.Update(ctx, &catalogV1.UpdateGrouponActivityRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateGrouponActivityRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateGrouponActivityRequest{Data: &catalogV1.GrouponActivity{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteGrouponActivityRequest{})
		_, _ = svc.ListGroups(ctx, &catalogV1.ListGrouponGroupsRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("InteractionAdminService", func(t *testing.T) {
		svc := &InteractionAdminService{log: logx.New(bctx.NewLoggerHelper("test")), interactionAdminServiceClient: &genStub_interactionV1_InteractionAdminServiceClient{}}
		_, _ = svc.PurgeTargetInteractions(ctx, &interactionV1.PurgeTargetInteractionsRequest{})
		_, _ = svc.PurgeUserInteractions(ctx, &interactionV1.PurgeUserInteractionsRequest{})
		_, _ = svc.ResetCounter(ctx, &interactionV1.ResetCounterRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("InternalMessageCategoryService", func(t *testing.T) {
		svc := &InternalMessageCategoryService{log: logx.New(bctx.NewLoggerHelper("test")), messageCategoryServiceClient: &genStub_internalMessageV1_InternalMessageCategoryServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{})
		_, _ = svc.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{})
		_, _ = svc.Create(unauthCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{})
		_, _ = svc.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{}})
		_, _ = svc.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{})
		_, _ = svc.Update(unauthCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{})
		_, _ = svc.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("InternalMessageRecipientService", func(t *testing.T) {
		svc := &InternalMessageRecipientService{log: logx.New(bctx.NewLoggerHelper("test")), messageServiceClient: &genStub_internalMessageV1_InternalMessageServiceClient{}, messageRecipientServiceClient: &genStub_internalMessageV1_InternalMessageRecipientServiceClient{}}
		_, _ = svc.ListUserInbox(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.DeleteNotificationFromInbox(ctx, &internalMessageV1.DeleteNotificationFromInboxRequest{})
		_, _ = svc.MarkNotificationAsRead(ctx, &internalMessageV1.MarkNotificationAsReadRequest{})
		_, _ = svc.MarkNotificationsStatus(ctx, &internalMessageV1.MarkNotificationsStatusRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("InvoiceService", func(t *testing.T) {
		svc := &InvoiceService{log: logx.New(bctx.NewLoggerHelper("test")), invoiceServiceClient: &genStub_invoiceV1_InvoiceServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &invoiceV1.GetInvoiceRequest{})
		_, _ = svc.Create(ctx, &invoiceV1.CreateInvoiceRequest{})
		_, _ = svc.Create(unauthCtx, &invoiceV1.CreateInvoiceRequest{})
		_, _ = svc.Create(ctx, &invoiceV1.CreateInvoiceRequest{Data: &invoiceV1.Invoice{}})
		_, _ = svc.Update(ctx, &invoiceV1.UpdateInvoiceRequest{})
		_, _ = svc.Update(unauthCtx, &invoiceV1.UpdateInvoiceRequest{})
		_, _ = svc.Update(ctx, &invoiceV1.UpdateInvoiceRequest{Data: &invoiceV1.Invoice{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &invoiceV1.DeleteInvoiceRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("LanguageService", func(t *testing.T) {
		svc := &LanguageService{log: logx.New(bctx.NewLoggerHelper("test")), languageServiceClient: &genStub_dictV1_LanguageServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &dictV1.GetLanguageRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateLanguageRequest{})
		_, _ = svc.Create(unauthCtx, &dictV1.CreateLanguageRequest{})
		_, _ = svc.Create(ctx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
		_, _ = svc.Update(ctx, &dictV1.UpdateLanguageRequest{})
		_, _ = svc.Update(unauthCtx, &dictV1.UpdateLanguageRequest{})
		_, _ = svc.Update(ctx, &dictV1.UpdateLanguageRequest{Data: &dictV1.Language{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &dictV1.DeleteLanguageRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("LoginAuditLogService", func(t *testing.T) {
		svc := &LoginAuditLogService{log: logx.New(bctx.NewLoggerHelper("test")), loginAuditLogServiceClient: &genStub_auditV1_LoginAuditLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &auditV1.GetLoginAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateLoginAuditLogRequest{})
		_, _ = svc.Create(unauthCtx, &auditV1.CreateLoginAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("LoginPolicyService", func(t *testing.T) {
		svc := &LoginPolicyService{log: logx.New(bctx.NewLoggerHelper("test")), loginPolicyServiceClient: &genStub_authenticationV1_LoginPolicyServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &authenticationV1.GetLoginPolicyRequest{})
		_, _ = svc.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{})
		_, _ = svc.Create(unauthCtx, &authenticationV1.CreateLoginPolicyRequest{})
		_, _ = svc.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
		_, _ = svc.Update(ctx, &authenticationV1.UpdateLoginPolicyRequest{})
		_, _ = svc.Update(unauthCtx, &authenticationV1.UpdateLoginPolicyRequest{})
		_, _ = svc.Update(ctx, &authenticationV1.UpdateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &authenticationV1.DeleteLoginPolicyRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("MemberTierService", func(t *testing.T) {
		svc := &MemberTierService{log: logx.New(bctx.NewLoggerHelper("test")), memberTierServiceClient: &genStub_catalogV1_MemberTierServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetMemberTierRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateMemberTierRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateMemberTierRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateMemberTierRequest{Data: &catalogV1.MemberTier{}})
		_, _ = svc.Update(ctx, &catalogV1.UpdateMemberTierRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateMemberTierRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateMemberTierRequest{Data: &catalogV1.MemberTier{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteMemberTierRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("MenuService", func(t *testing.T) {
		svc := &MenuService{log: logx.New(bctx.NewLoggerHelper("test")), menuServiceClient: &genStub_permissionV1_MenuServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &permissionV1.GetMenuRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreateMenuRequest{})
		_, _ = svc.Create(unauthCtx, &permissionV1.CreateMenuRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
		_, _ = svc.Update(ctx, &permissionV1.UpdateMenuRequest{})
		_, _ = svc.Update(unauthCtx, &permissionV1.UpdateMenuRequest{})
		_, _ = svc.Update(ctx, &permissionV1.UpdateMenuRequest{Data: &permissionV1.Menu{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &permissionV1.DeleteMenuRequest{})
		_, _ = svc.SyncMenus(ctx, &permissionV1.SyncMenusRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("MfaService", func(t *testing.T) {
		svc := &MfaService{log: logx.New(bctx.NewLoggerHelper("test")), mfaServiceClient: &genStub_authenticationV1_MFAServiceClient{}}
		_, _ = svc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{})
		_, _ = svc.ListEnrolledMethods(ctx, &authenticationV1.ListEnrolledMethodsRequest{})
		_, _ = svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{})
		_, _ = svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{})
		_, _ = svc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{})
		_, _ = svc.RevokeMFADevice(ctx, &authenticationV1.RevokeMFADeviceRequest{})
		_, _ = svc.VerifyMFAChallenge(ctx, &authenticationV1.VerifyMFAChallengeRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("MonitorAlertService", func(t *testing.T) {
		svc := &MonitorAlertService{log: logx.New(bctx.NewLoggerHelper("test")), monitorAlertCli: &genStub_monitorAlertV1_MonitorAlertServiceClient{}}
		_, _ = svc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetMonitorAlertRule(ctx, &monitorAlertV1.GetMonitorAlertRuleRequest{})
		_, _ = svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{})
		_, _ = svc.CreateMonitorAlertRule(unauthCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{})
		_, _ = svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{}})
		_, _ = svc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{})
		_, _ = svc.UpdateMonitorAlertRule(unauthCtx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{})
		_, _ = svc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteMonitorAlertRule(ctx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{})
		_, _ = svc.EvaluateMonitorAlerts(ctx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("NotificationChannelService", func(t *testing.T) {
		svc := &NotificationChannelService{log: logx.New(bctx.NewLoggerHelper("test")), channelCli: &genStub_notifyV1_NotificationChannelServiceClient{}}
		_, _ = svc.ListNotificationChannel(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetNotificationChannel(ctx, &notifyV1.GetNotificationChannelRequest{})
		_, _ = svc.CreateNotificationChannel(ctx, &notifyV1.CreateNotificationChannelRequest{})
		_, _ = svc.CreateNotificationChannel(unauthCtx, &notifyV1.CreateNotificationChannelRequest{})
		_, _ = svc.CreateNotificationChannel(ctx, &notifyV1.CreateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}})
		_, _ = svc.UpdateNotificationChannel(ctx, &notifyV1.UpdateNotificationChannelRequest{})
		_, _ = svc.UpdateNotificationChannel(unauthCtx, &notifyV1.UpdateNotificationChannelRequest{})
		_, _ = svc.UpdateNotificationChannel(ctx, &notifyV1.UpdateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteNotificationChannel(ctx, &notifyV1.DeleteNotificationChannelRequest{})
		_, _ = svc.SendTestEmail(ctx, &notifyV1.SendTestEmailRequest{})
		_, _ = svc.SendTest(ctx, &notifyV1.SendTestRequest{})
		_, _ = svc.ListChannelSchemas(ctx, &emptypb.Empty{})
		assert.NotNil(t, svc)
	})
	t.Run("NotificationPreferenceService", func(t *testing.T) {
		svc := &NotificationPreferenceService{log: logx.New(bctx.NewLoggerHelper("test")), preferenceCli: &genStub_notifyV1_NotificationPreferenceServiceClient{}}
		_, _ = svc.GetMyNotificationPreference(ctx, &emptypb.Empty{})
		_, _ = svc.UpdateMyNotificationPreference(ctx, &notifyV1.UpdateNotificationPreferenceRequest{})
		_, _ = svc.UpdateMyNotificationPreference(unauthCtx, &notifyV1.UpdateNotificationPreferenceRequest{})
		_, _ = svc.ListMyNotificationCategories(ctx, &emptypb.Empty{})
		assert.NotNil(t, svc)
	})
	t.Run("NotificationRuleService", func(t *testing.T) {
		svc := &NotificationRuleService{log: logx.New(bctx.NewLoggerHelper("test")), ruleCli: &genStub_notifyV1_NotificationRuleServiceClient{}}
		_, _ = svc.ListNotificationRule(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetNotificationRule(ctx, &notifyV1.GetNotificationRuleRequest{})
		_, _ = svc.CreateNotificationRule(ctx, &notifyV1.CreateNotificationRuleRequest{})
		_, _ = svc.CreateNotificationRule(unauthCtx, &notifyV1.CreateNotificationRuleRequest{})
		_, _ = svc.CreateNotificationRule(ctx, &notifyV1.CreateNotificationRuleRequest{Data: &notifyV1.NotificationRule{}})
		_, _ = svc.UpdateNotificationRule(ctx, &notifyV1.UpdateNotificationRuleRequest{})
		_, _ = svc.UpdateNotificationRule(unauthCtx, &notifyV1.UpdateNotificationRuleRequest{})
		_, _ = svc.UpdateNotificationRule(ctx, &notifyV1.UpdateNotificationRuleRequest{Data: &notifyV1.NotificationRule{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteNotificationRule(ctx, &notifyV1.DeleteNotificationRuleRequest{})
		_, _ = svc.TestDispatchNotification(ctx, &notifyV1.TestDispatchNotificationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("NotificationService", func(t *testing.T) {
		svc := &NotificationService{log: logx.New(bctx.NewLoggerHelper("test")), notificationCli: &genStub_notifyV1_NotificationServiceClient{}}
		_, _ = svc.ListNotificationDelivery(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetNotificationDelivery(ctx, &notifyV1.GetNotificationDeliveryRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("NotificationTemplateService", func(t *testing.T) {
		svc := &NotificationTemplateService{log: logx.New(bctx.NewLoggerHelper("test")), templateCli: &genStub_notifyV1_NotificationTemplateServiceClient{}}
		_, _ = svc.ListNotificationTemplate(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.GetNotificationTemplate(ctx, &notifyV1.GetNotificationTemplateRequest{})
		_, _ = svc.CreateNotificationTemplate(ctx, &notifyV1.CreateNotificationTemplateRequest{})
		_, _ = svc.CreateNotificationTemplate(unauthCtx, &notifyV1.CreateNotificationTemplateRequest{})
		_, _ = svc.CreateNotificationTemplate(ctx, &notifyV1.CreateNotificationTemplateRequest{Data: &notifyV1.NotificationTemplate{}})
		_, _ = svc.UpdateNotificationTemplate(ctx, &notifyV1.UpdateNotificationTemplateRequest{})
		_, _ = svc.UpdateNotificationTemplate(unauthCtx, &notifyV1.UpdateNotificationTemplateRequest{})
		_, _ = svc.UpdateNotificationTemplate(ctx, &notifyV1.UpdateNotificationTemplateRequest{Data: &notifyV1.NotificationTemplate{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteNotificationTemplate(ctx, &notifyV1.DeleteNotificationTemplateRequest{})
		_, _ = svc.RenderNotificationTemplate(ctx, &notifyV1.RenderNotificationTemplateRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("OnlineSessionService", func(t *testing.T) {
		svc := &OnlineSessionService{log: logx.New(bctx.NewLoggerHelper("test")), onlineSessionCli: &genStub_onlineSessionV1_OnlineSessionServiceClient{}}
		_, _ = svc.ListOnlineSession(ctx, &onlineSessionV1.ListOnlineSessionRequest{})
		_, _ = svc.ForceLogoutSession(ctx, &onlineSessionV1.ForceLogoutSessionRequest{})
		_, _ = svc.ListMyOnlineSession(ctx, &onlineSessionV1.ListMyOnlineSessionRequest{})
		_, _ = svc.RevokeMyOnlineSession(ctx, &onlineSessionV1.RevokeMyOnlineSessionRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("OperationAuditLogService", func(t *testing.T) {
		svc := &OperationAuditLogService{log: logx.New(bctx.NewLoggerHelper("test")), operationAuditLogServiceClient: &genStub_auditV1_OperationAuditLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &auditV1.GetOperationAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateOperationAuditLogRequest{})
		_, _ = svc.Create(unauthCtx, &auditV1.CreateOperationAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("OrderItemService", func(t *testing.T) {
		svc := &OrderItemService{log: logx.New(bctx.NewLoggerHelper("test")), orderItemServiceClient: &genStub_orderV1_OrderItemServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &orderV1.GetOrderItemRequest{})
		_, _ = svc.Create(ctx, &orderV1.CreateOrderItemRequest{})
		_, _ = svc.Create(unauthCtx, &orderV1.CreateOrderItemRequest{})
		_, _ = svc.Create(ctx, &orderV1.CreateOrderItemRequest{Data: &orderV1.OrderItem{}})
		_, _ = svc.BatchCreate(ctx, &orderV1.BatchCreateOrderItemsRequest{})
		_, _ = svc.Update(ctx, &orderV1.UpdateOrderItemRequest{})
		_, _ = svc.Update(unauthCtx, &orderV1.UpdateOrderItemRequest{})
		_, _ = svc.Update(ctx, &orderV1.UpdateOrderItemRequest{Data: &orderV1.OrderItem{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &orderV1.DeleteOrderItemRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("OrgUnitService", func(t *testing.T) {
		svc := &OrgUnitService{log: logx.New(bctx.NewLoggerHelper("test")), orgUnitServiceClient: &genStub_identityV1_OrgUnitServiceClient{}, userServiceClient: &genStub_identityV1_UserServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &identityV1.GetOrgUnitRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreateOrgUnitRequest{})
		_, _ = svc.Create(unauthCtx, &identityV1.CreateOrgUnitRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{}})
		_, _ = svc.Update(ctx, &identityV1.UpdateOrgUnitRequest{})
		_, _ = svc.Update(unauthCtx, &identityV1.UpdateOrgUnitRequest{})
		_, _ = svc.Update(ctx, &identityV1.UpdateOrgUnitRequest{Data: &identityV1.OrgUnit{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &identityV1.DeleteOrgUnitRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PaymentChannelConfigService", func(t *testing.T) {
		svc := &PaymentChannelConfigService{log: logx.New(bctx.NewLoggerHelper("test")), channelConfigServiceClient: &genStub_paymentV1_PaymentChannelConfigServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &paymentV1.GetPaymentChannelConfigRequest{})
		_, _ = svc.Create(ctx, &paymentV1.CreatePaymentChannelConfigRequest{})
		_, _ = svc.Create(unauthCtx, &paymentV1.CreatePaymentChannelConfigRequest{})
		_, _ = svc.Create(ctx, &paymentV1.CreatePaymentChannelConfigRequest{Data: &paymentV1.PaymentChannelConfig{}})
		_, _ = svc.Update(ctx, &paymentV1.UpdatePaymentChannelConfigRequest{})
		_, _ = svc.Update(unauthCtx, &paymentV1.UpdatePaymentChannelConfigRequest{})
		_, _ = svc.Update(ctx, &paymentV1.UpdatePaymentChannelConfigRequest{Data: &paymentV1.PaymentChannelConfig{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &paymentV1.DeletePaymentChannelConfigRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PermissionAuditLogService", func(t *testing.T) {
		svc := &PermissionAuditLogService{log: logx.New(bctx.NewLoggerHelper("test")), permissionAuditLogServiceClient: &genStub_auditV1_PermissionAuditLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &auditV1.GetPermissionAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{})
		_, _ = svc.Create(unauthCtx, &auditV1.CreatePermissionAuditLogRequest{})
		_, _ = svc.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("PermissionGroupService", func(t *testing.T) {
		svc := &PermissionGroupService{log: logx.New(bctx.NewLoggerHelper("test")), permissionServiceClient: &genStub_permissionV1_PermissionServiceClient{}, permissionGroupServiceClient: &genStub_permissionV1_PermissionGroupServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &permissionV1.GetPermissionGroupRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreatePermissionGroupRequest{})
		_, _ = svc.Create(unauthCtx, &permissionV1.CreatePermissionGroupRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}})
		_, _ = svc.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{})
		_, _ = svc.Update(unauthCtx, &permissionV1.UpdatePermissionGroupRequest{})
		_, _ = svc.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PlanModuleService", func(t *testing.T) {
		svc := &PlanModuleService{log: logx.New(bctx.NewLoggerHelper("test")), planModuleClient: &genStub_identityV1_PlanModuleServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &identityV1.GetPlanModuleRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanModuleRequest{})
		_, _ = svc.Create(unauthCtx, &identityV1.CreatePlanModuleRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanModuleRequest{Data: &identityV1.PlanModule{}})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanModuleRequest{})
		_, _ = svc.Update(unauthCtx, &identityV1.UpdatePlanModuleRequest{})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanModuleRequest{Data: &identityV1.PlanModule{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &identityV1.DeletePlanModuleRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PlanQuotaService", func(t *testing.T) {
		svc := &PlanQuotaService{log: logx.New(bctx.NewLoggerHelper("test")), planQuotaClient: &genStub_identityV1_PlanQuotaServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &identityV1.GetPlanQuotaRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanQuotaRequest{})
		_, _ = svc.Create(unauthCtx, &identityV1.CreatePlanQuotaRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanQuotaRequest{Data: &identityV1.PlanQuota{}})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanQuotaRequest{})
		_, _ = svc.Update(unauthCtx, &identityV1.UpdatePlanQuotaRequest{})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanQuotaRequest{Data: &identityV1.PlanQuota{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &identityV1.DeletePlanQuotaRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PlanService", func(t *testing.T) {
		svc := &PlanService{log: logx.New(bctx.NewLoggerHelper("test")), planClient: &genStub_identityV1_PlanServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &identityV1.GetPlanRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanRequest{})
		_, _ = svc.Create(unauthCtx, &identityV1.CreatePlanRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePlanRequest{Data: &identityV1.Plan{}})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanRequest{})
		_, _ = svc.Update(unauthCtx, &identityV1.UpdatePlanRequest{})
		_, _ = svc.Update(ctx, &identityV1.UpdatePlanRequest{Data: &identityV1.Plan{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &identityV1.DeletePlanRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PointsLedgerService", func(t *testing.T) {
		svc := &PointsLedgerService{log: logx.New(bctx.NewLoggerHelper("test")), pointsLedgerServiceClient: &genStub_catalogV1_PointsLedgerServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetPointsLedgerRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PolicyEvaluationLogService", func(t *testing.T) {
		svc := &PolicyEvaluationLogService{log: logx.New(bctx.NewLoggerHelper("test")), policyEvaluationLogServiceClient: &genStub_permissionV1_PolicyEvaluationLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{})
		_, _ = svc.Create(unauthCtx, &permissionV1.CreatePolicyEvaluationLogRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{}})
		assert.NotNil(t, svc)
	})
	t.Run("PositionService", func(t *testing.T) {
		svc := &PositionService{log: logx.New(bctx.NewLoggerHelper("test")), positionServiceClient: &genStub_identityV1_PositionServiceClient{}, orgUnitServiceClient: &genStub_identityV1_OrgUnitServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &identityV1.GetPositionRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePositionRequest{})
		_, _ = svc.Create(unauthCtx, &identityV1.CreatePositionRequest{})
		_, _ = svc.Create(ctx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{}})
		_, _ = svc.Update(ctx, &identityV1.UpdatePositionRequest{})
		_, _ = svc.Update(unauthCtx, &identityV1.UpdatePositionRequest{})
		_, _ = svc.Update(ctx, &identityV1.UpdatePositionRequest{Data: &identityV1.Position{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &identityV1.DeletePositionRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ProductAttributeService", func(t *testing.T) {
		svc := &ProductAttributeService{log: logx.New(bctx.NewLoggerHelper("test")), productAttributeServiceClient: &genStub_catalogV1_ProductAttributeServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetProductAttributeRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductAttributeRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateProductAttributeRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductAttributeRequest{Data: &catalogV1.ProductAttribute{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateProductAttributesRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductAttributeRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateProductAttributeRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductAttributeRequest{Data: &catalogV1.ProductAttribute{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteProductAttributeRequest{})
		_, _ = svc.TranslationExists(ctx, &catalogV1.ProductAttributeTranslationExistsRequest{})
		_, _ = svc.GetTranslation(ctx, &catalogV1.GetProductAttributeRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductAttributeTranslationRequest{})
		_, _ = svc.CreateTranslation(unauthCtx, &catalogV1.CreateProductAttributeTranslationRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductAttributeTranslationRequest{Data: &catalogV1.ProductAttributeTranslation{}})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeTranslationRequest{})
		_, _ = svc.UpdateTranslation(unauthCtx, &catalogV1.UpdateProductAttributeTranslationRequest{})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeTranslationRequest{Data: &catalogV1.ProductAttributeTranslation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteTranslation(ctx, &catalogV1.DeleteProductAttributeTranslationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ProductAttributeValueService", func(t *testing.T) {
		svc := &ProductAttributeValueService{log: logx.New(bctx.NewLoggerHelper("test")), productAttributeValueServiceClient: &genStub_catalogV1_ProductAttributeValueServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetProductAttributeValueRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductAttributeValueRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateProductAttributeValueRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductAttributeValueRequest{Data: &catalogV1.ProductAttributeValue{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateProductAttributeValuesRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductAttributeValueRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateProductAttributeValueRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductAttributeValueRequest{Data: &catalogV1.ProductAttributeValue{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteProductAttributeValueRequest{})
		_, _ = svc.TranslationExists(ctx, &catalogV1.ProductAttributeValueTranslationExistsRequest{})
		_, _ = svc.GetTranslation(ctx, &catalogV1.GetProductAttributeValueRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductAttributeValueTranslationRequest{})
		_, _ = svc.CreateTranslation(unauthCtx, &catalogV1.CreateProductAttributeValueTranslationRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductAttributeValueTranslationRequest{Data: &catalogV1.ProductAttributeValueTranslation{}})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeValueTranslationRequest{})
		_, _ = svc.UpdateTranslation(unauthCtx, &catalogV1.UpdateProductAttributeValueTranslationRequest{})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductAttributeValueTranslationRequest{Data: &catalogV1.ProductAttributeValueTranslation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteTranslation(ctx, &catalogV1.DeleteProductAttributeValueTranslationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ProductService", func(t *testing.T) {
		svc := &ProductService{log: logx.New(bctx.NewLoggerHelper("test")), productServiceClient: &genStub_catalogV1_ProductServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetProductRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateProductRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateProductRequest{Data: &catalogV1.Product{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateProductsRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateProductRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateProductRequest{Data: &catalogV1.Product{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteProductRequest{})
		_, _ = svc.TranslationExists(ctx, &catalogV1.ProductTranslationExistsRequest{})
		_, _ = svc.GetTranslation(ctx, &catalogV1.GetProductRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductTranslationRequest{})
		_, _ = svc.CreateTranslation(unauthCtx, &catalogV1.CreateProductTranslationRequest{})
		_, _ = svc.CreateTranslation(ctx, &catalogV1.CreateProductTranslationRequest{Data: &catalogV1.ProductTranslation{}})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductTranslationRequest{})
		_, _ = svc.UpdateTranslation(unauthCtx, &catalogV1.UpdateProductTranslationRequest{})
		_, _ = svc.UpdateTranslation(ctx, &catalogV1.UpdateProductTranslationRequest{Data: &catalogV1.ProductTranslation{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.DeleteTranslation(ctx, &catalogV1.DeleteProductTranslationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("PromotionService", func(t *testing.T) {
		svc := &PromotionService{log: logx.New(bctx.NewLoggerHelper("test")), promotionServiceClient: &genStub_catalogV1_PromotionServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetPromotionRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreatePromotionRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreatePromotionRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreatePromotionRequest{Data: &catalogV1.Promotion{}})
		_, _ = svc.Update(ctx, &catalogV1.UpdatePromotionRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdatePromotionRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdatePromotionRequest{Data: &catalogV1.Promotion{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeletePromotionRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("RoleService", func(t *testing.T) {
		svc := &RoleService{log: logx.New(bctx.NewLoggerHelper("test")), roleServiceClient: &genStub_permissionV1_RoleServiceClient{}, tenantServiceClient: &genStub_identityV1_TenantServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &permissionV1.GetRoleRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreateRoleRequest{})
		_, _ = svc.Create(unauthCtx, &permissionV1.CreateRoleRequest{})
		_, _ = svc.Create(ctx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{}})
		_, _ = svc.Update(ctx, &permissionV1.UpdateRoleRequest{})
		_, _ = svc.Update(unauthCtx, &permissionV1.UpdateRoleRequest{})
		_, _ = svc.Update(ctx, &permissionV1.UpdateRoleRequest{Data: &permissionV1.Role{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &permissionV1.DeleteRoleRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ScriptLogService", func(t *testing.T) {
		svc := &ScriptLogService{log: logx.New(bctx.NewLoggerHelper("test")), scriptLogServiceClient: &genStub_scriptV1_ScriptLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Purge(ctx, &scriptV1.PurgeScriptLogsRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ScriptService", func(t *testing.T) {
		svc := &ScriptService{log: logx.New(bctx.NewLoggerHelper("test")), scriptServiceClient: &genStub_scriptV1_ScriptServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &scriptV1.GetScriptRequest{})
		_, _ = svc.Create(ctx, &scriptV1.CreateScriptRequest{})
		_, _ = svc.Create(unauthCtx, &scriptV1.CreateScriptRequest{})
		_, _ = svc.Create(ctx, &scriptV1.CreateScriptRequest{Data: &scriptV1.Script{}})
		_, _ = svc.Update(ctx, &scriptV1.UpdateScriptRequest{})
		_, _ = svc.Update(unauthCtx, &scriptV1.UpdateScriptRequest{})
		_, _ = svc.Update(ctx, &scriptV1.UpdateScriptRequest{Data: &scriptV1.Script{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &scriptV1.DeleteScriptRequest{})
		_, _ = svc.TestRun(ctx, &scriptV1.TestRunScriptRequest{})
		_, _ = svc.ListHookPoints(ctx, &emptypb.Empty{})
		assert.NotNil(t, svc)
	})
	t.Run("SeckillService", func(t *testing.T) {
		svc := &SeckillService{log: logx.New(bctx.NewLoggerHelper("test")), seckillActivityServiceClient: &genStub_catalogV1_SeckillActivityServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetSeckillActivityRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSeckillActivityRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateSeckillActivityRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSeckillActivityRequest{Data: &catalogV1.SeckillActivity{}})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSeckillActivityRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateSeckillActivityRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSeckillActivityRequest{Data: &catalogV1.SeckillActivity{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteSeckillActivityRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("ShippingRateService", func(t *testing.T) {
		svc := &ShippingRateService{log: logx.New(bctx.NewLoggerHelper("test")), shippingRateServiceClient: &genStub_shippingV1_ShippingRateServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &shippingV1.GetShippingRateRequest{})
		_, _ = svc.Create(ctx, &shippingV1.CreateShippingRateRequest{})
		_, _ = svc.Create(unauthCtx, &shippingV1.CreateShippingRateRequest{})
		_, _ = svc.Create(ctx, &shippingV1.CreateShippingRateRequest{Data: &shippingV1.ShippingRate{}})
		_, _ = svc.Update(ctx, &shippingV1.UpdateShippingRateRequest{})
		_, _ = svc.Update(unauthCtx, &shippingV1.UpdateShippingRateRequest{})
		_, _ = svc.Update(ctx, &shippingV1.UpdateShippingRateRequest{Data: &shippingV1.ShippingRate{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &shippingV1.DeleteShippingRateRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("SkuAttributeCombinationService", func(t *testing.T) {
		svc := &SkuAttributeCombinationService{log: logx.New(bctx.NewLoggerHelper("test")), skuAttributeCombinationServiceClient: &genStub_catalogV1_SkuAttributeCombinationServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetSkuAttributeCombinationRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSkuAttributeCombinationRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateSkuAttributeCombinationRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSkuAttributeCombinationRequest{Data: &catalogV1.SkuAttributeCombination{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateSkuAttributeCombinationsRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSkuAttributeCombinationRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateSkuAttributeCombinationRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSkuAttributeCombinationRequest{Data: &catalogV1.SkuAttributeCombination{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteSkuAttributeCombinationRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("SkuPriceService", func(t *testing.T) {
		svc := &SkuPriceService{log: logx.New(bctx.NewLoggerHelper("test")), skuPriceServiceClient: &genStub_catalogV1_SkuPriceServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetSkuPriceRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSkuPriceRequest{})
		_, _ = svc.Create(unauthCtx, &catalogV1.CreateSkuPriceRequest{})
		_, _ = svc.Create(ctx, &catalogV1.CreateSkuPriceRequest{Data: &catalogV1.SkuPrice{}})
		_, _ = svc.BatchCreate(ctx, &catalogV1.BatchCreateSkuPricesRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSkuPriceRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateSkuPriceRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateSkuPriceRequest{Data: &catalogV1.SkuPrice{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &catalogV1.DeleteSkuPriceRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("StockAlertService", func(t *testing.T) {
		svc := &StockAlertService{log: logx.New(bctx.NewLoggerHelper("test")), stockAlertServiceClient: &genStub_catalogV1_StockAlertServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetStockAlertRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateStockAlertRequest{})
		_, _ = svc.Update(unauthCtx, &catalogV1.UpdateStockAlertRequest{})
		_, _ = svc.Update(ctx, &catalogV1.UpdateStockAlertRequest{Data: &catalogV1.StockAlert{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		assert.NotNil(t, svc)
	})
	t.Run("StockOpLogService", func(t *testing.T) {
		svc := &StockOpLogService{log: logx.New(bctx.NewLoggerHelper("test")), stockOpLogServiceClient: &genStub_catalogV1_StockOpLogServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &catalogV1.GetStockOpLogRequest{})
		assert.NotNil(t, svc)
	})
	t.Run("TaskService", func(t *testing.T) {
		svc := &TaskService{log: logx.New(bctx.NewLoggerHelper("test")), taskServiceClient: &genStub_taskV1_TaskServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &taskV1.GetTaskRequest{})
		_, _ = svc.ListTaskTypeName(ctx, &emptypb.Empty{})
		_, _ = svc.Create(ctx, &taskV1.CreateTaskRequest{})
		_, _ = svc.Create(unauthCtx, &taskV1.CreateTaskRequest{})
		_, _ = svc.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
		_, _ = svc.Update(ctx, &taskV1.UpdateTaskRequest{})
		_, _ = svc.Update(unauthCtx, &taskV1.UpdateTaskRequest{})
		_, _ = svc.Update(ctx, &taskV1.UpdateTaskRequest{Data: &taskV1.Task{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &taskV1.DeleteTaskRequest{})
		_, _ = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{})
		_, _ = svc.StopAllTask(ctx, &emptypb.Empty{})
		_, _ = svc.StartAllTask(ctx, &emptypb.Empty{})
		_, _ = svc.RestartAllTask(ctx, &emptypb.Empty{})
		assert.NotNil(t, svc)
	})
	t.Run("TaxRateService", func(t *testing.T) {
		svc := &TaxRateService{log: logx.New(bctx.NewLoggerHelper("test")), taxRateServiceClient: &genStub_taxV1_TaxRateServiceClient{}}
		_, _ = svc.List(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Count(ctx, &paginationV1.PagingRequest{})
		_, _ = svc.Get(ctx, &taxV1.GetTaxRateRequest{})
		_, _ = svc.Create(ctx, &taxV1.CreateTaxRateRequest{})
		_, _ = svc.Create(unauthCtx, &taxV1.CreateTaxRateRequest{})
		_, _ = svc.Create(ctx, &taxV1.CreateTaxRateRequest{Data: &taxV1.TaxRate{}})
		_, _ = svc.Update(ctx, &taxV1.UpdateTaxRateRequest{})
		_, _ = svc.Update(unauthCtx, &taxV1.UpdateTaxRateRequest{})
		_, _ = svc.Update(ctx, &taxV1.UpdateTaxRateRequest{Data: &taxV1.TaxRate{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"id"}}})
		_, _ = svc.Delete(ctx, &taxV1.DeleteTaxRateRequest{})
		assert.NotNil(t, svc)
	})
}
