package data

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"go-wind-shop/pkg/logx"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	protojson "google.golang.org/protobuf/encoding/protojson"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"

	"go-wind-shop/app/core/service/internal/data/ent"
	"go-wind-shop/app/core/service/internal/data/ent/menu"
	"go-wind-shop/app/core/service/internal/data/ent/predicate"

	permissionV1 "go-wind-shop/api/gen/go/permission/service/v1"
)

type MenuRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *logx.Helper

	mapper          *mapper.CopierMapper[permissionV1.Menu, ent.Menu]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Menu_Status, menu.Status]
	typeConverter   *mapper.EnumTypeConverter[permissionV1.Menu_Type, menu.Type]

	repository *entCrud.Repository[
		ent.MenuQuery, ent.MenuSelect,
		ent.MenuCreate, ent.MenuCreateBulk,
		ent.MenuUpdate, ent.MenuUpdateOne,
		ent.MenuDelete,
		predicate.Menu,
		permissionV1.Menu, ent.Menu,
	]
}

func NewMenuRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *MenuRepo {
	repo := &MenuRepo{
		log:             logx.New(ctx.NewLoggerHelper("menu/repo/core-service")),
		entClient:       entClient,
		mapper:          mapper.NewCopierMapper[permissionV1.Menu, ent.Menu](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Menu_Status, menu.Status](permissionV1.Menu_Status_name, permissionV1.Menu_Status_value),
		typeConverter:   mapper.NewEnumTypeConverter[permissionV1.Menu_Type, menu.Type](permissionV1.Menu_Type_name, permissionV1.Menu_Type_value),
	}

	repo.init()

	return repo
}

func (r *MenuRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.MenuQuery, ent.MenuSelect,
		ent.MenuCreate, ent.MenuCreateBulk,
		ent.MenuUpdate, ent.MenuUpdateOne,
		ent.MenuDelete,
		predicate.Menu,
		permissionV1.Menu, ent.Menu,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

func (r *MenuRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Menu.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *MenuRepo) buildMenuTree(items []*permissionV1.Menu, parentId int64) []*permissionV1.Menu {
	var tree []*permissionV1.Menu
	for _, item := range items {
		if item.GetParentId() == parentId {
			// 递归查找子节点
			children := r.buildMenuTree(items, item.GetId())
			item.Children = children
			tree = append(tree, item)
		}
	}
	return tree
}

func (r *MenuRepo) List(ctx context.Context, req *paginationV1.PagingRequest, treeTravel bool) (*permissionV1.ListMenuResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if err != nil {
		r.log.Errorf("parse list param error [%s]", err.Error())
		return nil, permissionV1.ErrorBadRequest("invalid query parameter")
	}

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf("query menu list failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query menu list failed")
	}

	// 转换所有实体为 DTO
	dtos := make([]*permissionV1.Menu, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	// 构建树形结构
	if treeTravel {
		dtos = pagination.BuildTree(
			dtos,
			func(node *permissionV1.Menu) *int64 { return node.Id },
			func(node *permissionV1.Menu) *int64 { return node.ParentId },
			func(node *permissionV1.Menu) *[]*permissionV1.Menu { return &node.Children },
		)
	}

	count, err := r.Count(ctx, whereSelectors)
	if err != nil {
		return nil, err
	}

	return &permissionV1.ListMenuResponse{
		Total: int64(count),
		Items: dtos,
	}, nil
}

func (r *MenuRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Menu.Query().
		Where(menu.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *MenuRepo) Get(ctx context.Context, req *permissionV1.GetMenuRequest) (*permissionV1.Menu, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetMenuRequest_Id:
		whereCond = append(whereCond, menu.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *MenuRepo) Create(ctx context.Context, req *permissionV1.CreateMenuRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Create().
		SetNillableParentID(req.Data.ParentId).
		SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
		SetNillablePath(req.Data.Path).
		SetNillableRedirect(req.Data.Redirect).
		SetNillableAlias(req.Data.Alias).
		SetNillableName(req.Data.Name).
		SetNillableComponent(req.Data.Component).
		SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Meta != nil {
		builder.SetMeta(req.Data.Meta)
	}

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	if err := builder.Exec(ctx); err != nil {
		r.log.Errorf("insert menu failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("insert menu failed")
	}

	return nil
}

func (r *MenuRepo) Update(ctx context.Context, req *permissionV1.UpdateMenuRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &permissionV1.CreateMenuRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	var metaPaths []string
	if req.UpdateMask != nil {
		for _, v := range req.UpdateMask.GetPaths() {
			if strings.HasPrefix(v, "meta.") {
				metaPaths = append(metaPaths, strings.SplitAfter(v, "meta.")[1])
			}
		}
	}

	builder := r.entClient.Client().Menu.Update()
	err := r.repository.UpdateX(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *permissionV1.Menu) {
			builder.
				SetNillableParentID(req.Data.ParentId).
				SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
				SetNillablePath(req.Data.Path).
				SetNillableRedirect(req.Data.Redirect).
				SetNillableAlias(req.Data.Alias).
				SetNillableName(req.Data.Name).
				SetNillableComponent(req.Data.Component).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableUpdatedBy(req.Data.UpdatedBy).
				SetUpdatedAt(time.Now())

			if req.Data.Meta != nil {
				r.updateMetaField(builder, req.Data.Meta, metaPaths)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(menu.FieldID, req.GetId()))
		},
	)

	return err
}

// allowedMenuMetaFields 允许通过 update_mask 局部更新的 MenuMeta jsonb 键白名单，
// 防止客户端通过恶意 update_mask 注入任意 JSON 键或 SQL 片段（同步上游 ddb5fa1a+8e362383）。
var allowedMenuMetaFields = map[string]struct{}{
	"activeIcon": {}, "activePath": {}, "affixTab": {}, "affixTabOrder": {},
	"authority": {}, "badge": {}, "badgeType": {}, "badgeVariants": {},
	"hideChildrenInMenu": {}, "hideInBreadcrumb": {}, "hideInMenu": {}, "hideInTab": {},
	"icon": {}, "iframeSrc": {}, "ignoreAccess": {}, "keepAlive": {},
	"link": {}, "loaded": {}, "maxNumOfOpenTab": {}, "menuVisibleWithForbidden": {},
	"openInNewWindow": {}, "order": {}, "title": {},
}

func (r *MenuRepo) updateMetaField(builder *ent.MenuUpdate, meta *permissionV1.MenuMeta, metaPaths []string) {
	if meta == nil || len(metaPaths) == 0 {
		return
	}

	// 仅保留白名单内的合法键；构造 JSON patch 对象并通过参数化占位符更新，
	// 杜绝 fmt.Sprintf 拼 SQL 表达式导致的注入风险。
	patch := make(map[string]any, len(metaPaths))
	rawJSON, err := json.Marshal(meta)
	if err != nil {
		r.log.Errorf("marshal menu meta failed: %v", err)
		return
	}
	var metaMap map[string]any
	if err = json.Unmarshal(rawJSON, &metaMap); err != nil {
		r.log.Errorf("unmarshal menu meta failed: %v", err)
		return
	}
	for _, rawPath := range metaPaths {
		key := strings.TrimSpace(rawPath)
		if _, ok := allowedMenuMetaFields[key]; !ok {
			continue
		}
		if val, exists := metaMap[key]; exists {
			patch[key] = val
		} else {
			// 掩码选中但值为空时显式写 null，清空旧值
			patch[key] = nil
		}
	}
	if len(patch) == 0 {
		return
	}
	patchBytes, err := json.Marshal(patch)
	if err != nil {
		r.log.Errorf("marshal menu meta patch failed: %v", err)
		return
	}
	builder.Modify(func(u *sql.UpdateBuilder) {
		u.Set(menu.FieldMeta, sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString(fmt.Sprintf(`COALESCE("%s", '{}'::jsonb) || `, menu.FieldMeta))
			b.Arg(string(patchBytes))
			b.WriteString("::jsonb")
		}))
	})
}

func (r *MenuRepo) Delete(ctx context.Context, req *permissionV1.DeleteMenuRequest) error {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	childrenIds, err := entCrud.QueryAllChildrenIds64(ctx, r.entClient, "sys_menus", req.GetId())
	if err != nil {
		r.log.Errorf("query child menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("query child menus failed")
	}
	childrenIds = append(childrenIds, req.GetId())

	//r.log.Info("menu childrenIds to delete: ", childrenIds)

	var ids []any
	for _, id := range childrenIds {
		ids = append(ids, id)
	}

	builder := r.entClient.Client().Menu.Delete()

	_, err = r.repository.Delete(ctx, builder, func(s *sql.Selector) {
		s.Where(sql.In(menu.FieldID, ids...))
	})
	if err != nil {
		r.log.Errorf("delete menu failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete menu failed")
	}

	return nil
}

// SyncMenus 事务化菜单同步，两种模式：
//   - REPLACE（缺省，兼容旧客户端）：清空现有菜单后按传入树重建，菜单 ID 全部变化，角色-菜单授权失效；
//   - MERGE：按全路径匹配，已存在则原位更新（保留 ID 与角色授权），缺失才新增；数据库多出的菜单保留不动。
//     更新不触碰 status：管理端手工停用的菜单不会被同步重新启用。
//
// 整个同步在单个事务内执行，任一步失败整体回滚，不会把菜单表留在半空状态。
func (r *MenuRepo) SyncMenus(ctx context.Context, items []*permissionV1.Menu, mode permissionV1.SyncMenusRequest_Mode, operatorId int64) (count int, err error) {
	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = permissionV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	client := tx.Client()

	if mode == permissionV1.SyncMenusRequest_MERGE {
		existing, mapErr := r.buildMenuFullPathMap(ctx, client)
		if mapErr != nil {
			return 0, mapErr
		}
		return r.syncMergeTree(ctx, client, items, nil, "", existing, operatorId)
	}

	if _, err = client.Menu.Delete().Exec(ctx); err != nil {
		r.log.Errorf("truncate menus failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("truncate menus failed")
	}
	return r.syncInsertTree(ctx, client, items, nil, operatorId)
}

// syncInsertTree 递归插入菜单树：先插父节点拿 ID，再递归子节点（REPLACE 模式）
func (r *MenuRepo) syncInsertTree(ctx context.Context, client *ent.Client, items []*permissionV1.Menu, parentID *int64, operatorId int64) (int, error) {
	count := 0
	for _, m := range items {
		if m == nil {
			continue
		}

		dto := deepCloneMenu(m)
		dto.Children = nil
		dto.Id = nil
		if parentID != nil && *parentID > 0 {
			dto.ParentId = parentID
		} else {
			dto.ParentId = nil
		}
		dto.CreatedBy = trans.Ptr(operatorId)
		dto.UpdatedBy = nil

		created, err := r.createMenuReturn(ctx, client, dto)
		if err != nil {
			return count, err
		}
		count++

		if len(m.Children) > 0 {
			childCount, err := r.syncInsertTree(ctx, client, m.Children, created.Id, operatorId)
			if err != nil {
				return count, err
			}
			count += childCount
		}
	}
	return count, nil
}

// syncMergeTree 增量合并：按全路径匹配，已存在则原位更新（保 ID、不动 status），缺失才新增
func (r *MenuRepo) syncMergeTree(
	ctx context.Context,
	client *ent.Client,
	items []*permissionV1.Menu,
	parentID *int64,
	parentFullPath string,
	existing map[string]*ent.Menu,
	operatorId int64,
) (int, error) {
	count := 0
	for _, m := range items {
		if m == nil {
			continue
		}

		fullPath := joinMenuFullPath(parentFullPath, m.GetPath())
		if fullPath == "" {
			continue
		}

		exist := existing[fullPath]
		var rowID int64
		if exist != nil {
			builder := client.Menu.Update().
				Where(menu.IDEQ(exist.ID)).
				SetNillableType(r.typeConverter.ToEntity(m.Type)).
				SetNillablePath(m.Path).
				SetNillableRedirect(m.Redirect).
				SetNillableComponent(m.Component).
				SetNillableUpdatedBy(trans.Ptr(operatorId)).
				SetUpdatedAt(time.Now())
			if parentID != nil && *parentID > 0 {
				builder.SetParentID(*parentID)
			} else {
				builder.ClearParentID()
			}
			if m.Meta != nil {
				builder.SetMeta(m.Meta)
			}
			if err := builder.Exec(ctx); err != nil {
				r.log.Errorf("merge update menu failed, path: %s, err: %s", fullPath, err.Error())
				return count, permissionV1.ErrorInternalServerError("merge update menu failed")
			}
			rowID = exist.ID
		} else {
			dto := deepCloneMenu(m)
			dto.Children = nil
			dto.Id = nil
			if parentID != nil && *parentID > 0 {
				dto.ParentId = parentID
			} else {
				dto.ParentId = nil
			}
			dto.CreatedBy = trans.Ptr(operatorId)
			dto.UpdatedBy = nil

			created, err := r.createMenuReturn(ctx, client, dto)
			if err != nil {
				return count, err
			}
			rowID = created.GetId()
		}
		count++

		if len(m.Children) > 0 {
			childCount, err := r.syncMergeTree(ctx, client, m.Children, &rowID, fullPath, existing, operatorId)
			if err != nil {
				return count, err
			}
			count += childCount
		}
	}
	return count, nil
}

// joinMenuFullPath 计算菜单全路径：子节点相对路径拼在父全路径后，绝对路径子节点按绝对处理
func joinMenuFullPath(parentFullPath, path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return parentFullPath
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	if parentFullPath == "" || parentFullPath == "/" {
		return "/" + path
	}
	return strings.TrimRight(parentFullPath, "/") + "/" + path
}

// buildMenuFullPathMap 加载现有菜单并建立 全路径 → 实体 映射（MERGE 匹配用）
func (r *MenuRepo) buildMenuFullPathMap(ctx context.Context, client *ent.Client) (map[string]*ent.Menu, error) {
	rows, err := client.Menu.Query().All(ctx)
	if err != nil {
		r.log.Errorf("query existing menus failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query existing menus failed")
	}

	childrenOf := make(map[int64][]*ent.Menu, len(rows))
	var roots []*ent.Menu
	for _, row := range rows {
		if row.ParentID == nil || *row.ParentID == 0 {
			roots = append(roots, row)
		} else {
			childrenOf[*row.ParentID] = append(childrenOf[*row.ParentID], row)
		}
	}

	existing := make(map[string]*ent.Menu, len(rows))
	visited := make(map[int64]bool, len(rows))
	var walk func(rows []*ent.Menu, parentFullPath string)
	walk = func(rows []*ent.Menu, parentFullPath string) {
		for _, row := range rows {
			if visited[row.ID] {
				continue // 脏数据成环防护
			}
			visited[row.ID] = true
			fullPath := joinMenuFullPath(parentFullPath, derefString(row.Path))
			existing[fullPath] = row
			walk(childrenOf[row.ID], fullPath)
		}
	}
	walk(roots, "")

	return existing, nil
}

func (r *MenuRepo) createMenuReturn(ctx context.Context, client *ent.Client, data *permissionV1.Menu) (*permissionV1.Menu, error) {
	entity, err := r.newMenuCreate(client, data).Save(ctx)
	if err != nil {
		r.log.Errorf("insert menu failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("insert menu failed")
	}

	return r.mapper.ToDTO(entity), nil
}

func (r *MenuRepo) newMenuCreate(client *ent.Client, data *permissionV1.Menu) *ent.MenuCreate {
	builder := client.Menu.Create().
		SetNillableType(r.typeConverter.ToEntity(data.Type)).
		SetNillablePath(data.Path).
		SetNillableRedirect(data.Redirect).
		SetNillableAlias(data.Alias).
		SetNillableName(data.Name).
		SetNillableComponent(data.Component).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	// parent_id=0 表示挂根节点；proto optional 会把显式 0 当作"已设置"，
	// SetParentID(0) 指向不存在的行触发自引用外键违约，必须按无父级处理。
	if data.ParentId != nil && *data.ParentId > 0 {
		builder.SetParentID(*data.ParentId)
	}

	if data.Meta != nil {
		builder.SetMeta(data.Meta)
	}

	if data.Id != nil {
		builder.SetID(data.GetId())
	}

	return builder
}

// deepCloneMenu protojson 往返深拷贝（proto.Clone 等价，避免引 proto 依赖）。
func deepCloneMenu(m *permissionV1.Menu) *permissionV1.Menu {
	b, _ := protojson.Marshal(m)
	out := &permissionV1.Menu{}
	_ = protojson.Unmarshal(b, out)
	return out
}
