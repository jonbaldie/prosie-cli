package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestCrossOriginRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("redirect reached another port: method=%s authorization=%t body=%t", r.Method, r.Header.Get("Authorization") != "", r.ContentLength > 0)
		http.Error(w, "wrong origin", 403)
	}))
	defer target.Close()
	for _, tc := range []struct {
		name   string
		status int
		args   []string
	}{
		{"GET", 302, []string{"auth", "status"}},
		{"POST", 307, []string{"book", "create", "--title", "Demo"}},
		{"stream", 307, []string{"generate", "continue", "1"}},
		{"download", 302, []string{"book", "export", "1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") == "" {
					t.Error("missing authorization at API")
				}
				http.Redirect(w, r, target.URL, tc.status)
			}))
			defer source.Close()
			t.Setenv("PROSIE_API_URL", source.URL)
			t.Setenv("PROSIE_API_TOKEN", "sample")
			var injected *http.Client
			if tc.name == "stream" {
				injected = source.Client()
			}
			root, _, stderr := newTestRootCmd(filepath.Join(t.TempDir(), "config.json"), injected)
			if code := root.Execute(tc.args); code != 1 || !strings.Contains(stderr.String(), "redirect") {
				t.Fatalf("exit=%d stderr=%q", code, stderr.String())
			}
		})
	}
}

func TestSameOriginRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/user" {
			http.Redirect(w, r, "/profile", 302)
			return
		}
		if r.URL.Path != "/profile" || r.Header.Get("Authorization") == "" {
			t.Error("missing authenticated profile request")
		}
		fmt.Fprint(w, `{"id":1,"name":"Demo"}`)
	}))
	defer server.Close()
	t.Setenv("PROSIE_API_URL", server.URL)
	t.Setenv("PROSIE_API_TOKEN", "sample")
	root, out, stderr := newTestRootCmd(filepath.Join(t.TempDir(), "config.json"), server.Client())
	if code := root.Execute([]string{"auth", "status"}); code != 0 || !strings.Contains(out.String(), "Demo") || stderr.Len() != 0 {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
	}
}
