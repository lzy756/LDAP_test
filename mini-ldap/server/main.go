package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

// TODO: wire LDAP server, router, and handlers (Bind/Search/Add/Modify/Delete)
// Handlers will be implemented in US1/US2/US3 phases per tasks.md

func main() {
	log.Println("mini-ldap server starting (skeleton)...")

	// Placeholder for server bootstrap
	// - load LDIF
	// - create server + router
	// - register handlers
	// - (optional) TLS config

	// Graceful shutdown stub
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	log.Println("mini-ldap server stopping...")
}
