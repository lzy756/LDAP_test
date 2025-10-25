# Research & Decisions — 迷你 LDAP 目录服务

**Branch**: 1-mini-ldap | **Date**: 2025-10-25 | **Spec**: ../spec.md

> 本文整合本特性关键决策与依据。若后续新信息出现，可增量修订，并在计划与任务中对齐。

## 1) 传输安全模式（StartTLS/LDAPS/明文）
- Decision: 默认允许明文，支持切换 StartTLS；演示可用自签证书与客户端跳过校验（生产需严格校验）
- Rationale: 演示优先，降低初学与演示环境门槛；保留升级路径
- Alternatives:
  - 强制 LDAPS（更安全，演示依赖证书环境，易阻塞）
  - 强制 StartTLS（更贴近生产，但同样增加证书准备成本）

## 2) 口令存储与校验
- Decision: 演示期允许明文口令；不纳入口令修改（RFC 3062）
- Rationale: 简化入门；将精力放在协议与操作语义的理解
- Alternatives:
  - SSHA/SSHA256 存储与校验（更安全，需实现额外逻辑）
  - 引入口令修改扩展（范围扩大、测试复杂度提升）

## 3) 普通用户自助修改范围
- Decision: 仅允许在自身条目下修改 mail、givenName；其他需管理员
- Rationale: 兼顾自助体验与安全边界；范围可测可验
- Alternatives:
  - 完全禁止自助修改（最简单但不友好）
  - 扩大白名单（增加测试面与越权风险）

## 4) 协议与框架选型
- Decision: 服务端用 gldap；客户端用 go-ldap/ldap v3；LDIF 用 go-ldap/ldif
- Rationale: Go 生态成熟方案；覆盖 Bind/Search/CRUD/StartTLS/LDAPS/LDIF
- Alternatives: 其他语言或框架（学习曲线与样例完整度不如当前组合）

## 5) 目录模型与范围
- Decision: 内存后端；限定 `ou=people,dc=example,dc=com` 下的 CRUD；支持等值过滤与 scope 语义
- Rationale: 足以支撑教学与演示；范围清晰
- Alternatives: 引入持久化与复杂过滤（延期到后续练习）

## 6) 可观测性与错误语义
- Decision: 记录启动/关键操作结果日志；对常见错误返回标准化结果（条目已存在/对象不存在/权限不足）
- Rationale: 便于验收与故障定位；不泄露敏感信息
- Alternatives: 引入结构化日志与指标（可在后续增强）