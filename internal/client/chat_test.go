package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestListConversations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/1/conversations" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"id":              101,
					"story_id":        1,
					"title":           "Plot discussion",
					"fidelity":        "summary",
					"expires_in_days": 30,
					"updated_at":      "2026-09-13T12:00:00Z",
				},
				{
					"id":              102,
					"story_id":        1,
					"title":           nil,
					"fidelity":        "verbatim",
					"expires_in_days": 15,
					"updated_at":      "2026-09-13T13:00:00Z",
				},
			},
		})
	}))
	defer server.Close()

	cli := New(server.URL, "test-token", server.Client())
	convs, err := cli.Conversations().ListConversations(context.Background(), "1")
	if err != nil {
		t.Fatalf("ListConversations returned error: %v", err)
	}

	if len(convs) != 2 {
		t.Fatalf("expected 2 conversations, got %d", len(convs))
	}

	if convs[0].ID != 101 || *convs[0].Title != "Plot discussion" {
		t.Fatalf("unexpected conversation 0: %+v", convs[0])
	}
	if convs[0].DisplayTitle() != "Plot discussion" {
		t.Fatalf("unexpected DisplayTitle: %q", convs[0].DisplayTitle())
	}
	if convs[1].DisplayTitle() != "Conversation 102" {
		t.Fatalf("unexpected DisplayTitle for nil title: %q", convs[1].DisplayTitle())
	}
}

func TestListConversations_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().ListConversations(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "book ID is required") {
		t.Fatalf("expected book ID is required, got %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "Story not found."})
	}))
	defer server.Close()

	cli = New(server.URL, "token", server.Client())
	_, err = cli.Conversations().ListConversations(context.Background(), "999")
	if err == nil || !strings.Contains(err.Error(), "Story not found") {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestGetConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/conversations/42" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":              42,
				"story_id":        7,
				"title":           "Character Arc Discussion",
				"fidelity":        "summary",
				"model":           "openai/gpt-5.6-luna",
				"expires_in_days": 28,
				"messages": []map[string]any{
					{
						"id":              1,
						"conversation_id": 42,
						"role":            "user",
						"content":         "What motivates Dax?",
					},
					{
						"id":              2,
						"conversation_id": 42,
						"role":            "assistant",
						"content":         "Dax is seeking revenge for his lost crew.",
					},
				},
				"created_at": "2026-09-13T10:00:00Z",
				"updated_at": "2026-09-13T10:05:00Z",
			},
		})
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	conv, err := cli.Conversations().GetConversation(context.Background(), "42")
	if err != nil {
		t.Fatalf("GetConversation returned error: %v", err)
	}

	if conv.ID != 42 || conv.StoryID != 7 {
		t.Fatalf("unexpected conversation: %+v", conv)
	}
	if len(conv.Messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(conv.Messages))
	}
	if conv.Messages[0].Content != "What motivates Dax?" {
		t.Fatalf("unexpected message 0 content: %q", conv.Messages[0].Content)
	}
	if conv.Messages[1].Role != "assistant" {
		t.Fatalf("unexpected message 1 role: %q", conv.Messages[1].Role)
	}
}

func TestGetConversation_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().GetConversation(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "conversation ID is required") {
		t.Fatalf("expected conversation ID is required, got %v", err)
	}
}

func TestCreateConversation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/5/conversations" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}

		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		title, _ := body["title"].(string)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         88,
				"story_id":   5,
				"title":      title,
				"fidelity":   "summary",
				"created_at": "2026-09-13T15:00:00Z",
			},
		})
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	conv, err := cli.Conversations().CreateConversation(context.Background(), "5", "Worldbuilding lore")
	if err != nil {
		t.Fatalf("CreateConversation returned error: %v", err)
	}

	if conv.ID != 88 || conv.StoryID != 5 || *conv.Title != "Worldbuilding lore" {
		t.Fatalf("unexpected created conversation: %+v", conv)
	}
}

func TestCreateConversation_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().CreateConversation(context.Background(), "", "Title")
	if err == nil || !strings.Contains(err.Error(), "book ID is required") {
		t.Fatalf("expected book ID is required, got %v", err)
	}
}

func TestDeleteConversation(t *testing.T) {
	deleted := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/conversations/55" && r.Method == http.MethodDelete {
			deleted = true
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	err := cli.Conversations().DeleteConversation(context.Background(), "55")
	if err != nil {
		t.Fatalf("DeleteConversation returned error: %v", err)
	}
	if !deleted {
		t.Fatalf("expected conversation to be deleted")
	}
}

func TestDeleteConversation_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	err := cli.Conversations().DeleteConversation(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "conversation ID is required") {
		t.Fatalf("expected conversation ID is required, got %v", err)
	}
}

func TestExportConversation(t *testing.T) {
	expectedJSON := `{"version":1,"title":"Exported Discussion","fidelity":"summary","messages":[{"role":"user","content":"Hello"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/conversations/12/export" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, expectedJSON)
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	data, err := cli.Conversations().ExportConversation(context.Background(), "12")
	if err != nil {
		t.Fatalf("ExportConversation returned error: %v", err)
	}
	if string(data) != expectedJSON {
		t.Fatalf("unexpected export data: %s", string(data))
	}
}

func TestExportConversation_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().ExportConversation(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "conversation ID is required") {
		t.Fatalf("expected conversation ID is required, got %v", err)
	}
}

func TestImportConversation(t *testing.T) {
	exportContent := `{"version":1,"title":"Imported Thread","fidelity":"summary","messages":[{"role":"user","content":"Past question"}]}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/9/conversations/import" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		_ = r.ParseMultipartForm(10 << 20)
		file, header, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()
		fileBytes, _ := io.ReadAll(file)
		if string(fileBytes) != exportContent {
			t.Errorf("unexpected file content: %s", string(fileBytes))
		}
		if header.Filename != "chat-thread.json" {
			t.Errorf("unexpected filename: %s", header.Filename)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         150,
				"story_id":   9,
				"title":      "Imported Thread",
				"fidelity":   "summary",
				"created_at": "2026-09-13T16:00:00Z",
			},
		})
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	conv, err := cli.Conversations().ImportConversation(context.Background(), "9", UploadFile{Filename: "chat-thread.json", Reader: strings.NewReader(exportContent)})
	if err != nil {
		t.Fatalf("ImportConversation returned error: %v", err)
	}

	if conv.ID != 150 || *conv.Title != "Imported Thread" {
		t.Fatalf("unexpected imported conversation: %+v", conv)
	}
}

func TestImportConversation_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().ImportConversation(context.Background(), "", UploadFile{Filename: "chat.json", Reader: strings.NewReader("{}")})
	if err == nil || !strings.Contains(err.Error(), "book ID is required") {
		t.Fatalf("expected book ID is required, got %v", err)
	}
}

func TestSendChatMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/conversations/33/messages" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}

		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		if body["content"] != "How does the engine work?" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"message": map[string]any{
					"id":              201,
					"conversation_id": 33,
					"role":            "assistant",
					"content":         "The engine runs on dark matter siphon coils.",
				},
				"model": "openai/gpt-5.6-luna",
				"usage": map[string]any{
					"prompt_tokens":     80,
					"completion_tokens": 15,
					"total_tokens":      95,
				},
			},
		})
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	resp, err := cli.Conversations().SendChatMessage(context.Background(), "33", "How does the engine work?")
	if err != nil {
		t.Fatalf("SendChatMessage returned error: %v", err)
	}

	if resp.Message == nil || resp.Message.Content != "The engine runs on dark matter siphon coils." {
		t.Fatalf("unexpected message content: %+v", resp.Message)
	}
	if resp.Model != "openai/gpt-5.6-luna" {
		t.Fatalf("unexpected model: %s", resp.Model)
	}
	if resp.Usage.TotalTokens != 95 {
		t.Fatalf("unexpected total tokens: %d", resp.Usage.TotalTokens)
	}
}

func TestSendChatMessage_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().SendChatMessage(context.Background(), "", "Hello")
	if err == nil || !strings.Contains(err.Error(), "conversation ID is required") {
		t.Fatalf("expected conversation ID is required, got %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "LLM provider error."})
	}))
	defer server.Close()

	cli = New(server.URL, "token", server.Client())
	_, err = cli.Conversations().SendChatMessage(context.Background(), "33", "Hello")
	if err == nil || !strings.Contains(err.Error(), "LLM provider error") {
		t.Fatalf("expected LLM provider error, got %v", err)
	}
}

func TestStreamChatMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/conversations/44/messages/stream" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatalf("expected ResponseWriter to be Flusher")
		}

		_, _ = fmt.Fprintf(w, "event: delta\ndata: {\"delta\":\"The \"}\n\n")
		flusher.Flush()
		_, _ = fmt.Fprintf(w, "event: delta\ndata: {\"delta\":\"stars \"}\n\n")
		flusher.Flush()
		_, _ = fmt.Fprintf(w, "event: delta\ndata: {\"delta\":\"align.\"}\n\n")
		flusher.Flush()
		_, _ = fmt.Fprintf(w, "event: done\ndata: {\"message\":{\"id\":301,\"role\":\"assistant\",\"content\":\"The stars align.\"},\"model\":\"openai/gpt-5.6-luna\",\"usage\":{\"prompt_tokens\":50,\"completion_tokens\":4,\"total_tokens\":54}}\n\n")
		flusher.Flush()
	}))
	defer server.Close()

	cli := New(server.URL, "token", server.Client())
	var receivedTokens []string
	resp, err := cli.Conversations().StreamChatMessage(context.Background(), "44", "Look up", func(token string) {
		receivedTokens = append(receivedTokens, token)
	})
	if err != nil {
		t.Fatalf("StreamChatMessage returned error: %v", err)
	}

	joined := strings.Join(receivedTokens, "")
	if joined != "The stars align." {
		t.Fatalf("expected streamed text 'The stars align.', got %q", joined)
	}
	if resp.Message == nil || resp.Message.Content != "The stars align." {
		t.Fatalf("unexpected done message: %+v", resp.Message)
	}
	if resp.Usage.TotalTokens != 54 {
		t.Fatalf("unexpected tokens: %d", resp.Usage.TotalTokens)
	}
}

func TestStreamChatMessage_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatalf("expected ResponseWriter to be Flusher")
		}

		_, _ = fmt.Fprintf(w, "event: delta\ndata: {\"delta\":\"Start...\"}\n\n")
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cli := New(server.URL, "token", server.Client())
	errCh := make(chan error, 1)
	go func() {
		_, err := cli.Conversations().StreamChatMessage(ctx, "44", "Stop me", func(string) {
			cancel()
		})
		errCh <- err
	}()

	select {
	case err := <-errCh:
		if err == nil || (err != context.Canceled && !strings.Contains(err.Error(), "context canceled")) {
			t.Fatalf("expected context cancellation error, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("StreamChatMessage did not stop after context cancellation")
	}
}

func TestChatRequestDeadlines(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatalf("expected ResponseWriter to be Flusher")
		}
		flusher.Flush()
		time.Sleep(100 * time.Millisecond)
		_, _ = fmt.Fprint(w, `{"data":{"message":{"role":"assistant","content":"Too late"}}}`)
	}))
	defer server.Close()

	httpClient := server.Client()
	httpClient.Timeout = 50 * time.Millisecond
	cli := New(server.URL, "token", httpClient)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := cli.Conversations().SendChatMessage(ctx, "44", "Wait")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected caller deadline, got %v", err)
	}

	// A regular request on the same client still has the configured timeout.
	_, err = cli.Conversations().GetConversation(context.Background(), "44")
	if err == nil || !strings.Contains(err.Error(), "Client.Timeout") {
		t.Fatalf("expected client timeout, got %v", err)
	}
}

func TestStreamChatMessage_Errors(t *testing.T) {
	cli := New("http://localhost:1", "token", nil)
	_, err := cli.Conversations().StreamChatMessage(context.Background(), "", "Hello", nil)
	if err == nil || !strings.Contains(err.Error(), "conversation ID is required") {
		t.Fatalf("expected conversation ID is required, got %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "event: error\ndata: {\"message\":\"Rate limit exceeded.\"}\n\n")
	}))
	defer server.Close()

	cli = New(server.URL, "token", server.Client())
	_, err = cli.Conversations().StreamChatMessage(context.Background(), "44", "Hello", nil)
	if err == nil || !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Fatalf("expected rate limit error, got %v", err)
	}
}

// TestConversationIDsAreEscaped verifies every conversation endpoint escapes a
// user-supplied ID containing "/" and "?" instead of letting it split the path
// or add a query parameter (issue #11).
func TestConversationIDsAreEscaped(t *testing.T) {
	const rawID = "1/foo?x=1"
	const wantPath = "/api/conversations/1%2Ffoo%3Fx=1"

	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		if r.URL.RawQuery != "" {
			gotPath += "?" + r.URL.RawQuery
		}
		if strings.HasSuffix(r.URL.Path, "/messages/stream") {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: done\ndata: {\"message\":{\"role\":\"assistant\",\"content\":\"ok\"}}\n\n"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/conversations") && r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"data":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"id":1}}`))
	}))
	defer server.Close()

	cli := New(server.URL, "test-token", server.Client())

	if _, err := cli.Conversations().GetConversation(context.Background(), rawID); err != nil {
		t.Fatalf("GetConversation returned error: %v", err)
	}
	if gotPath != wantPath {
		t.Fatalf("GetConversation: got path %q, want %q", gotPath, wantPath)
	}

	if err := cli.Conversations().DeleteConversation(context.Background(), rawID); err != nil {
		t.Fatalf("DeleteConversation returned error: %v", err)
	}
	if gotPath != wantPath {
		t.Fatalf("DeleteConversation: got path %q, want %q", gotPath, wantPath)
	}

	if _, err := cli.Conversations().ExportConversation(context.Background(), rawID); err != nil {
		t.Fatalf("ExportConversation returned error: %v", err)
	}
	wantExportPath := "/api/conversations/1%2Ffoo%3Fx=1/export"
	if gotPath != wantExportPath {
		t.Fatalf("ExportConversation: got path %q, want %q", gotPath, wantExportPath)
	}

	if _, err := cli.Conversations().SendChatMessage(context.Background(), rawID, "hello"); err != nil {
		t.Fatalf("SendChatMessage returned error: %v", err)
	}
	wantMessagesPath := "/api/conversations/1%2Ffoo%3Fx=1/messages"
	if gotPath != wantMessagesPath {
		t.Fatalf("SendChatMessage: got path %q, want %q", gotPath, wantMessagesPath)
	}

	if _, err := cli.Conversations().StreamChatMessage(context.Background(), rawID, "hello", nil); err != nil {
		t.Fatalf("StreamChatMessage returned error: %v", err)
	}
	wantStreamPath := "/api/conversations/1%2Ffoo%3Fx=1/messages/stream"
	if gotPath != wantStreamPath {
		t.Fatalf("StreamChatMessage: got path %q, want %q", gotPath, wantStreamPath)
	}

	const rawBookID = "2 bar?y=3"
	wantStoriesPath := "/api/stories/2%20bar%3Fy=3/conversations"

	if _, err := cli.Conversations().ListConversations(context.Background(), rawBookID); err != nil {
		t.Fatalf("ListConversations returned error: %v", err)
	}
	if gotPath != wantStoriesPath {
		t.Fatalf("ListConversations: got path %q, want %q", gotPath, wantStoriesPath)
	}

	if _, err := cli.Conversations().CreateConversation(context.Background(), rawBookID, "Title"); err != nil {
		t.Fatalf("CreateConversation returned error: %v", err)
	}
	if gotPath != wantStoriesPath {
		t.Fatalf("CreateConversation: got path %q, want %q", gotPath, wantStoriesPath)
	}

	wantImportPath := "/api/stories/2%20bar%3Fy=3/conversations/import"
	if _, err := cli.Conversations().ImportConversation(context.Background(), rawBookID, UploadFile{Filename: "import.json", Reader: strings.NewReader(`{}`)}); err != nil {
		t.Fatalf("ImportConversation returned error: %v", err)
	}
	if gotPath != wantImportPath {
		t.Fatalf("ImportConversation: got path %q, want %q", gotPath, wantImportPath)
	}
}

func TestSendTurn(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/stories/5/conversations":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["title"] != "Lore" {
				t.Errorf("expected title Lore, got %+v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": 77}})
		case "/api/conversations/77/messages", "/api/conversations/42/messages":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"message": map[string]any{"role": "assistant", "content": "Reply"},
			}})
		case "/api/conversations/77/messages/stream":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "event: delta\ndata: {\"delta\":\"Reply\"}\n\nevent: done\ndata: {\"message\":{\"role\":\"assistant\",\"content\":\"Reply\"}}\n\n")
		case "/api/conversations/13/messages":
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "Upstream LLM error"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	conversations := New(server.URL, "token", server.Client()).Conversations()

	t.Run("creates a conversation for a book, then sends", func(t *testing.T) {
		paths = nil
		result, err := conversations.SendTurn(context.Background(), TurnTarget{BookID: "5", Title: "Lore"}, "Hi", nil)
		if err != nil {
			t.Fatalf("SendTurn returned error: %v", err)
		}
		if result.ConversationID != "77" || !result.Created || result.Response.Message.Content != "Reply" {
			t.Fatalf("unexpected result: %+v", result)
		}
		want := []string{"POST /api/stories/5/conversations", "POST /api/conversations/77/messages"}
		if strings.Join(paths, ",") != strings.Join(want, ",") {
			t.Fatalf("expected requests %v, got %v", want, paths)
		}
	})

	t.Run("streams when onToken is set", func(t *testing.T) {
		paths = nil
		var tokens strings.Builder
		result, err := conversations.SendTurn(context.Background(), TurnTarget{BookID: "5", Title: "Lore"}, "Hi", func(s string) { tokens.WriteString(s) })
		if err != nil {
			t.Fatalf("SendTurn returned error: %v", err)
		}
		if tokens.String() != "Reply" || result.Response.Message.Content != "Reply" {
			t.Fatalf("unexpected stream result: tokens=%q result=%+v", tokens.String(), result)
		}
		if paths[len(paths)-1] != "POST /api/conversations/77/messages/stream" {
			t.Fatalf("expected stream request, got %v", paths)
		}
	})

	t.Run("uses an existing conversation without creating one", func(t *testing.T) {
		paths = nil
		result, err := conversations.SendTurn(context.Background(), TurnTarget{BookID: "5", ConversationID: "42"}, "Hi", nil)
		if err != nil {
			t.Fatalf("SendTurn returned error: %v", err)
		}
		if result.ConversationID != "42" || result.Created {
			t.Fatalf("unexpected result: %+v", result)
		}
		if len(paths) != 1 || paths[0] != "POST /api/conversations/42/messages" {
			t.Fatalf("expected only the message request, got %v", paths)
		}
	})

	t.Run("keeps the conversation ID when the send fails", func(t *testing.T) {
		result, err := conversations.SendTurn(context.Background(), TurnTarget{ConversationID: "13"}, "Hi", nil)
		if err == nil || !strings.Contains(err.Error(), "Upstream LLM error") {
			t.Fatalf("expected upstream error, got %v", err)
		}
		if result.ConversationID != "13" {
			t.Fatalf("expected conversation ID 13, got %+v", result)
		}
	})

	t.Run("returns no conversation ID when creation fails", func(t *testing.T) {
		paths = nil
		result, err := conversations.SendTurn(context.Background(), TurnTarget{BookID: "404"}, "Hi", nil)
		if err == nil || result.ConversationID != "" || result.Created {
			t.Fatalf("expected creation failure without conversation ID, got result=%+v err=%v", result, err)
		}
		if len(paths) != 1 {
			t.Fatalf("expected no message request after failed creation, got %v", paths)
		}
	})
}
