package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jonbaldie/prosie-cli/internal/config"
)

func TestLogoutRevokesOnlySavedToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if _, err := os.Stat(path); err != nil || r.Method != "DELETE" || r.URL.RequestURI() != "/api/tokens/current" || r.Header.Get("Authorization") != "Bearer saved" {
			t.Error("expected saved credentials and a current-token DELETE before local removal")
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	if err := config.Save(path, &config.Config{ApiURL: server.URL, Token: "saved"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PROSIE_API_URL", "http://127.0.0.1:1")
	t.Setenv("PROSIE_API_TOKEN", "environment")
	for range 2 {
		root, out, stderr := newTestRootCmd(path, server.Client())
		if code := root.Execute([]string{"auth", "logout", "--json"}); code != 0 || stderr.Len() != 0 || !strings.Contains(out.String(), "logged_out") {
			t.Fatalf("code=%d out=%s err=%s", code, out, stderr)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) || calls.Load() != 1 {
		t.Fatalf("calls=%d stat=%v", calls.Load(), err)
	}
}

func TestLogoutClearsConfigOnRevokeFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "secret-value", 503) }))
	defer server.Close()
	for _, offline := range []bool{false, true} {
		if offline {
			server.Close()
		}
		if err := config.Save(path, &config.Config{ApiURL: server.URL, Token: "secret-value"}); err != nil {
			t.Fatal(err)
		}
		root, out, stderr := newTestRootCmd(path, server.Client())
		code := root.Execute([]string{"auth", "logout", "--json"})
		if _, err := os.Stat(path); !os.IsNotExist(err) || code != 0 || !strings.Contains(stderr.String(), "revoke") || !strings.Contains(out.String(), "local_only") || strings.Contains(out.String()+stderr.String(), "secret-value") {
			t.Fatalf("code=%d stat=%v out=%s err=%s", code, err, out, stderr)
		}
	}
}

func TestLogoutRequiresConfirmation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer server.Close()
	for _, data := range []string{"{", `{"token":"saved","api_url":"` + server.URL + `"}`} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		root, out, stderr := newTestRootCmd(path, server.Client())
		code := root.Execute([]string{"auth", "logout"})
		if _, err := os.Stat(path); !os.IsNotExist(err) || code != 0 || !strings.Contains(stderr.String(), "revoke") || !strings.Contains(out.String(), "locally") {
			t.Fatalf("code=%d stat=%v out=%s err=%s", code, err, out, stderr)
		}
	}
}

func TestLogoutReportsRevokeWhenClearFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := os.Rename(path, path+".old"); err != nil {
			t.Error(err)
		}
		if err := os.Symlink(path, path); err != nil {
			t.Error(err)
		}
		w.WriteHeader(204)
	}))
	defer server.Close()
	if err := config.Save(path, &config.Config{ApiURL: server.URL, Token: "saved"}); err != nil {
		t.Fatal(err)
	}
	root, out, stderr := newTestRootCmd(path, server.Client())
	if code := root.Execute([]string{"auth", "logout"}); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "revoked") {
		t.Fatalf("code=%d out=%s err=%s", code, out, stderr)
	}
}

func TestLogoutDoesNotFollowRedirects(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method == http.MethodDelete {
			http.Redirect(w, r, "/unrelated", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(path, &config.Config{ApiURL: server.URL, Token: "saved"}); err != nil {
		t.Fatal(err)
	}
	root, out, stderr := newTestRootCmd(path, server.Client())
	if code := root.Execute([]string{"auth", "logout", "--json"}); code != 0 || calls.Load() != 1 || !strings.Contains(out.String(), "local_only") || !strings.Contains(stderr.String(), "revoke") {
		t.Fatalf("code=%d calls=%d out=%s err=%s", code, calls.Load(), out, stderr)
	}
}
