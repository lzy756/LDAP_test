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

# 运行服务
go run .
```

- 默认监听 `:10389`（明文）。若 `certs/` 下存在证书与私钥，将自动支持 StartTLS/LDAPS。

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

### 管理员端到端验收（US1）

1) 启动服务端（见上）
2) 启动客户端：将打印 people 子树已有用户；随后新增 carol → 修改其 mail → 删除 carol
3) 期待日志包含：add/modify/delete 成功且 search 能命中对应更改

### 普通用户查询验收（US2）

1) 按 US1 启动服务端；
2) 运行客户端，末尾会以 `uid=alice,ou=people,dc=example,dc=com` / `password123` 执行用户 Bind；
3) 对 people 子树执行 `(uid=alice)` 查询，应打印 alice 的 `uid/cn/mail` 属性；
4) 如绑定失败，请确认 LDIF 中 alice 的 `userPassword` 与客户端一致（演示期为明文）。

