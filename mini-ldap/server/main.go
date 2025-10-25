package main

import (
	"context"
	"crypto/tls"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/go-ldap/ldap/v3"
	"github.com/go-ldap/ldif"
	"github.com/jimlambrt/gldap"
)

// Entry represents attributes of a DN (attribute names are lowercase)
type Entry = map[string][]string

// in-memory directory: DN -> attributes
var mem = map[string]Entry{}

func main() {
	log.Println("mini-ldap server starting...")

	// 1) load LDIF initial data
	if err := loadLDIF("data.ldif"); err != nil {
		log.Fatalf("load ldif: %v", err)
	}

	// 2) create LDAP server and router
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

	// 3) optional TLS (enabled in later story when certs exist)
	if tlsCfg, _ := loadTLS("certs/server.crt", "certs/server.key"); tlsCfg != nil {
		srv.TLSConfig(tlsCfg)
	}

	// 4) listen
	addr := ":10389"
	go func() {
		log.Printf("LDAP server listening on %s ...", addr)
		if err := srv.Run(addr); err != nil {
			log.Fatalf("server run: %v", err)
		}
	}()

	// graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Println("stopping server...")
	srv.Stop()
}

func loadTLS(crt, key string) (*tls.Config, error) {
	if _, err := os.Stat(crt); err != nil {
		return nil, nil // no cert provided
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

// —— Handlers ——

// Bind: support admin fixed DN and user simple check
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

	// admin (demo-only)
	if user == "cn=admin,dc=example,dc=com" && pass == "adminpass" {
		resp.SetResultCode(gldap.ResultSuccess)
		return
	}
	// user bind: compare against userPassword (demo: plaintext allowed)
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
	val := stored[0]
	if strings.HasPrefix(val, "{SSHA}") {
		// demo: skip real SSHA validation
		return false
	}
	return val == plain
}

// Search: base/one/subtree with equality filter (attr=value)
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
	attrsReq := m.Attributes // requested attributes

	for dn, attrs := range mem {
		if !inScope(dn, base, scope) {
			continue
		}
		if !matchFilter(attrs, filter) {
			continue
		}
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
	case 1: // one-level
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
	filter = strings.TrimSpace(filter)
	if strings.HasPrefix(filter, "(") && strings.HasSuffix(filter, ")") {
		filter = filter[1 : len(filter)-1]
	}
	parts := strings.SplitN(filter, "=", 2)
	if len(parts) != 2 {
		return true // unknown filter: allow for demo simplicity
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
