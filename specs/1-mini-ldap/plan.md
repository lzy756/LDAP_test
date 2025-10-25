# Implementation Plan: 迷你 LDAP 目录服务规划

**Branch**: `1-mini-ldap` | **Date**: 2025-10-25 | **Spec**: specs/1-mini-ldap/spec.md  
**Input**: Feature specification from `/specs/1-mini-ldap/spec.md`

**Note**: 本计划依据 speckit.plan 工作流生成，后续 `/speckit.tasks` 将产出执行级任务清单。

## Summary

实现一个可启动的 LDAP 目录服务（内存后端，支持 Bind / Search / Add / Modify / Delete，支持可选 StartTLS/LDAPS），并提供一个演示客户端与 LDIF 预置数据。安全姿态按“演示优先”设置：默认允许明文，可切换 StartTLS；允许自签证书与客户端跳过校验（生产前需加强）。普通用户可自助修改自身 mail、givenName；其它修改需管理员。

## Technical Context

**Language/Version**: Go 1.22.x  
**Primary Dependencies**: gldap（LDAP 服务器框架）、go-ldap/ldap v3（客户端）、go-ldap/ldif（LDIF 解析）  
**Storage**: 内存 Map（DN→属性集合），不持久化  
**Testing**: go test（单元/集成），加演示客户端手动验收脚本  
**Target Platform**: 本地开发机（Windows/Linux/macOS），容器化可后续补充  
**Project Type**: 单一后端服务 + 演示客户端（Go）  
**Performance Goals**: 小规模（≤1000 条目）主观“即时”查询体验（<1s 级别）  
**Constraints**: 非生产环境；最小可观测性日志；未实现复杂过滤表达式与分页  
**Scale/Scope**: 单节点内存目录；people 子树 CRUD；LDIF 预置与可选安全通道

## Constitution Check

当前宪章文件为占位版本，未声明硬性技术/流程门禁。采用以下自律门禁：
- Test-First 优先：为关键路径补最小可执行验收（客户端脚本 + 基本单测）
- 可观测性：启动/操作结果日志，不泄露敏感信息
- 简单优先：不引入持久化/分布式/复杂过滤

门禁评估：无违反项（通过）。Phase 1 完成后复核一次。

## Project Structure

### Documentation (this feature)

```text
specs/1-mini-ldap/
├── plan.md              # 本文件
├── research.md          # Phase 0 研究与决策记录
├── data-model.md        # Phase 1 数据模型与约束
├── quickstart.md        # Phase 1 快速上手与验收脚本
└── contracts/           # Phase 1 API 合同（规划工件，用于对齐验证）
    └── openapi.yaml
```

### Source Code（建议）

```text
mini-ldap/
├── server/
│   ├── main.go
│   ├── data.ldif
│   └── certs/
│       ├── server.crt
│       └── server.key
└── client/
    └── main.go

tests/
└── integration/
    └── client_sanity_test.go
```

**Structure Decision**: 单仓内多模块（server + client），测试以集成为主，便于演示端到端验收。

## Complexity Tracking

（无需记录；未触发宪章复杂度例外）
