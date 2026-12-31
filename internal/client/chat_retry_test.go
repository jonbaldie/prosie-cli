package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRetryConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.EscapedPath() != "/api/conversations/42/retry" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"data":{"message":{"id":9,"role":"assistant","content":"Try again"},"model":"test-model","usage":{"total_tokens":5}}}`)
	}))
	defer server.Close()
	cli := New(server.URL, "token", server.Client())
	got, err := cli.Conversations().RetryConversation(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if got.Message == nil || got.Message.Content != "Try again" || got.Model != "test-model" || got.Usage.TotalTokens != 5 {
		t.Fatalf("unexpected response %+v", got)
	}
}
