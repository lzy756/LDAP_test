package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/go-ldap/ldif"
	"github.com/jimlambrt/gldap"
)

// Entry represents attributes of a DN (attribute names are lowercase)
type Entry = map[string][]string

// in-memory directory: DN -> attributes
var mem = map[string]Entry{}

func main() {
	// improve log readability
	log.SetFlags(log.LstdFlags | log.Lshortfile)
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

	// 3) optional StartTLS (enabled when certs exist)
	tlsCfg, err := loadTLS("certs/server.crt", "certs/server.key")
	if err != nil {
		log.Printf("tls load error: %v", err)
	}
	// always register StartTLS handler to respond appropriately
	if err := mux.ExtendedOperation(startTLSHandler(tlsCfg), gldap.ExtendedOperationStartTLS); err != nil {
		log.Printf("failed to register StartTLS handler: %v", err)
	}
	if tlsCfg != nil {
		log.Println("StartTLS is ENABLED (certs found)")
	} else {
		log.Println("StartTLS is DISABLED (no certs found)")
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
		log.Printf("bind parse error: %v", err)
		return
	}
	user := m.UserName
	pass := m.Password

	// admin (demo-only)
	if user == "cn=admin,dc=example,dc=com" && string(pass) == "adminpass" {
		resp.SetResultCode(gldap.ResultSuccess)
		log.Printf("bind success user=%q (admin)", user)
		return
	}
	// user bind: compare against userPassword (demo: plaintext allowed)
	if attrs, ok := mem[user]; ok {
		if checkPassword(attrs["userpassword"], string(pass)) {
			resp.SetResultCode(gldap.ResultSuccess)
			log.Printf("bind success user=%q", user)
			return
		}
	}
	log.Printf("bind failed user=%q", user)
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
		log.Printf("search parse error: %v", err)
		done.SetResultCode(gldap.ResultOperationsError)
		return
	}

	base := m.BaseDN
	scope := m.Scope         // 0: BaseObj, 1: SingleLevel, 2: WholeSubtree
	filter := m.Filter       // e.g. (uid=alice)
	attrsReq := m.Attributes // requested attributes

	var count int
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
		count++
	}
	done.SetResultCode(gldap.ResultSuccess)
	log.Printf("search base=%q scope=%d filter=%q attrs=%v results=%d", base, scope, filter, attrsReq, count)
}

func inScope(dn, base string, scope gldap.Scope) bool {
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
	resp := r.NewResponse(gldap.WithApplicationCode(gldap.ApplicationAddResponse), gldap.WithResponseCode(gldap.ResultOperationsError))
	defer w.Write(resp)

	msg, err := r.GetAddMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	dn := msg.DN
	if !underPeople(dn) {
		resp.SetResultCode(gldap.ResultInsufficientAccessRights)
		log.Printf("add denied dn=%q reason=outside people subtree", dn)
		return
	}
	if _, ok := mem[dn]; ok {
		resp.SetResultCode(gldap.ResultEntryAlreadyExists)
		log.Printf("add conflict dn=%q", dn)
		return
	}
	entry := Entry{}
	for _, a := range msg.Attributes {
		entry[strings.ToLower(a.Type)] = append([]string{}, a.Vals...)
	}
	mem[dn] = entry
	resp.SetResultCode(gldap.ResultSuccess)
	log.Printf("add success dn=%q objectClass=%v", dn, entry["objectclass"])
}

// Modify
func modifyHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewModifyResponse(gldap.WithResponseCode(gldap.ResultOperationsError))
	defer w.Write(resp)

	msg, err := r.GetModifyMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	dn := msg.DN
	if !underPeople(dn) {
		resp.SetResultCode(gldap.ResultInsufficientAccessRights)
		log.Printf("modify denied dn=%q reason=outside people subtree", dn)
		return
	}
	e, ok := mem[dn]
	if !ok {
		resp.SetResultCode(gldap.ResultNoSuchObject)
		log.Printf("modify miss dn=%q", dn)
		return
	}
	for _, ch := range msg.Changes {
		attr := strings.ToLower(ch.Modification.Type)
		switch ch.Operation {
		case gldap.AddAttribute:
			e[attr] = append(e[attr], ch.Modification.Vals...)
		case gldap.DeleteAttribute:
			if len(ch.Modification.Vals) == 0 {
				delete(e, attr)
			} else {
				e[attr] = diff(e[attr], ch.Modification.Vals)
			}
		case gldap.ReplaceAttribute:
			e[attr] = append([]string{}, ch.Modification.Vals...)
		}
	}
	resp.SetResultCode(gldap.ResultSuccess)
	log.Printf("modify success dn=%q", dn)
}

// Delete
func deleteHandler(w *gldap.ResponseWriter, r *gldap.Request) {
	resp := r.NewResponse(gldap.WithApplicationCode(gldap.ApplicationDelResponse), gldap.WithResponseCode(gldap.ResultOperationsError))
	defer w.Write(resp)

	msg, err := r.GetDeleteMessage()
	if err != nil {
		resp.SetResultCode(gldap.ResultOperationsError)
		return
	}
	if !underPeople(msg.DN) {
		resp.SetResultCode(gldap.ResultInsufficientAccessRights)
		log.Printf("delete denied dn=%q reason=outside people subtree", msg.DN)
		return
	}
	if _, ok := mem[msg.DN]; !ok {
		resp.SetResultCode(gldap.ResultNoSuchObject)
		log.Printf("delete miss dn=%q", msg.DN)
		return
	}
	delete(mem, msg.DN)
	resp.SetResultCode(gldap.ResultSuccess)
	log.Printf("delete success dn=%q", msg.DN)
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

// helpers
func underPeople(dn string) bool {
	// allow operations only under people subtree for demo ACLs
	suffix := ",ou=people,dc=example,dc=com"
	return strings.HasSuffix(strings.ToLower(","+dn), strings.ToLower(suffix)) || equalDN(dn, "ou=people,dc=example,dc=com")
}

// pretty print util (unused for now)
func kv(k string, v any) string { return fmt.Sprintf("%s=%v", k, v) }

// StartTLS handler
func startTLSHandler(tlsCfg *tls.Config) func(*gldap.ResponseWriter, *gldap.Request) {
	return func(w *gldap.ResponseWriter, r *gldap.Request) {
		resp := r.NewExtendedResponse(gldap.WithResponseCode(gldap.ResultOperationsError))
		defer w.Write(resp)
		if tlsCfg == nil {
			resp.SetResultCode(gldap.ResultTLSNotSupported)
			return
		}
		if err := r.StartTLS(tlsCfg); err != nil {
			log.Printf("StartTLS handshake error: %v", err)
			resp.SetResultCode(gldap.ResultOperationsError)
			return
		}
		resp.SetResultCode(gldap.ResultSuccess)
		log.Println("StartTLS negotiated")
	}
}
