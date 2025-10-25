package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"os"

	"github.com/go-ldap/ldap/v3"
)

func main() {
	log.Println("mini-ldap client starting...")

	// 1) connect (plaintext; StartTLS optional later)
	l, err := ldap.DialURL("ldap://127.0.0.1:10389")
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer l.Close()

	// Optional: StartTLS (demo: insecure). Enable via env MINILDAP_STARTTLS=1
	if os.Getenv("MINILDAP_STARTTLS") == "1" || os.Getenv("MINILDAP_STARTTLS") == "true" {
		if err := l.StartTLS(&tls.Config{InsecureSkipVerify: true}); err != nil {
			log.Printf("StartTLS not enabled or failed (continuing plaintext): %v", err)
		}
	}

	// 2) Admin Bind
	if err := l.Bind("cn=admin,dc=example,dc=com", "adminpass"); err != nil {
		log.Fatalf("admin bind: %v", err)
	}

	// 3) Search: list users under people
	sr, err := l.Search(&ldap.SearchRequest{
		BaseDN:     "ou=people,dc=example,dc=com",
		Scope:      ldap.ScopeWholeSubtree,
		Filter:     "(objectClass=inetOrgPerson)",
		Attributes: []string{"uid", "cn", "mail"},
	})
	if err != nil {
		log.Fatalf("search: %v", err)
	}
	for _, e := range sr.Entries {
		fmt.Printf("DN=%s uid=%s cn=%s mail=%s\n", e.DN, e.GetAttributeValue("uid"), e.GetAttributeValue("cn"), e.GetAttributeValue("mail"))
	}

	// 4) Add: create a new user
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

	// 5) Modify: update mail
	mod := ldap.NewModifyRequest("uid=carol,ou=people,dc=example,dc=com", nil)
	mod.Replace("mail", []string{"carol@new.example.com"})
	if err := l.Modify(mod); err != nil {
		log.Fatalf("modify: %v", err)
	}

	// 6) Delete the user
	if err := l.Del(ldap.NewDelRequest("uid=carol,ou=people,dc=example,dc=com", nil)); err != nil {
		log.Fatalf("delete: %v", err)
	}

	// 7) User flow: Bind as alice and Search own entry
	if err := l.Bind("uid=alice,ou=people,dc=example,dc=com", "password123"); err != nil {
		log.Fatalf("user bind: %v", err)
	}
	usr, err := l.Search(&ldap.SearchRequest{
		BaseDN:     "ou=people,dc=example,dc=com",
		Scope:      ldap.ScopeWholeSubtree,
		Filter:     "(uid=alice)",
		Attributes: []string{"uid", "cn", "mail"},
	})
	if err != nil {
		log.Fatalf("user search: %v", err)
	}
	for _, e := range usr.Entries {
		fmt.Printf("[user] DN=%s uid=%s cn=%s mail=%s\n", e.DN, e.GetAttributeValue("uid"), e.GetAttributeValue("cn"), e.GetAttributeValue("mail"))
	}

	log.Println("mini-ldap client done.")
}
