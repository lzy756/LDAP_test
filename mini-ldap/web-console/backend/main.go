package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-ldap/ldap/v3"
)

const (
	ldapServer  = "127.0.0.1:10389" // Target LDAP server
	defaultPort = ":8080"
)

// -- Structs for JSON handling --

type LoginRequest struct {
	DN       string `json:"dn"`
	Password string `json:"password"`
}

type SearchResponse struct {
	Entries []Entry `json:"entries"`
}

type Entry struct {
	DN         string              `json:"dn"`
	Attributes map[string][]string `json:"attributes"`
}

type AddRequest struct {
	DN         string              `json:"dn"`
	Attributes map[string][]string `json:"attributes"`
}

type ModifyRequest struct {
	DN      string   `json:"dn"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Operation string   `json:"operation"` // "add", "delete", "replace"
	Attribute string   `json:"attribute"`
	Values    []string `json:"values"`
}

type SimpleResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// -- Helpers --

func getLDAPConn(dn, password string) (*ldap.Conn, error) {
	// 1. Connect
	l, err := ldap.DialURL(fmt.Sprintf("ldap://%s", ldapServer))
	if err != nil {
		return nil, fmt.Errorf("dial error: %v", err)
	}

	// 2. StartTLS (optional, based on env, similar to existing client)
	if os.Getenv("MINILDAP_STARTTLS") == "1" || os.Getenv("MINILDAP_STARTTLS") == "true" {
		if err := l.StartTLS(&tls.Config{InsecureSkipVerify: true}); err != nil {
			log.Printf("StartTLS failed: %v", err)
		}
	}

	// 3. Bind
	if err := l.Bind(dn, password); err != nil {
		l.Close()
		return nil, fmt.Errorf("bind error: %v", err)
	}

	return l, nil
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, SimpleResponse{Success: false, Message: msg})
}

// -- Middleware --

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // For development
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Ldap-Dn, X-Ldap-Password")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// -- Handlers --

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	l, err := getLDAPConn(req.DN, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	l.Close()

	writeJSON(w, http.StatusOK, SimpleResponse{Success: true, Message: "Bind successful"})
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	dn := r.Header.Get("X-Ldap-Dn")
	pass := r.Header.Get("X-Ldap-Password")

	l, err := getLDAPConn(dn, pass)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "LDAP connection failed: "+err.Error())
		return
	}
	defer l.Close()

	base := r.URL.Query().Get("base")
	filter := r.URL.Query().Get("filter")
	if base == "" {
		base = "ou=people,dc=example,dc=com" // default
	}
	if filter == "" {
		filter = "(objectClass=*)"
	}

	searchReq := ldap.NewSearchRequest(
		base,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		filter,
		[]string{}, // all attributes
		nil,
	)

	sr, err := l.Search(searchReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Search failed: "+err.Error())
		return
	}

	res := SearchResponse{Entries: make([]Entry, 0)}
	for _, e := range sr.Entries {
		attrs := make(map[string][]string)
		for _, a := range e.Attributes {
			attrs[a.Name] = a.Values
		}
		res.Entries = append(res.Entries, Entry{DN: e.DN, Attributes: attrs})
	}

	writeJSON(w, http.StatusOK, res)
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	dn := r.Header.Get("X-Ldap-Dn")
	pass := r.Header.Get("X-Ldap-Password")

	var req AddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid body")
		return
	}

	l, err := getLDAPConn(dn, pass)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "LDAP connection failed: "+err.Error())
		return
	}
	defer l.Close()

	addReq := ldap.NewAddRequest(req.DN, nil)
	for k, vals := range req.Attributes {
		addReq.Attribute(k, vals)
	}

	if err := l.Add(addReq); err != nil {
		writeError(w, http.StatusInternalServerError, "Add failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SimpleResponse{Success: true})
}

func modifyHandler(w http.ResponseWriter, r *http.Request) {
	dn := r.Header.Get("X-Ldap-Dn")
	pass := r.Header.Get("X-Ldap-Password")

	var req ModifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid body")
		return
	}

	l, err := getLDAPConn(dn, pass)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "LDAP connection failed: "+err.Error())
		return
	}
	defer l.Close()

	modReq := ldap.NewModifyRequest(req.DN, nil)
	for _, c := range req.Changes {
		switch strings.ToLower(c.Operation) {
		case "add":
			modReq.Add(c.Attribute, c.Values)
		case "delete":
			modReq.Delete(c.Attribute, c.Values)
		case "replace":
			modReq.Replace(c.Attribute, c.Values)
		}
	}

	if err := l.Modify(modReq); err != nil {
		writeError(w, http.StatusInternalServerError, "Modify failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SimpleResponse{Success: true})
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	dn := r.Header.Get("X-Ldap-Dn")
	pass := r.Header.Get("X-Ldap-Password")
	targetDN := r.URL.Query().Get("dn")

	if targetDN == "" {
		writeError(w, http.StatusBadRequest, "Missing 'dn' query parameter")
		return
	}

	l, err := getLDAPConn(dn, pass)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "LDAP connection failed: "+err.Error())
		return
	}
	defer l.Close()

	delReq := ldap.NewDelRequest(targetDN, nil)
	if err := l.Del(delReq); err != nil {
		writeError(w, http.StatusInternalServerError, "Delete failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, SimpleResponse{Success: true})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/login", loginHandler)   // POST
	mux.HandleFunc("/api/search", searchHandler) // GET
	mux.HandleFunc("/api/add", addHandler)       // POST
	mux.HandleFunc("/api/modify", modifyHandler) // POST (using POST for simplicity instead of PUT)
	mux.HandleFunc("/api/delete", deleteHandler) // DELETE

	log.Printf("Gateway listening on %s", defaultPort)
	if err := http.ListenAndServe(defaultPort, corsMiddleware(mux)); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
