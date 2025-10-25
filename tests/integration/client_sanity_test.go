package integration

import (
	"bytes"
	"context"
	"net"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestClientSanity(t *testing.T) {
	root := repoRoot(t)
	serverDir := filepath.Join(root, "mini-ldap", "server")
	clientDir := filepath.Join(root, "mini-ldap", "client")

	// 1) start server: go run .
	srv := exec.Command("go", "run", ".")
	srv.Dir = serverDir
	var srvOut bytes.Buffer
	srv.Stdout = &srvOut
	srv.Stderr = &srvOut
	if err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer func() {
		_ = srv.Process.Kill()
		_ = srv.Wait()
	}()

	// 2) wait port ready
	if err := waitTCP("127.0.0.1:10389", 10*time.Second); err != nil {
		t.Fatalf("server not ready: %v\noutput:\n%s", err, srvOut.String())
	}

	// 3) run client: go run .
	cli := exec.Command("go", "run", ".")
	cli.Dir = clientDir
	var cliOut bytes.Buffer
	cli.Stdout = &cliOut
	cli.Stderr = &cliOut
	if err := cli.Run(); err != nil {
		t.Fatalf("client failed: %v\nclient output:\n%s\nserver output so far:\n%s", err, cliOut.String(), srvOut.String())
	}
}

func waitTCP(addr string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func repoRoot(t *testing.T) string {
	// tests are executed from tests/integration, go test sets working dir accordingly
	wd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	// working dir is tests/integration -> repo root is two levels up
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}
