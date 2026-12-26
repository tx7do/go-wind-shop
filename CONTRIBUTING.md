# 贡献指南

感谢关注 GoWind Shop（风行商城）！提交 PR 前请花两分钟读完本页。

## 行为准则

参与本项目即代表你同意遵守[行为准则](./.github/CODE_OF_CONDUCT.md)。请在讨论、Issue 与 PR 中保持友善与专业。

## 开发环境

环境要求与部署模式（依赖模式 / 完整模式）见 [README「快速开始」](./README.md#快速开始)（Go 版本以 `backend/go.mod` 为准）。日常开发最常用的命令：

```bash
./backend/scripts/docker/libs_only.sh                  # 只启动中间件（推荐开发用）；Windows 用 .ps1，环境脚本选型见 README
cd backend/app/<admin|app|core>/service && make run    # 起单个服务（三选一）
cd frontend/admin && pnpm install && pnpm dev          # 店铺管理后台（只能用 pnpm）
cd frontend/app && pnpm install && pnpm dev            # 店铺前台
```

## 提交前自检

1. **先读仓内的开发指南**，它们是评审依据：后端见 [backend/AGENTS.md](./backend/AGENTS.md)（三服务架构、分层规约、错误处理、「新增业务模块 Checklist」），店铺管理后台见 [frontend/admin/AGENTS.md](./frontend/admin/AGENTS.md)（编码规范、「新建 CRUD 模块清单」、常见陷阱、构建命令），店铺前台见 [frontend/app/AGENTS.md](./frontend/app/AGENTS.md)（关键约定、新增业务模块 Checklist、新增语言）。
2. **不要手改生成产物**。改了 `.proto` 或 ent schema 后重新生成，并连同产物一并提交：

   ```bash
   cd backend
   make api        # proto → Go
   make openapi    # OpenAPI 文档
   make ts         # OpenAPI → 前端 TypeScript 客户端
   make ent        # ent schema → ORM
   ```

3. **本地验证**。本仓目前没有 CI，合并前以你的本地结果为准：

   ```bash
   cd backend && go vet ./... && make test && make lint              # 后端（lint 需已安装 golangci-lint）
   cd frontend/admin && pnpm type-check && pnpm lint                 # 店铺管理后台；lint 会自动修复格式，提交前看一眼 diff
   ```

4. **多租户与交易安全**：业务数据的读写必须带租户过滤；订单与结算金额以服务端为准，支付回调必须验签；营销规则（秒杀限购、拼团成团、积分倍率）的改动要带测试；不引入硬编码的密钥 / 凭据，catch 到的错误不要静默吞掉。
5. **文档**：README 是三语（`README.md` / `README.en-US.md` / `README.ja-JP.md`），改了功能或命令请三份同步；对使用者可见的变更在 [CHANGELOG.md](./CHANGELOG.md) 的 Unreleased 下加一条。

## 提交规范

采用 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)：`<type>(<scope>): <subject>`，常用 type 有 `feat` / `fix` / `docs` / `refactor` / `perf` / `test` / `build` / `ci` / `chore`；`scope` 可选，对应受影响的服务（`admin` / `app` / `core`）。标题中英文均可，结尾不加句号。

## 提交 Pull Request

1. 基于最新的 `main` 创建特性分支（如 `feat/your-feature`），不要直接在 `main` 上开发
2. 标题遵循提交规范；描述里写清动机、改动内容与自测方式
3. 涉及数据库迁移、配置项或接口契约变更的，在描述里单独列出
4. 一个 PR 只解决一个问题，便于评审与回退

## 报告问题

提 Issue 请附：版本（tag 或 commit hash）、环境（操作系统、Go / Node / pnpm 版本）、最小复现步骤、期望与实际行为。**安全漏洞请按 [SECURITY.md](./SECURITY.md) 私下上报，勿开公开 Issue。**
