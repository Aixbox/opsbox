package cliapp

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(suite *testing.M) {
	if len(os.Args) != 2 || os.Args[1] != "--from-cli" || os.Getenv("OPSBOX_TEST_DESKTOP") != "1" {
		os.Exit(suite.Run())
	}
	base, err := os.UserConfigDir()
	if err != nil {
		os.Exit(1)
	}
	ready := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/healthz" {
			fmt.Fprint(writer, `{"app":"opsbox","status":"ok"}`)
			ready <- struct{}{}
		}
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port
	if os.WriteFile(filepath.Join(base, "opsbox", "server.json"), fmt.Appendf(nil, `{"port":%d}`, port), 0o600) != nil {
		os.Exit(1)
	}
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
	}
}

func TestDesktopLaunch(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(key, dir)
	}
	t.Setenv("OPSBOX_TEST_DESKTOP", "1")
	t.Setenv("OPSBOX_APP", "")
	base, err := os.UserConfigDir()
	if err != nil || !filepath.IsLocal(mustRelative(t, dir, base)) {
		t.Fatal("expected isolated config directory")
	}
	path := filepath.Join(base, "opsbox")
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "desktop.path"), []byte(executable), 0o600); err != nil {
		t.Fatal(err)
	}
	app, err := desktopPath()
	if err != nil || app != executable {
		t.Fatalf("desktop path %q: %v", app, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	address, err := startDesktop(ctx, app)
	if err != nil || readDiscoveryPort() == 0 || address != fmt.Sprintf("http://127.0.0.1:%d", readDiscoveryPort()) {
		t.Fatalf("launch: %q %v", address, err)
	}
	t.Setenv("OPSBOX_APP", "relative.exe")
	if _, err := desktopPath(); err == nil {
		t.Fatal("relative launch path accepted")
	}
	t.Setenv("OPSBOX_URL", "http://127.0.0.1:1")
	client, err := NewClient(ctx, "http://127.0.0.1:2/")
	if err != nil || client.BaseURL != "http://127.0.0.1:2" {
		t.Fatalf("explicit URL: %+v %v", client, err)
	}
}

func mustRelative(t *testing.T, dir, path string) string {
	t.Helper()
	result, err := filepath.Rel(dir, path)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
