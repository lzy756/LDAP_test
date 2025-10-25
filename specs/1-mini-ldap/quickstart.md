# Quickstart — 迷你 LDAP 目录服务

> 本指南用于在本地快速演示端到端流程：Server 启动 →（可选 StartTLS）→ Admin Bind/CRUD → User Bind/Search。

## 前置条件
- Go 1.22.x（或兼容版本）
- Windows PowerShell（本指南命令为 PowerShell 语法）
- 可选：自签证书（启用 StartTLS/LDAPS 时）

## 目录建议

```text
mini-ldap/
├── server/
│   ├── main.go
│   ├── data.ldif
│   └── certs/ (可选)
│       ├── server.crt
│       └── server.key
└── client/
	└── main.go
```

## 运行服务端

```powershell
# 进入 server
Set-Location mini-ldap/server

# 初始化模块并获取依赖
go mod init example.com/mini-ldap/server
go get github.com/jimlambrt/gldap@latest
go get github.com/go-ldap/ldif@latest
go get github.com/go-ldap/ldap/v3@latest

# 运行服务（首次请先获取依赖）
go get github.com/jimlambrt/gldap@latest
go get github.com/go-ldap/ldif@latest
go get github.com/go-ldap/ldap/v3@latest
go run .
```

- 默认监听 `:10389`（明文）。若 `certs/` 下存在证书与私钥，将自动支持 StartTLS/LDAPS。

### 证书与 StartTLS/LDAPS（US3）

- 放置证书与私钥：将 `server.crt` 与 `server.key` 放入 `server/certs/`
- 重启服务端；服务将启用 TLS 配置（StartTLS 可用）
- 客户端默认会尝试 `StartTLS`，演示环境使用 `InsecureSkipVerify: true`；生产请改为严格校验
- 可选：若要 LDAPS（636），可在服务端增加 TLS 端口监听（后续可拓展）

## 运行客户端（验收脚本）

```powershell
Set-Location ..\client

# 初始化模块并获取依赖
go mod init example.com/mini-ldap/client
go get github.com/go-ldap/ldap/v3@latest

# 运行演示
go run .
```

- 脚本将演示：DialURL →（可选 StartTLS）→ Admin Bind → Search → Add/Modify/Delete → User Bind

## 常见问题

- 认证失败：检查 DN 与密码；管理员示例为 `cn=admin,dc=example,dc=com` / `adminpass`
- 证书错误：演示环境可临时跳过校验；生产必须严格验证证书与主机名
- LDIF 解析失败：检查 `data.ldif` 是否符合 RFC 2849 语法

### 错误用例期望（Polish）

- 重复新增相同 DN：返回 EntryAlreadyExists
- 修改/删除不存在 DN：返回 NoSuchObject
- 在 people 子树之外执行 Add/Modify/Delete（演示 ACL）：返回 InsufficientAccessRights
- 请求报文解析失败：返回 OperationsError，并在服务端日志中记录 parse error

### 管理员端到端验收（US1）

1) 启动服务端（见上）
2) 启动客户端：将打印 people 子树已有用户；随后新增 carol → 修改其 mail → 删除 carol
3) 期待日志包含：add/modify/delete 成功且 search 能命中对应更改

### 普通用户查询验收（US2）

1) 按 US1 启动服务端；
2) 运行客户端，末尾会以 `uid=alice,ou=people,dc=example,dc=com` / `password123` 执行用户 Bind；
3) 对 people 子树执行 `(uid=alice)` 查询，应打印 alice 的 `uid/cn/mail` 属性；
4) 如绑定失败，请确认 LDIF 中 alice 的 `userPassword` 与客户端一致（演示期为明文）。

## 更多资料与设计文档

- 合同（规划用）：`specs/1-mini-ldap/contracts/openapi.yaml`
- 研究与决策：`specs/1-mini-ldap/research.md`
- 数据模型：`specs/1-mini-ldap/data-model.md`

