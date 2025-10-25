下面给你一套“边做边懂 LDAP”的 Go 实战小项目：用 Go 写一个**迷你 LDAP 目录服务**（支持 Bind / Search / Add / Modify / Delete、可选 StartTLS/LDAPS），并配一个 Go 客户端与 LDIF 预置数据。跑通之后，你对 LDAP 的核心对象（DN、条目、属性、objectClass）、操作（Bind/Search/Modify…）以及传输层（LDAP / StartTLS / LDAPS）都会有直观把握。

---

# 你将实现什么

* 一个可启动的 **LDAP 服务器**（监听 `:10389`），内存后端存储条目；
* **Bind**：管理员与普通用户都可鉴权（Simple Bind）；
* **Search**：支持 `base/scope/filter/attributes`；
* **Add/Modify/Delete**：对 `ou=people,dc=example,dc=com` 下的用户条目进行增改删；
* **StartTLS/LDAPS（可选）**：一键切到加密通道；
* **LDIF 预置数据**：用 LDIF 文件初始化目录树；
* **Go 客户端**：演示 DialURL →（可选 StartTLS）→ Bind → Search → Add/Modify/Delete 全流程。

> 服务器框架用 **`github.com/jimlambrt/gldap`**（Go 里较新的“搭 LDAP 服务”框架，原生支持 LDAP/LDAPS/StartTLS/Bind/Search/Modify/Add/Delete 等） ([GitHub][1])
> 客户端用 **`github.com/go-ldap/ldap/v3`**（常用的 Go LDAP v3 客户端，支持 DialURL/StartTLS/Bind/Search/Add/Modify/Delete 等） ([Go Packages][2])
> LDIF 解析用 **`github.com/go-ldap/ldif`**（LDIF RFC 2849 的解析/应用工具） ([Go Packages][3])

---

# 目录结构

```
mini-ldap/
├─ server/
│  ├─ main.go
│  ├─ data.ldif
│  └─ certs/         # 可选：放自签名证书以支持 LDAPS/StartTLS
│     ├─ server.crt
│     └─ server.key
└─ client/
   └─ main.go
```

---

# 1) 服务器：gldap + 内存后端 + LDIF 预置

## server/data.ldif（示例）

```ldif
dn: dc=example,dc=com
objectClass: top
objectClass: domain
dc: example

dn: ou=people,dc=example,dc=com
objectClass: top
objectClass: organizationalUnit
ou: people

dn: uid=alice,ou=people,dc=example,dc=com
objectClass: top
objectClass: person
objectClass: organizationalPerson
objectClass: inetOrgPerson
uid: alice
cn: Alice Smith
sn: Smith
givenName: Alice
mail: alice@example.com
userPassword: {SSHA}U3waGJVC7MgXYc0YQe7xv7sSePuTP8zN

dn: uid=bob,ou=people,dc=example,dc=com
objectClass: top
objectClass: inetOrgPerson
uid: bob
cn: Bob Lee
sn: Lee
mail: bob@example.com
userPassword: password123
```

> 真实环境建议使用 SSHA/SSHA256 等哈希口令，上面的 `{SSHA}...` 仅演示格式。

## server/main.go

```go
package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/go-ldap/ldap/v3"
	"github.com/go-ldap/ldif"
	"github.com/jimlambrt/gldap"
)

// 简单内存目录：DN -> 属性映射（属性名小写）
type Entry = map[string][]string

var mem = map[string]Entry{} // 线程安全性：教学示例先忽略，可用 sync.RWMutex 包裹

func main() {
	// 1) 读入 LDIF 初始化目录
	if err := loadLDIF("data.ldif"); err != nil {
		log.Fatalf("load ldif: %v", err)
	}

	// 2) 创建 LDAP 服务器与路由
	srv, err := gldap.NewServer()
	if err != nil {
		log.Fatalf("new server: %v", err)
	}
	mux, _ := gldap.NewMux()
	mux.Bind(bindHandler)
	mux.Search(searchHandler)
	mux.Add(addHandler)
	mux.Modify(modifyHandler)
	mux.Delete(deleteHandler)
	srv.Router(mux)

	// 3) 可选：启用 StartTLS 或 LDAPS（演示 StartTLS 所需证书）
	tlsCfg, _ := loadTLS("certs/server.crt", "certs/server.key")
	if tlsCfg != nil {
		srv.TLSConfig(tlsCfg) // 支持 StartTLS / LDAPS
	}

	// 4) 监听（明文 10389；若想 LDAPS，可另起 10636 并用 srv.RunTLS）
	addr := ":10389"
	go func() {
		log.Printf("LDAP server listening on %s ...", addr)
		if err := srv.Run(addr); err != nil {
			log.Fatalf("server run: %v", err)
		}
	}()

	// 5) 优雅退出
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("stopping server...")
	srv.Stop()
}

func loadTLS(crt, key string) (*tls.Config, error) {
	if _, err := os.Stat(crt); err != nil {
		return nil, nil // 未提供证书则跳过 TLS
	}
	cert, err := tls.LoadX509KeyPair(crt, key)
	if err != nil {
		return nil, err
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}}, nil
}

func loadLDIF(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	doc := &ldif.LDIF{}
	if err := ldif.Unmarshal(f, doc); err != nil {
		return err
	}
	for _, e := range doc.AllEntries() {
		dn := e.DN
		attrs := Entry{}
		for _, a := range e.Attributes {
			attrs[strings.ToLower(a.Name)] = append([]string{}, a.Values...)
		}
		mem[dn] = attrs
	}
	return nil
}

// —— 路由处理 ——

// Bind：支持 admin 与用户口令
func bindHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewBindResponse(gldap.WithResponseCode(gldap.ResultInvalidCredentials))
	defer w.Write(resp)

	m, err := r.GetSimpleBindMessage()
	if err != nil {
		log.Printf("not simple bind: %v", err)
		return
	}
	user := m.UserName
	pass := m.Password

	// 管理员（硬编码演示，可换成 cn=admin,dc=example,dc=com）
	if user == "cn=admin,dc=example,dc=com" && pass == "adminpass" {
		resp.SetResultCode(gldap.ResultSuccess)
		return
	}
	// 普通用户：根据 DN 取 userPassword
	if attrs, ok := mem[user]; ok {
		if checkPassword(attrs["userpassword"], pass) {
			resp.SetResultCode(gldap.ResultSuccess)
		}
	}
}

func checkPassword(stored []string, plain string) bool {
	if len(stored) == 0 {
		return false
	}
	// 教学：仅做明文或 {SSHA} 形式的极简检查（不要用于生产）
	val := stored[0]
	if strings.HasPrefix(val, "{SSHA}") {
		// 为简化示例，这里不实现 SSHA 校验，请自行替换为真实校验
		return false
	}
	return val == plain
}

// Search：支持 base/scope/filter（演示最常用的 subtree + 简单 filter）
func searchHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	done := r.NewSearchDoneResponse()
	defer w.Write(done)

	m, err := r.GetSearchMessage()
	if err != nil {
		log.Printf("not search msg: %v", err)
		return
	}

	base := m.BaseDN
	scope := m.Scope        // 0: BaseObj, 1: SingleLevel, 2: WholeSubtree
	filter := m.Filter      // e.g. (uid=alice)
	attrsReq := m.Attributes // 请求的属性名列表，空表示全部

	for dn, attrs := range mem {
		if !inScope(dn, base, scope) {
			continue
		}
		if !matchFilter(attrs, filter) {
			continue
		}
		// 构造返回条目
		entry := r.NewSearchResponseEntry(dn)
		var names []string
		if len(attrsReq) == 0 {
			for k := range attrs {
				names = append(names, k)
			}
		} else {
			for _, want := range attrsReq {
				names = append(names, strings.ToLower(want))
			}
		}
		for _, name := range names {
			if vals, ok := attrs[name]; ok {
				entry.AddAttribute(name, vals)
			}
		}
		w.Write(entry)
	}
	done.SetResultCode(gldap.ResultSuccess)
}

func inScope(dn, base string, scope int) bool {
	switch scope {
	case 0: // base
		return equalDN(dn, base)
	case 1: // one level
		return parentDN(dn) == base
	default: // subtree
		return strings.HasSuffix(strings.ToLower(","+dn), ","+strings.ToLower(base))
	}
}

func equalDN(a, b string) bool { return strings.EqualFold(a, b) }
func parentDN(dn string) string {
	i := strings.Index(dn, ",")
	if i < 0 {
		return ""
	}
	return dn[i+1:]
}

func matchFilter(attrs Entry, filter string) bool {
	// 演示：仅支持形如 (attr=value) 的等值过滤；复杂过滤可用 LDAP 过滤器解析库
	filter = strings.TrimSpace(filter)
	if strings.HasPrefix(filter, "(") && strings.HasSuffix(filter, ")") {
		filter = filter[1 : len(filter)-1]
	}
	parts := strings.SplitN(filter, "=", 2)
	if len(parts) != 2 {
		return true // 不认识的过滤器：放行（便于示范）
	}
	key := strings.ToLower(strings.TrimSpace(parts[0]))
	val := strings.TrimSpace(parts[1])
	if vals, ok := attrs[key]; ok {
		for _, v := range vals {
			if strings.EqualFold(v, val) {
				return true
			}
		}
	}
	return false
}

// Add
func addHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewAddResponse()
	defer w.Write(resp)

	msg, err := r.GetAddMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	dn := msg.DN
	if _, ok := mem[dn]; ok {
		resp.SetResultCode(gldap.ResultEntryAlreadyExists)
		return
	}
	entry := Entry{}
	for _, a := range msg.Attributes {
		entry[strings.ToLower(a.Type_)] = append([]string{}, a.Vals...)
	}
	mem[dn] = entry
	resp.SetResultCode(gldap.ResultSuccess)
}

// Modify
func modifyHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewModifyResponse()
	defer w.Write(resp)

	msg, err := r.GetModifyMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	dn := msg.Object
	e, ok := mem[dn]
	if !ok {
		resp.SetResultCode(gldap.ResultNoSuchObject)
		return
	}
	for _, ch := range msg.Changes {
		attr := strings.ToLower(ch.Modification.Type_)
		switch ch.Operation {
		case ldap.AddAttribute:
			e[attr] = append(e[attr], ch.Modification.Vals...)
		case ldap.DeleteAttribute:
			if len(ch.Modification.Vals) == 0 {
				delete(e, attr)
			} else {
				e[attr] = diff(e[attr], ch.Modification.Vals)
			}
		case ldap.ReplaceAttribute:
			e[attr] = append([]string{}, ch.Modification.Vals...)
		}
	}
	resp.SetResultCode(gldap.ResultSuccess)
}

// Delete
func deleteHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewDelResponse()
	defer w.Write(resp)

	msg, err := r.GetDelMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	if _, ok := mem[msg.DN]; !ok {
		resp.SetResultCode(gldap.ResultNoSuchObject)
		return
	}
	delete(mem, msg.DN)
	resp.SetResultCode(gldap.ResultSuccess)
}

func diff(a, del []string) []string {
	out := []string{}
L:
	for _, x := range a {
		for _, y := range del {
			if x == y {
				continue L
			}
		}
		out = append(out, x)
	}
	return out
}
```

> gldap 的路由/处理器模式（`NewServer` / `NewMux` / `Bind/Search/Add/Modify/Delete` 等）与对 StartTLS/LDAPS 的支持，见其 README 与示例代码。([GitHub][1])
> go-ldap/ldap/v3 的 `Modify/Add/Delete/StartTLS` 等客户端 API 详见包文档函数表。([Go Packages][2])
> go-ldap/ldif 用 `Unmarshal`/`AllEntries` 初始化内存目录。([Go Packages][3])

---

# 2) 客户端：go-ldap/ldap/v3 演示完整调用链

## client/main.go

```go
package main

import (
	"crypto/tls"
	"fmt"
	"log"

	"github.com/go-ldap/ldap/v3"
)

func main() {
	// 1) 连接（演示普通 ldap，再发起 StartTLS）
	l, err := ldap.DialURL("ldap://127.0.0.1:10389")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	// 可选：StartTLS（需服务端配置 TLS 证书）
	_ = l.StartTLS(&tls.Config{InsecureSkipVerify: true}) // 演示环境用；生产请校验证书

	// 2) 管理员 Bind
	if err := l.Bind("cn=admin,dc=example,dc=com", "adminpass"); err != nil {
		log.Fatalf("bind admin: %v", err)
	}

	// 3) Search：查 people 下所有用户
	sr, err := l.Search(&ldap.SearchRequest{
		BaseDN:       "ou=people,dc=example,dc=com",
		Scope:        ldap.ScopeWholeSubtree,
		Filter:       "(objectClass=inetOrgPerson)",
		Attributes:   []string{"uid", "cn", "mail"},
		SizeLimit:    0,
		TimeLimit:    0,
		TypesOnly:    false,
		Controls:     nil,
	})
	if err != nil {
		log.Fatalf("search: %v", err)
	}
	for _, e := range sr.Entries {
		fmt.Printf("DN=%s uid=%s cn=%s mail=%s\n",
			e.DN, e.GetAttributeValue("uid"),
			e.GetAttributeValue("cn"), e.GetAttributeValue("mail"))
	}

	// 4) Add：新增用户
	add := ldap.NewAddRequest("uid=carol,ou=people,dc=example,dc=com", nil)
	add.Attribute("objectClass", []string{"inetOrgPerson"})
	add.Attribute("uid", []string{"carol"})
	add.Attribute("cn", []string{"Carol Chen"})
	add.Attribute("sn", []string{"Chen"})
	add.Attribute("mail", []string{"carol@example.com"})
	add.Attribute("userPassword", []string{"carolpass"})
	if err := l.Add(add); err != nil {
		log.Fatalf("add: %v", err)
	}

	// 5) Modify：更新 mail
	mod := ldap.NewModifyRequest("uid=carol,ou=people,dc=example,dc=com", nil)
	mod.Replace("mail", []string{"carol@new.example.com"})
	if err := l.Modify(mod); err != nil {
		log.Fatalf("modify: %v", err)
	}

	// 6) Delete：演示删除
	if err := l.Del(ldap.NewDelRequest(
		"uid=carol,ou=people,dc=example,dc=com", nil)); err != nil {
		log.Fatalf("delete: %v", err)
	}

	// 7) 用户 Bind（模拟登录）
	if err := l.Bind("uid=alice,ou=people,dc=example,dc=com", "password123"); err != nil {
		log.Printf("user bind failed (expected if alice不是明文口令): %v", err)
	}
}
```

> 上面客户端用到了 `DialURL/StartTLS/Bind/Search/Add/Modify/Del` 这些 API，均为 `go-ldap/ldap/v3` 提供的标准方法。([Go Packages][2])

---

# 3) 运行方式

```bash
# 进入 server
cd mini-ldap/server
go mod init example.com/mini-ldap/server
go get github.com/jimlambrt/gldap@latest
go get github.com/go-ldap/ldif@latest
go get github.com/go-ldap/ldap/v3@latest
go run .

# 新开终端运行客户端
cd ../client
go mod init example.com/mini-ldap/client
go get github.com/go-ldap/ldap/v3@latest
go run .
```

> 若要启用 StartTLS/LDAPS：在 `server/certs/` 放好证书与私钥，服务器会自动启用；客户端把 `InsecureSkipVerify` 换成**校验证书**的配置即可。

---

# 4) 做中学：关键知识点对照

* **Bind 类型**：本项目用 Simple Bind。`go-ldap` 还支持 `ExternalBind`（配合 `ldapi://` 与证书）等方式。([Go Packages][2])
* **Search 三要素**：`BaseDN` + `Scope`（base/one/sub）+ `Filter`。客户端/服务端都能看到这些概念如何落地。([Go Packages][2])
* **StartTLS vs LDAPS**：前者先明文后升级，后者直连 636；`gldap` 同时支持（含 mTLS 选项）。([GitHub][1])
* **LDIF 使用场景**：初始化目录、迁移/备份；`go-ldap/ldif` 可解析并应用到连接上。([Go Packages][3])

---

# 5) 可继续扩展的练习

1. **接入持久化**：把内存 Map 换成 BoltDB/SQLite/Postgres（gldap 只是协议层，存储你自定）。
2. **完善过滤器**：实现 `(&(a=b)(c=d))`、`(|(...))`、`(!(...))`、通配 `*`、范围比较等。
3. **访问控制（ACL）**：区分匿名/已认证/角色的可见属性与可修改范围。
4. **密码方案**：实现 SSHA/SSHA256 校验与 `Password Modify`（RFC 3062）。
5. **分页搜索**：客户端/服务端处理分页控件（DirSync/分页控制等）。([Go Packages][2])

---

如果你愿意，我可以把上面两份 `main.go` 精简成**可直接复制运行**的最小版本，或帮你把“内存后端”换成 SQLite/PostgreSQL（例如仿照社区里的 GLAuth 做法），并加上 ACL 与更完整的过滤器。GLAuth 是 Go 写的可用 LDAP 服务器（支持多后端与生产部署），可以作为你进一步对照参考。([GitHub][4])

[1]: https://github.com/jimlambrt/gldap "GitHub - jimlambrt/gldap: Build LDAP services w/ Go"
[2]: https://pkg.go.dev/github.com/go-ldap/ldap/v3 "ldap package - github.com/go-ldap/ldap/v3 - Go Packages"
[3]: https://pkg.go.dev/github.com/go-ldap/ldif "ldif package - github.com/go-ldap/ldif - Go Packages"
[4]: https://github.com/glauth/glauth?utm_source=chatgpt.com "GLAuth: LDAP authentication server for developers"
