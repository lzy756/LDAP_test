# mini-ldap — How to Run

本项目提供一个最小可运行的 LDAP 服务器与演示客户端，支持 Admin CRUD/Search、User Bind/Search，并可在提供证书时启用 StartTLS。

## 前置条件
- Windows 10/11 + PowerShell
- Go 1.23+（若为 Go 1.22，工具链可能自动升级到更高版本以满足依赖）

## 目录结构
```
mini-ldap/
  server/           # 服务器代码与预置 LDIF 数据
    main.go
    data.ldif
    certs/          # 可选：放置 server.crt/server.key 用于 StartTLS
  client/           # 客户端演示：Admin CRUD 与 User 搜索
    main.go
specs/1-mini-ldap/  # 设计文档、计划与验收
tests/integration/  # 最小端到端测试
```

## 运行服务端（Server）
使用 PowerShell 执行：

```powershell
Set-Location mini-ldap/server
# 首次建议整理依赖
go mod tidy
# 快速运行
go run .
# 或构建后运行
# go build
# .\server.exe
```

启动后默认监听 `:10389`（明文）。如果 `certs/` 下存在证书与私钥（`server.crt`/`server.key`），将自动支持 StartTLS 扩展操作。

证书放置示例：
```
mini-ldap/server/certs/
  server.crt
  server.key
```

## 运行客户端（Client）
在另一个 PowerShell 窗口中执行：

```powershell
Set-Location mini-ldap/client
# 首次建议整理依赖
go mod tidy
# 直接运行（默认不启用 StartTLS）
go run .
```

可选：启用 StartTLS（需要服务端已放置证书）

```powershell
# 开启环境变量后再运行客户端
$env:MINILDAP_STARTTLS = "1"
go run .
```

客户端演示流程：
- 管理员：Dial →（可选 StartTLS）→ Bind → Search → Add → Modify → Delete
- 普通用户：Bind（alice）→ Search 自身条目

管理员示例凭据：
- DN: `cn=admin,dc=example,dc=com`
- 密码: `adminpass`

## 端到端集成测试（可选）
该测试会启动 server 子进程并运行 client 完成端到端校验。

```powershell
Set-Location tests/integration
go test -v -timeout 120s
```

## 常见问题与排查
- 认证失败：检查 DN/密码；或确认 `mini-ldap/server/data.ldif` 中用户口令与客户端一致（演示期明文）。
- 端口占用：确认 `:10389` 未被其它进程占用，或修改服务端监听端口（在 `server/main.go` 中）。
- 证书问题：演示可跳过客户端严格校验（已默认只在设置环境变量时触发 StartTLS）；生产环境应放置有效证书并开启校验。
- 依赖/版本：若使用 Go 1.22，可能会自动为满足依赖升级工具链到更高版本（例如 1.24.x）。

## 更多文档
- 快速上手（更详细步骤与验收说明）：`specs/1-mini-ldap/quickstart.md`
- 合同（规划用）：`specs/1-mini-ldap/contracts/openapi.yaml`
- 研究与决策：`specs/1-mini-ldap/research.md`
- 数据模型：`specs/1-mini-ldap/data-model.md`

## 验收要点（摘要）
- US1 管理员：能够查询 people 子树、创建/修改/删除条目，并返回标准错误码（EntryAlreadyExists/NoSuchObject 等）。
- US2 普通用户：以自身 DN/口令 Bind 后能查询到自己的条目。
- US3 StartTLS（可选）：放置证书后，客户端可协商加密通道，抓包不应出现明文口令。
