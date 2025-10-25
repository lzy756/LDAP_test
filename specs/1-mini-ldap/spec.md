# Feature Specification: 迷你 LDAP 目录服务规划

**Feature Branch**: `1-mini-ldap`  
**Created**: 2025-10-25  
**Status**: Draft  
**Input**: 用户希望基于提供的计划文档，为“迷你 LDAP 目录服务（支持 Bind / Search / Add / Modify / Delete，StartTLS/LDAPS 可选，LDIF 预置与演示客户端）”产出完整的产品级规范与规划。

## Clarifications

### Session 2025-10-25

- Q: 默认安全传输模式与证书策略？ → A: 默认明文可用，可切换 StartTLS；允许自签证书，客户端可为演示目的跳过校验。
- Q: 口令存储与校验策略？ → A: 演示期允许明文口令存储与校验；本期不纳入口令修改功能。
- Q: 访问控制范围（用户自助修改）？ → A: 允许普通用户在自身条目下自助修改有限属性：mail、givenName；其它修改需管理员执行。

## User Scenarios & Testing (mandatory)

### User Story 1 - 管理员管理目录条目 (Priority: P1)

作为目录管理员，我可以使用管理员凭证登录目录，查看并管理 `ou=people,dc=example,dc=com` 下的用户条目，包括新增、修改与删除，以便维护组织用户信息。

- Why this priority: 管理端 CRUD 是最小可用价值（MVP），决定系统能否被初始化与维护。
- Independent Test: 仅实现管理员 Bind + people 下的 Add/Modify/Delete + 基本 Search，即可独立演示与验收。

Acceptance Scenarios:
1. Given 目录服务已启动且加载初始数据，When 管理员以正确凭证 Bind，Then 认证成功并可进行后续操作。
2. Given 管理员已登录，When 在 people 下 Add 一个新用户 DN，Then 新条目创建成功且可被 Search 命中。
3. Given 目标 DN 存在，When 管理员 Modify 指定属性（如 mail），Then 返回成功且属性值变更可被 Search 验证。
4. Given 目标 DN 存在，When 管理员 Delete 该条目，Then 删除成功且后续 Search 不再返回该条目。

---

### User Story 2 - 普通用户目录查询 (Priority: P2)

作为普通用户，我可以凭个人 DN 与密码登录并执行查询（如按 uid 或 objectClass 查询），以便在应用登录或查询通讯录时获取所需信息。

- Why this priority: 支持用户登录与查询，覆盖绝大多数集成场景（认证与信息读取）。
- Independent Test: 仅实现用户 Bind + Search 即可独立演示（不依赖管理员 CRUD）。

Acceptance Scenarios:
1. Given 存在有效用户 DN 与口令，When 用户 Bind，Then 认证成功。
2. Given 用户已登录，When 对 `ou=people` 发起 subtree 搜索并按简单等值过滤（如 `(uid=alice)`），Then 返回该用户条目，且可读取请求的属性集合。

---

### User Story 3 - 启用加密通道保护凭证 (Priority: P3)

作为安全审计或管理员，我可以启用安全传输模式（StartTLS 或 LDAPS），确保凭证与敏感属性在传输中不以明文形式出现。

- Why this priority: 提升安全与合规；对演示环境为可选，对生产为必要能力。
- Independent Test: 在启用安全模式后，通过网络抓包验证凭证未明文传输，且上述 P1/P2 流程仍可用。

Acceptance Scenarios:
1. Given 已配置有效证书与密钥，When 客户端发起 StartTLS 升级，Then 连接升级为加密通道，后续 Bind/Search/CRUD 正常。
2. Given 使用 LDAPS 端口直连，When 执行 Bind 与 Search，Then 正常返回且抓包不出现明文凭证。

---

### Edge Cases

- 错误凭证或不存在的 DN：Bind 返回“凭证无效/对象不存在”，不泄露多余信息。
- 重复新增：对已存在 DN 执行 Add，返回“条目已存在”。
- 修改不存在的属性或条目：对不存在 DN/属性进行 Modify，返回相应错误码。
- 普通用户修改非白名单属性（非 mail、givenName）：操作被拒绝并返回权限不足错误。
- 删除不存在条目：返回“对象不存在”。
- 过滤器不受支持或语法错误：返回成功但零结果，或返回明确的错误（以不误导为目标）。
- 证书无效或主机名不匹配：安全通道建立失败并给出可诊断的错误描述。
- 数据初始化失败（LDIF 不合法）：启动失败并给出错误原因；不产生半初始化状态。

## Requirements (mandatory)

### Functional Requirements

- FR-001: 系统必须支持管理员与普通用户的简单绑定（Simple Bind），并对错误凭证返回明确失败。
- FR-002: 系统必须支持目录搜索，至少包含 BaseDN、Scope（base/one/subtree）、Filter（等值匹配）与属性选择；未指定属性时返回条目的全部可见属性。
- FR-003: 系统必须允许在 `ou=people,dc=example,dc=com` 下对用户条目执行 Add/Modify/Delete，并对常见冲突/不存在情况返回标准化结果。
- FR-004: 系统必须支持从 LDIF 文件加载初始目录数据，启动完成后可通过 Search 验证初始条目存在。
- FR-005: 系统应提供可选的安全传输能力（StartTLS 或 LDAPS）；演示环境默认允许明文运行，可按需切换至 StartTLS；演示可接受自签证书且客户端允许跳过证书校验（生产需严格校验）。
- FR-006: 搜索必须遵守 Scope 语义：base 精确匹配、one-level 仅父级直系子项、subtree 包含所有后代。
- FR-007: 对于未实现或不受支持的过滤器，系统不得返回错误数据；行为应明确（返回零结果或明确错误），以便测试。
- FR-008: 系统应提供最小可观测性（如启动与操作结果日志），以辅助验收与故障定位（不得泄露敏感信息）。
- FR-009: 若启用安全模式，客户端成功建立安全会话后，全部 P1/P2 场景应保持可用。
- FR-010: 启动失败（如 LDIF 不合法或关键配置缺失）时应显式退出并记录错误原因。

新增的明确化要求：
- FR-011: 演示期允许以明文方式存储与校验用户口令；不纳入口令修改功能（例如 Password Modify）。
- FR-012: 普通用户只能在自身条目下自助修改白名单属性：mail、givenName；其它属性修改与跨条目修改均需管理员执行。

### Key Entities (data-related)

- 目录条目（Entry）
  - 标识：DN（可分为 RDN 与父 DN）
  - 属性：键值多值集合（如 objectClass、uid、cn、sn、mail、userPassword 等）
  - 约束：同一 DN 唯一；属性名大小写不敏感；objectClass 组合应满足条目语义

- 组织单元（OU）
  - `ou=people`：用户条目的组织单元，作为本期 CRUD 的限定子树

- 根域（Domain）
  - `dc=example,dc=com`：目录树根，用于承载 OU 与顶层属性

## Success Criteria (mandatory)

### Measurable Outcomes

- SC-001: 管理员可在 5 分钟内完成一次端到端的用户条目新增→查询验证→修改→删除演示（含日志可验证）。
- SC-002: 95% 的搜索请求在小型数据集（≤1000 条目）下用户主观感知“即时返回”（<1s 级别体验，不涉及实现层指标）。
- SC-003: 启用安全传输模式后，凭据不以明文传输（通过抓包或等效手段验证，0 次明文暴露）。
- SC-004: 系统冷启动三次均能成功加载 LDIF 预置数据并可被查询验证（3/3 成功）。
- SC-005: 在定义的权限边界下，未授权操作（如普通用户越权修改他人条目）被拒绝且记录（误放行率 0% 于验收用例）。

## Assumptions

- A-001: 本期以内存后端为默认（满足教学/演示），不要求持久化；未来可扩展为持久化后端。
- A-002: 数据规模为教学小规模（≤1000 条），不涉及高并发与分页控制；未来可扩展分页/同步等能力。
- A-003: 演示客户端仅用于验收与教学，非生产用户界面。
- A-004: 若证书未提供，允许以明文模式完成 P1/P2 场景的教学演示；生产需选择安全模式。

## Out of Scope (本期不纳入)

- 复杂过滤表达式（AND/OR/NOT、通配、范围比较等）的完整实现。
- 密码修改扩展操作（如 RFC 3062）与严格口令策略。
- 细粒度 ACL/角色体系与审计报表。
- 分布式复制、持久化后端与高可用部署。