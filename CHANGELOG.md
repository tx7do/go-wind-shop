# 更新日志

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

> 本文件自 2026-12-26 起开始记录，只记录对使用者有影响的功能性变更；
> 已发布版本的内容取自各版本的发布说明；更早的未发版提交不逐条回溯。

## [Unreleased]

自 v1.0.0 之后尚未发版的变更还没整理进本文件，暂见 [v1.0.0...main 对比](https://github.com/tx7do/go-wind-shop/compare/v1.0.0...main)。

## [1.0.0] - 2026-11-02

> 发布说明原文：[GitHub Release v1.0.0](https://github.com/tx7do/go-wind-shop/releases/tag/v1.0.0)

go-wind-shop 首个发布版。

### 在线演示

- 店铺前台：https://shop.gowind.cloud
- 管理后台：https://admin.shop.gowind.cloud

### 本版亮点

#### 交易营销全栈
- 支付渠道三适配器（意图/回调两段式 + 关单/退款联动）
- 秒杀 / 拼团 / 积分三营销域（定价优先级：拼团 > 秒杀 > 专价）
- 发票 / 评论（状态+内容类型）/ 优惠券模板 / 支付流水 / 税率规则 / 运费模板等后台 tag 化筛选全量落地

#### 商品搜索（OpenSearch）
- C 端全文搜索 + 输入联想全链路（status=ACTIVE、language 强制过滤）
- 双写钩子 + 周期 ReindexAll 双向收敛（DB 为准，孤儿文档清扫）
- **全新部署自愈**：启动引导探测索引缺失 → 补模板 + 立即全量重索引，搜索开箱即用；索引缺失时搜索/联想降级空结果而非 500

#### 演示与部署
- 生产同源 nginx 路径分流（不开 api/sse 域名），HTTPS 终态，conf 落库 `deploy/nginx/`
- 演示种子重构：内网实测快照 + test-data 并入 + 演示增补层，MySQL / PostgreSQL 双方言
- 统一扁平插画演示图（7.2MB → 296KB），三语 README 在线演示入口

#### AI 能力
- NL2SQL 商城表问答 / C 端 RAG + SSE 流式 / 评论摘要 / Generate 文案 / 限额防护
