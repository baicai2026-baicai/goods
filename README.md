# 天工·商品标签 (OpenGoods)

商品档案公开 API —— 公益网站/服务：**采集全网商品信息，对外提供商品参数查询 API**。

> 核心原则：**只采集 + 只提供信息，绝不涉及任何购买/下单/比价导购。**

## 这是什么

- 开放、中立、可溯源的「商品参数百科 + 开放 API」
- 首批聚焦 **食品快消**，对外提供按条码/名称查询商品参数（成分、营养、规格、官方建议零售价等）
- 技术栈：**Go**（对外只读 API） + **Python**（采集/ETL），经 PostgreSQL + Redis/队列解耦

## 项目状态

规划阶段。完整方案见 [`docs/planning/`](./docs/planning/README.md)：

- [最终规划](./docs/planning/00-final-plan.md)（决策 + 架构 + 任务清单）
- [详细设计 v2.0](./docs/planning/01-detailed-design-v2.0.md)（分类/单位/数据库/API/治理/采集/部署）
- [进阶专题 v3.0](./docs/planning/02-advanced-topics-v3.0.md)（OpenAPI/DDL/合规/测试/安全/SLA/竞品）

## 许可

- 代码：拟用 Apache-2.0 / MIT（待定）
- 数据：拟用 **ODbL + 署名**（因采用 Open Food Facts 等开放数据源）
