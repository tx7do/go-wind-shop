<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Shop" />

# GoWind Shop

**Production-ready multi-language, multi-currency e-commerce engine for cross-border commerce — Protobuf-first Go backend + Vue 3 admin + Nuxt storefront**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vuedotjs)](https://vuejs.org/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://www.docker.com/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-shop?style=flat-square)](https://github.com/tx7do/go-wind-shop/commits/main)
[![codecov](https://codecov.io/gh/tx7do/go-wind-shop/graph/badge.svg)](https://codecov.io/gh/tx7do/go-wind-shop)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

**English** | [中文](./README.zh-CN.md) | [日本語](./README.ja-JP.md)

</div>

---

## Introduction

GoWind Shop is an enterprise-grade multi-language e-commerce platform built for cross-border scenarios. It adopts an API-first, front-end/back-end separated architecture, providing native multi-language content distribution, multi-currency product display, and a single settlement currency. The backend is built on [golang](https://go.dev/) + the [go-kratos](https://go-kratos.dev/) microservice framework with a Protobuf-first (contract-driven) workflow; the admin frontend is built with [Vue.js 3](https://vuejs.org/) + [TypeScript](https://www.typescriptlang.org/), and the storefront with [Nuxt](https://nuxt.com/) + Vue 3.

## Highlights

- **14 Languages & RTL Ready**: built-in language packs mirrored across the admin console (`frontend/admin`), storefront (`frontend/app`), and backend seed data (`zh-CN`, `en-US`, `zh-TW`, `ja-JP`, `ko-KR`, `es-ES`, `fr-FR`, `ar-SA`, `de-DE`, `pt-BR`, `ru-RU`, `vi-VN`, `th-TH`, `id-ID`); RTL layout foundation (`dir="rtl"` sync, logical shell CSS, LTR-only isolation for code/editors/URLs) switches automatically for `ar-SA`.
- **Contract-driven (Protobuf-first)**: interfaces, data models, and error codes use proto as the single source of truth, auto-generating Go / TypeScript / OpenAPI.
- **Three-service BFF architecture**: `admin` / `app` thin gateways plus a `core` implementation, decoupling business logic from the transport layer.
- **Full-stack code generation**: Ent schema → ORM, one-click CRUD scaffolding.
- **Storefront rewrite**: 20 pages rebuilt on a unified design system with light/dark themes and a mobile sticky navigation.
- **Production-ready**: JWT authentication, Casbin / OPA authorization, SSE push, Asynq async tasks, OpenTelemetry tracing, Swagger docs, one-click Docker deployment.

---

## System Architecture

GoWind Shop uses a three-service BFF architecture: `admin` and `app` are thin gateways that only perform parameter validation and gRPC forwarding; `core` is the core implementation, where all data access is centralized.

```
HTTP/REST request
  └─ admin-service  (admin gateway BFF, REST:10600 / SSE:10601 / gRPC)
       └─ gRPC → core-service  (core business + data persistence)

app-service (storefront gateway BFF, REST:10700) ──gRPC──→ core-service
core-service (gRPC, business implementation and data access)
```

| Service | Role | DB Access |
|------|------|:---:|
| `app/admin/service` | Admin gateway BFF (receives REST, forwards gRPC to core) | ❌ |
| `app/app/service` | Storefront gateway BFF | ❌ |
| `app/core/service` | Core business implementation (persistence, real logic) | ✅ |

---

## Tech Stack

<table>
<tr><th>Layer</th><th>Technology</th></tr>
<tr><td><strong>Backend framework</strong></td><td><code>Golang</code> · <code>go-kratos v2</code> · <code>Protobuf / Buf</code></td></tr>
<tr><td><strong>ORM</strong></td><td><code>entgo.io/ent</code> · <code>PostgreSQL</code> · <code>MySQL</code></td></tr>
<tr><td><strong>Middleware</strong></td><td><code>Redis</code> · <code>SeaweedFS</code> (S3-compatible object storage — the replacement after MinIO Community went unmaintained; the container service name stays minio) · <code>ElasticSearch / OpenSearch</code> · <code>etcd</code> (service discovery)</td></tr>
<tr><td><strong>Authentication & Authorization</strong></td><td><code>kratos-authn</code> (JWT HS256) · <code>kratos-authz</code> (Casbin / OPA)</td></tr>
<tr><td><strong>Real-time communication</strong></td><td><code>SSE</code> (server push) · <code>Asynq</code> (async tasks)</td></tr>
<tr><td><strong>Distributed</strong></td><td><code>OpenTelemetry + Jaeger</code> (tracing) · <code>DTM</code> (distributed transactions)</td></tr>
<tr><td><strong>Admin frontend</strong></td><td><code>Vue 3</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Element Plus</code></td></tr>
<tr><td><strong>Storefront frontend</strong></td><td><code>Nuxt</code> · <code>Vue 3</code> · <code>TypeScript</code> · <code>Tailwind CSS</code> · <code>i18n</code></td></tr>
<tr><td><strong>Deployment & Operations</strong></td><td><code>Docker</code> · <code>Docker Compose</code> · <code>PM2</code> · <code>Swagger UI</code></td></tr>
</table>

---

## Online Demo

| Site | URL |
|------|------|
| Storefront | <https://shop.gowind.cloud> |
| Admin Console | <https://admin.shop.gowind.cloud> |

---

## Quick Start

### Environment Requirements

| Tool | Version |
|------|------|
| Go | 1.25+ |
| Node.js | >= 20.10.0 |
| pnpm | >= 10.0.0 |
| Docker | 20.0+ |

### Environment Script Selection

- Linux / macOS Development: `backend/scripts/env/install_unix_dev.sh`
- Linux / macOS Production: `backend/scripts/env/install_unix_prod.sh`
- Windows Development: `backend/scripts/env/install_windows_dev.ps1`

### Docker Deployment Modes

- **full_deploy (full mode)**: Starts middleware + backend application, suitable for one-click demo or production deployment.
- **libs_only (Recommended)**: Starts middleware only; run the application locally in your IDE for daily development.

### Backend Startup

**Linux / macOS:**

```shell
# Grant script execution permissions
chmod +x backend/scripts/**/*.sh

# Development (Recommended)
./backend/scripts/env/install_unix_dev.sh
./backend/scripts/docker/libs_only.sh
cd backend/app/<admin|app|core>/service
make run

# Production
./backend/scripts/env/install_unix_prod.sh
./backend/scripts/docker/full_deploy.sh

# PM2 Process Management (Advanced Production)
./backend/scripts/deploy/pm2_service.sh
```

**Windows (PowerShell Administrator):**

```powershell
# Allow script execution (only needed once)
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser

# Initialize environment
.\backend\scripts\env\install_windows_dev.ps1

# Local development
.\backend\scripts\docker\libs_only.ps1
cd backend/app/<admin|app|core>/service
make run

# One-click full deployment
.\backend\scripts\docker\full_deploy.ps1
```

### Frontend Startup

Frontend projects are located in the `frontend` directory. Dependency installation is unified:

| Frontend | Directory | Command |
|----------|-----------|---------|
| Admin | `frontend/admin` | `pnpm dev` |
| Storefront | `frontend/app` | `pnpm dev` |

```shell
# Install dependencies
pnpm install

# Admin (Vue3 + Element Plus)
cd frontend/admin && pnpm dev

# Storefront (Nuxt + Vue 3)
cd frontend/app && pnpm dev
```

> Listening ports are configured in each frontend's `.env.development`.

---

## Features

### Screenshots

| Admin Console | Storefront |
|:---:|:---:|
| ![Promotion Management](docs/screenshots/admin-promotions.png) | ![Storefront Home](docs/screenshots/app-home.png) |
| **Promotion Management** (special price / full reduction) | **Storefront Home** (unread badge · AI shopping assistant) |
| ![Stock Operation Logs](docs/screenshots/admin-stock-op-logs.png) | ![My Messages](docs/screenshots/app-messages.png) |
| **Stock Operation Logs** (append-only audit) | **Message Center** (order notifications · unread marks) |
| ![Order Management](docs/screenshots/admin-orders.png) | ![My Orders](docs/screenshots/app-orders.png) |
| **Order Management** (state machine + cancel/close) | **My Orders** (full lifecycle states) |
| ![Product Detail](docs/screenshots/app-product-promo.png) | ![Storefront Home · Dark Theme](docs/screenshots/app-home-dark.png) |
| **Product Detail** (groupon price strike-through · promo badge · reviews) | **Storefront Home · Dark Theme** (one-click toggle) |

### Commerce

| Feature | Description |
|------|-----|
| Product Management | Publishing, listing/delisting, and maintenance of products and SKUs. |
| Product Attributes | Management of product attributes and attribute values. |
| Category Management | Product category management with tree structure. |
| Brand Management | Brand information management. |
| SKU & Pricing | Management of SKUs, attribute combinations, and prices. |
| Shopping Cart | Shopping cart and cart item management. |
| Order Management | Order and order detail management, with an optimistic-concurrency order state machine. |
| Order Automation | Auto-cancel of unpaid orders after timeout (delayed task + periodic sweep) and auto-confirm receipt after the shipment window. |
| Order Notifications | In-app notifications to buyers across the full lifecycle: payment, shipment, cancellation, receipt confirmation, and refund. |
| Search | OpenSearch full-text search with type-ahead suggestions (product name prefix phrase matching) and AI query rewriting (natural language → retrieval keyword groups); a periodic ReindexAll full re-index keeps the index convergent. |
| Promotions | Product special prices, store-wide full reductions, flash sales (seckill), and group buying (groupon) — unified pricing within the checkout transaction with priority groupon > seckill > special price, stackable with coupons up to a floor of zero. |
| Stock Operation Logs | Append-only audit: order deductions, cancel/refund restorations, and manual adjustments are all traced. |
| Flash Sale (Seckill) | SKU-level limited-time flash sales with seckill price as the highest-priority override, row-level locking to prevent overselling, and per-user purchase limits. |
| Group Buying (Groupon) | Group-price purchases requiring `group_size` paid members to form a group; expired groups automatically refund paid member orders via the `groupon_sweep` periodic task. |
| Loyalty Points | Earn 1 point per CNY on purchase (amplified by tier multiplier) + refund reversal + daily check-in (+5/day, idempotent) + points-to-coupon exchange. Append-only ledger with balance snapshots. |
| Membership Tiers | Automatic tier assignment based on cumulative paid spend (highest level matched first); points accrual amplified by tier multiplier. |
| Refund (Aftersale) | Buyer initiates → admin approves → gateway refund (WeChat/Alipay API) + transaction REFUNDED + stock restoration + in-app notification + points reversal. |
| Reconciliation Self-Healing | Periodic scan of stale PENDING transactions that actively queries the gateway — confirms paid orders lost to callback failures; marks closed transactions as FAILED. Includes refund drift detection alerts. |
| Order Close Linkage | Best-effort gateway close-order after cancellation/timeout so stale QR codes and cashier links become invalid. |
| Product Reviews | Tree-structured reviews with likes, merchant replies, and optional AI anti-spam. |
| AI Shopping Assistant | Function-call tool loop (find products, check prices, look up orders and coupons) with a floating storefront assistant. |
| Payment & Refund | WeChat Native/H5, Alipay, and Mock gateway adapters with intent/callback two-phase flow, reconciliation self-healing, refund drift detection, order-close linkage, and refund automation (gateway refund → stock restoration → in-app notification → points reversal). Merchants bring their own credentials; the platform never touches funds. |
| Logistics & Shipment | Order fulfillment and shipment management, including shipment state machine and order-status linkage. |
| Coupon System | Coupon template and user-coupon management, including a pricing discount engine with redemption at checkout and restoration on refund. |
| Finance Export | Server-side XLSX export of order details for reconciliation. |
| File Transfer | Upload and transfer of product images and resources. |

### Platform & System

| Feature | Description |
|------|-----|
| User Profile | User profile information management. |
| Tenant Management | Multi-tenant management and initialization. |
| Role Management | Role and role group management. |
| Permission Management | Permission group and permission point management. |
| Menu Management | System menu and button permission configuration. |
| Organization Management | Organization, department, and position management. |
| API Management | API registration and synchronization. |
| Dictionary & i18n | Data dictionary and multi-language content management. |
| Task Scheduling | Async task and scheduling log management. |
| File Management | File upload and object storage management. |
| Internal Message | In-app message and message category management. |
| Audit Logs | Login, operation, permission, and data access audit logs. |
| Forgot Password | Email verification code based password recovery flow. |
| Login Policy | Login policy configuration and management. |

---

## Project Structure

```
go-wind-shop/
├── backend/                        # Backend project
│   ├── api/                        # Protobuf API definitions and generated code
│   │   ├── protos/                 # .proto source files (layered by domain)
│   │   └── gen/go/                 # buf-generated Go code
│   ├── app/                        # Application layer (admin / app / core microservices)
│   │   └── <admin|app|core>/service/
│   │       ├── cmd/server/         # Entry point + hand-written assembly
│   │       ├── configs/            # Runtime configuration (YAML)
│   │       └── internal/           # Business core (server / service / data)
│   ├── pkg/                        # Cross-service shared libraries
│   ├── scripts/                    # Deployment and environment scripts (env / docker / deploy)
│   ├── sql/                        # Database seed / demo data scripts
│   └── Makefile / app.mk           # Build orchestration
├── frontend/                       # Frontend project
│   ├── admin/                      # Vue 3 + Element Plus admin
│   ├── app/                        # Nuxt + Vue 3 storefront
│   └── deploy/nginx/               # Production deployment (same-origin nginx reverse proxy configs)
├── docs/                           # Docs and UI screenshots
└── README.md
```

---

## Contact

- WeChat: `yang_lin_bo` (note: `go-wind-shop`)
