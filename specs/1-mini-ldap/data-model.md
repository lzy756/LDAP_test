# Data Model — 迷你 LDAP 目录服务

**Scope**: 内存目录（教学/演示），限定 people 子树；条目以 DN 唯一标识，属性名大小写不敏感，属性值为多值集合。

## Entities

### 1) Domain
- DN 示例: `dc=example,dc=com`
- Attributes: `objectClass: [top, domain]`, `dc`
- Constraints: 顶层根；承载 OU 与全局属性

### 2) OrganizationalUnit (OU)
- DN 示例: `ou=people,dc=example,dc=com`
- Attributes: `objectClass: [top, organizationalUnit]`, `ou`
- Constraints: 作为用户条目的父节点；本期 CRUD 限定在该子树

### 3) Person / inetOrgPerson (User)
- DN 示例: `uid=alice,ou=people,dc=example,dc=com`
- Attributes（常用）:
	- `objectClass: [top, person, organizationalPerson, inetOrgPerson]`
	- 标识: `uid`, `cn`, `sn`, `givenName`
	- 联系: `mail`
	- 认证: `userPassword`（演示期明文）
- Constraints:
	- DN 唯一；RDN 与父 DN 必须合法（如 `uid=...` under `ou=people,...`）
	- 属性名大小写不敏感
	- `userPassword` 在演示期允许明文；生产应使用哈希

## Relationships
- Domain 1 — n OU
- OU 1 — n Person

## Validation Rules
- DN 必须唯一（Add 时冲突即失败）
- Scope 语义：
	- base: 仅匹配 BaseDN 本身
	- one-level: 仅父级直系子项
	- subtree: 包含全部后代
- 过滤器：支持等值匹配 `(attr=value)`；未知/不支持表达式→零结果或明确错误
- 自助修改白名单：普通用户仅能在“自身 DN”下 Modify `mail`, `givenName`；其他属性与跨 DN 修改需管理员

## State & Lifecycle
- 创建（Add）→ 存在（可被 Search/Modify）→ 变更（Modify）→ 删除（Delete）
- 删除后同 DN 可再次创建（不保留历史）

## Error Semantics
- EntryAlreadyExists：同 DN 已存在时 Add
- NoSuchObject：目标 DN 不存在时 Modify/Delete/Search（base）
- InsufficientAccessRights：普通用户尝试修改非白名单属性或其他 DN
- OperationsError：请求消息解析异常
