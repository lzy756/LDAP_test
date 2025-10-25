# Tasks — 迷你 LDAP 目录服务规划 (1-mini-ldap)

Branch: `1-mini-ldap`  
Spec: `specs/1-mini-ldap/spec.md`  
Plan: `specs/1-mini-ldap/plan.md`

> 所有任务均为可独立执行的原子步骤，按阶段与用户故事组织；使用严格的清单格式，含并行标记 [P] 与故事标签 [USn]。

---

## Phase 1 — Setup (项目初始化)

- [ ] T001 [P] 创建服务端目录结构 mini-ldap/server/ 与证书目录 mini-ldap/server/certs/ (mini-ldap/server/certs/)
- [ ] T002 [P] 创建客户端目录结构 (mini-ldap/client/)
- [ ] T003 [P] 创建测试目录结构 (tests/integration/)
- [ ] T004 初始化 Go 模块（服务端）并生成 go.mod (mini-ldap/server/go.mod)
- [ ] T005 [P] 初始化 Go 模块（客户端）并生成 go.mod (mini-ldap/client/go.mod)
- [ ] T006 [P] 为证书目录添加占位以确保纳入版本控制 (mini-ldap/server/certs/.gitkeep)

依赖：无（全部可并行）

---

## Phase 2 — Foundational (共用基础能力)

- [ ] T007 创建服务端入口文件骨架，包含 main 函数与路由注册占位 (mini-ldap/server/main.go)
- [ ] T008 创建并填充最小 LDIF 预置数据文件 (mini-ldap/server/data.ldif)
- [ ] T009 创建客户端入口文件骨架，包含连接与占位调用 (mini-ldap/client/main.go)
- [ ] T010 加入启动与操作结果的基础日志（不泄露敏感信息）(mini-ldap/server/main.go)

依赖：Phase 1 完成（目录与 go.mod 存在）

---

## Phase 3 — User Story 1 (P1) 管理员管理目录条目

Story Goal: 管理员可 Bind 并在 `ou=people,dc=example,dc=com` 下执行 Search 与 Add/Modify/Delete。  
Independent Test Criteria: 通过客户端脚本完成新增→查询→修改→删除的端到端演示；错误场景返回标准化结果。

- [ ] T011 [US1] 实现内存目录结构与 LDIF 加载逻辑（DN→属性集合，大小写不敏感）(mini-ldap/server/main.go)
- [ ] T012 [US1] 实现管理员 Simple Bind（固定 DN/密码）与失败路径 (mini-ldap/server/main.go)
- [ ] T013 [US1] 实现 Search（base/one/subtree 与等值过滤、属性选择）(mini-ldap/server/main.go)
- [ ] T014 [US1] 实现 Add（people 子树内；冲突返回 EntryAlreadyExists）(mini-ldap/server/main.go)
- [ ] T015 [US1] 实现 Modify（Add/Delete/Replace；不存在返回 NoSuchObject）(mini-ldap/server/main.go)
- [ ] T016 [US1] 实现 Delete（目标不存在返回 NoSuchObject）(mini-ldap/server/main.go)
- [ ] T017 [P] [US1] 客户端实现管理员流程：Bind→Search→Add→Modify→Delete (mini-ldap/client/main.go)
- [ ] T018 [US1] 更新 quickstart：管理员端到端验收步骤 (specs/1-mini-ldap/quickstart.md)

依赖：Phase 2 完成；T011 先于 T012–T016；T012–T016 完成后再做 T017–T018。

---

## Phase 4 — User Story 2 (P2) 普通用户目录查询

Story Goal: 普通用户可使用自身 DN/口令 Bind 并执行查询。  
Independent Test Criteria: 用户 Bind 成功后，针对 people 子树按等值过滤返回期望条目与属性。

- [ ] T019 [US2] 在 Bind 逻辑中接入用户口令校验（演示期明文 userPassword）(mini-ldap/server/main.go)
- [ ] T020 [P] [US2] 客户端实现用户流程：User Bind→Search (mini-ldap/client/main.go)
- [ ] T021 [US2] quickstart 补充用户查询验收步骤 (specs/1-mini-ldap/quickstart.md)

依赖：Phase 3 完成（复用 Search）；T019 先于 T020。

---

## Phase 5 — User Story 3 (P3) 启用加密通道保护凭证

Story Goal: 可切换到 StartTLS/LDAPS，保护凭证传输。  
Independent Test Criteria: 启用安全模式后，端到端流程可用；抓包不出现明文凭证。

- [ ] T022 [US3] 实现 TLS 加载与配置（存在证书时启用 srv.TLSConfig）(mini-ldap/server/main.go)
- [ ] T023 [P] [US3] 客户端实现 StartTLS（演示 InsecureSkipVerify，可配置关闭）(mini-ldap/client/main.go)
- [ ] T024 [US3] 增补 quickstart：证书准备与 StartTLS/LDAPS 使用说明 (specs/1-mini-ldap/quickstart.md)

依赖：Phase 3–4 完成；证书文件存在时可验证。

---

## Final Phase — Polish & Cross-Cutting

- [ ] T025 增补错误语义覆盖（EntryAlreadyExists/NoSuchObject/InsufficientAccessRights/OperationsError）(mini-ldap/server/main.go)
- [ ] T026 增补最小观测性（关键路径日志覆盖与信息脱敏检查）(mini-ldap/server/main.go)
- [ ] T027 新增最小集成测试样例（可选）：端到端验收脚本化 (tests/integration/client_sanity_test.go)
- [ ] T028 更新文档链接（contracts/openapi.yaml、research.md、data-model.md）(specs/1-mini-ldap/quickstart.md)

依赖：所有用户故事完成后进行。

---

## Dependencies（用户故事完成顺序）

1) US1 → 2) US2 → 3) US3  
理由：US2 依赖 Search 与基本 Bind；US3 为可选安全增强，基于前述能力。

---

## Parallel Execution Examples（并行执行示例）

- Phase 1：T001–T006 全部可并行（不同目录/文件）
- Phase 3：T017 可在 T012–T016 接近完成时并行准备客户端代码；最终联调需等待服务端完成
- Phase 4：T020 与 T021 可并行；但均依赖 T019
- Phase 5：T022 与 T023 可并行；T024 可在两者完成后补文档

---

## Implementation Strategy（实施策略）

- MVP 仅包含 US1：管理员 Bind + Search + people 子树 CRUD（含 LDIF 预置与日志）
- 增量交付：先 US1，再 US2，最后 US3；每阶段可独立演示与验收
- 安全基线：演示默认明文，可切 StartTLS；生产前需升级证书与校验策略

---

## Format Validation（格式校验）

- 全部任务均符合格式：`- [ ] T### [P] [USn] 描述 (文件路径)`
- 已提供每个故事的独立验收标准与并行化建议
- 任务粒度可由 LLM 直接执行，无需额外上下文

**Total Tasks**: 28  
Per Story: US1=8, US2=3, US3=3  
Parallel Opportunities: Phase 1 全并行；Phase 3/4/5 局部并行  
MVP Scope: 仅 US1
