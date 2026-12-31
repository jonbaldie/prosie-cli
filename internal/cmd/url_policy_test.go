package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthRejectsUnsafeAPIURL(t *testing.T) {
	for _, api := range []string{"http://example.test", "http://localhost.example.test", "ftp://localhost", "https://user@example.test", "//example.test"} {
		t.Run(api, func(t *testing.T) {
			t.Setenv("PROSIE_API_URL", api)
			t.Setenv("PROSIE_API_TOKEN", "sample")
			transport := deleteTransport(func(*http.Request) (*http.Response, error) {
				t.Error("request reached the transport")
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}"))}, nil
			})
			root, _, stderr := newTestRootCmd(filepath.Join(t.TempDir(), "config.json"), &http.Client{Transport: transport})
			if code := root.Execute([]string{"auth", "status"}); code != 1 || !strings.Contains(stderr.String(), "HTTPS") {
				t.Fatalf("exit=%d stderr=%q", code, stderr.String())
			}
		})
	}
}

func TestDeviceLoginRejectsUnsafeURL(t *testing.T) {
	for _, target := range []string{"--args", "file:///example", "https://other.example/approve", "http://127.0.0.1:1/approve", "http://user@localhost/approve"} {
		t.Run(target, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/oauth/device/code" {
					t.Error("unexpected polling")
					http.Error(w, "denied", 400)
					return
				}
				fmt.Fprintf(w, `{"device_code":"example","user_code":"AB","verification_uri_complete":%q,"interval":1}`, target)
			}))
			defer server.Close()
			t.Setenv("PROSIE_API_URL", server.URL)
			root, out, stderr := newTestRootCmd(filepath.Join(t.TempDir(), "config.json"), server.Client())
			root.BrowserOpener = func(string) error { t.Fatal("browser opened"); return nil }
			if code := root.Execute([]string{"auth", "login", "--json"}); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "verification URL") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
			}
		})
	}
}
