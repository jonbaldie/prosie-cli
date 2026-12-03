package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jonbaldie/prosie-cli/internal/client"
	"github.com/jonbaldie/prosie-cli/internal/config"
)

func setupTestBookEnv(t *testing.T, handler http.HandlerFunc) (*httptest.Server, string, *http.Client) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	_ = config.Save(configPath, &config.Config{
		ApiURL: server.URL,
		Token:  "test-book-token",
	})
	t.Setenv("PROSIE_API_URL", server.URL)
	t.Setenv("PROSIE_API_TOKEN", "test-book-token")

	return server, configPath, server.Client()
}

func TestBookHelp(t *testing.T) {
	cmd, out, errOut := newTestRootCmd("", nil)
	code := cmd.Execute([]string{"book", "--help"})
	if code != 0 {
		t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Manage books on Prosie.") {
		t.Fatalf("unexpected help output: %s", out.String())
	}
}

func TestBookUnknownSubcommand(t *testing.T) {
	cmd, _, errOut := newTestRootCmd("", nil)
	code := cmd.Execute([]string{"book", "nonexistent"})
	if code != 1 {
		t.Fatalf("expected code 1, got %d", code)
	}
	if !strings.Contains(errOut.String(), "unknown book command: nonexistent") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
}

func TestBookList(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"id":                1,
					"title":             "Solar Drift",
					"word_count":        12500,
					"target_word_count": 80000,
					"updated_at":        "2026-09-13T10:00:00Z",
				},
				{
					"id":         2,
					"title":      "Echoes of Stone",
					"word_count": 300,
					"updated_at": "2026-09-12T15:30:00Z",
				},
			},
		})
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("plain text tabular", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "list"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		stdout := out.String()
		if !strings.Contains(stdout, "ID") || !strings.Contains(stdout, "TITLE") || !strings.Contains(stdout, "WORDS") || !strings.Contains(stdout, "TARGET") || !strings.Contains(stdout, "UPDATED") {
			t.Fatalf("missing table headers in stdout: %s", stdout)
		}
		if !strings.Contains(stdout, "Solar Drift") || !strings.Contains(stdout, "12500") || !strings.Contains(stdout, "80000") {
			t.Fatalf("missing Solar Drift row: %s", stdout)
		}
		if !strings.Contains(stdout, "Echoes of Stone") || !strings.Contains(stdout, "300") {
			t.Fatalf("missing Echoes of Stone row: %s", stdout)
		}
	})

	t.Run("json output", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "list", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var books []client.Book
		if err := json.Unmarshal(out.Bytes(), &books); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if len(books) != 2 {
			t.Fatalf("expected 2 books, got %d", len(books))
		}
		if books[0].Title != "Solar Drift" || books[1].Title != "Echoes of Stone" {
			t.Fatalf("unexpected books json: %+v", books)
		}
	})

	t.Run("leading global json flag", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"--json", "book", "list"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var books []client.Book
		if err := json.Unmarshal(out.Bytes(), &books); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if len(books) != 2 {
			t.Fatalf("expected 2 books, got %d", len(books))
		}
		if books[0].Title != "Solar Drift" || books[1].Title != "Echoes of Stone" {
			t.Fatalf("unexpected books json: %+v", books)
		}
	})

	t.Run("empty list", func(t *testing.T) {
		emptyHandler := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
		}
		_, emptyCfg, emptyClient := setupTestBookEnv(t, emptyHandler)

		cmd, out, errOut := newTestRootCmd(emptyCfg, emptyClient)
		code := cmd.Execute([]string{"book", "list"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "No books found.") {
			t.Fatalf("expected 'No books found.', got %s", out.String())
		}
	})
}

func TestBookShow(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/stories/1":
			target := 80000
			percent := 15
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id":                      1,
					"title":                   "The Starlight Gate",
					"story_so_far":            "A crew discovers a ruined jump gate.",
					"lore":                    "Built by ancient precursors.",
					"characters":              "Captain Vance, Pilot Kira",
					"word_count":              12000,
					"target_word_count":       target,
					"target_progress_percent": percent,
					"updated_at":              "2026-09-13T14:00:00Z",
				},
			})
		case "/api/stories/1/scenes":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{"id": 101, "name": "Chapter 1: The Signal", "order": 0, "word_count": 5000},
					{"id": 102, "name": "Chapter 2: The Derelict", "order": 1, "word_count": 7000},
				},
			})
		case "/api/stories/404":
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "Book not found."})
		default:
			http.NotFound(w, r)
		}
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "show"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "book ID is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "show", "abc"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "must be an integer") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("plain text output", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "show", "1"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		stdout := out.String()
		if !strings.Contains(stdout, "Title:       The Starlight Gate") {
			t.Fatalf("missing title: %s", stdout)
		}
		if !strings.Contains(stdout, "Words:       12000 / 80000 (15%)") {
			t.Fatalf("missing words: %s", stdout)
		}
		if !strings.Contains(stdout, "Premise:     A crew discovers a ruined jump gate.") {
			t.Fatalf("missing premise: %s", stdout)
		}
		if !strings.Contains(stdout, "Lore:        Built by ancient precursors.") {
			t.Fatalf("missing lore: %s", stdout)
		}
		if !strings.Contains(stdout, "Characters:  Captain Vance, Pilot Kira") {
			t.Fatalf("missing characters: %s", stdout)
		}
		if !strings.Contains(stdout, "Chapters (2):") || !strings.Contains(stdout, "Chapter 1: The Signal (5000 words)") {
			t.Fatalf("missing chapter list: %s", stdout)
		}
	})

	t.Run("json output", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "show", "1", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if b["title"] != "The Starlight Gate" || b["premise"] != "A crew discovers a ruined jump gate." {
			t.Fatalf("unexpected json content: %+v", b)
		}
		chapters, ok := b["chapters"].([]any)
		if !ok || len(chapters) != 2 {
			t.Fatalf("expected 2 chapters in json, got %+v", b["chapters"])
		}
	})

	t.Run("404 not found", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "show", "404"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "Book not found.") {
			t.Fatalf("expected error message in stderr, got: %s", errOut.String())
		}
	})
}

func TestBookCreate(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		title, _ := body["title"].(string)
		if title == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": "The title field is required.",
				"errors":  map[string]any{"title": []string{"The title field is required."}},
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"filter_using_story_so_far": true,
				"chapters":                  []map[string]any{{"id": 101, "order": 0, "name": "Chapter 1"}},
				"id":                        42,
				"title":                     title,
				"story_so_far":              body["story_so_far"],
				"lore":                      body["lore"],
				"characters":                body["characters"],
				"target_word_count":         body["target_word_count"],
			},
		})
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing title flag", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "create"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "--title is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("successful create plain text", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{
			"book", "create",
			"--title", "The Iron Core",
			"--premise", "Underground miners awaken something.",
			"--lore", "The crust has layers of forgotten tech.",
			"--characters", "Dax, Cora",
			"--target-words", "90000",
		})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Created book \"The Iron Core\" (ID: 42).") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
	})

	t.Run("all supplied notes survive creation", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "create", "--title", "The Iron Core", "--premise", "Underground miners awaken something.", "--lore", "The crust has layers of forgotten tech.", "--characters", "Dax, Cora", "--target-words", "90000", "--json"})
		if code != 0 || errOut.Len() != 0 {
			t.Fatalf("code=%d stderr=%q", code, errOut.String())
		}
		var book map[string]any
		if err := json.Unmarshal(out.Bytes(), &book); err != nil {
			t.Fatal(err)
		}
		expected := map[string]any{"title": "The Iron Core", "story_so_far": "Underground miners awaken something.", "lore": "The crust has layers of forgotten tech.", "characters": "Dax, Cora", "target_word_count": float64(90000)}
		for field, want := range expected {
			if book[field] != want {
				t.Errorf("%s=%v; want=%v", field, book[field], want)
			}
		}
	})

	t.Run("successful create --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{
			"book", "create",
			"--title", "The Iron Core",
			"--json",
		})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		chapters, ok := b["chapters"].([]any)
		if b["filter_using_story_so_far"] != true || !ok || len(chapters) != 1 {
			t.Fatalf("create must retain saved defaults and chapters: %+v", b)
		}
		if chapter, ok := chapters[0].(map[string]any); !ok || chapter["name"] != "Chapter 1" {
			t.Fatalf("missing initial chapter: %+v", chapters)
		}
		if b["id"] != float64(42) || b["title"] != "The Iron Core" {
			t.Fatalf("unexpected created book: %+v", b)
		}
	})
}

func TestBookUpdate(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/7" || r.Method != http.MethodPatch {
			http.NotFound(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":                7,
				"title":             body["title"],
				"story_so_far":      body["story_so_far"],
				"target_word_count": body["target_word_count"],
			},
		})
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "update"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "book ID is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("successful update plain text", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{
			"book", "update", "7",
			"--title", "Revised Edition",
			"--premise", "New exciting premise.",
			"--target-words", "85000",
		})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Updated book 7 (\"Revised Edition\").") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
	})

	t.Run("successful update --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{
			"book", "update", "7",
			"--title", "Revised Edition",
			"--json",
		})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if b["id"] != float64(7) || b["title"] != "Revised Edition" {
			t.Fatalf("unexpected json: %+v", b)
		}
	})
}

func TestBookDuplicate(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/12/duplicate" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":    13,
				"title": "Copy of Original Book",
			},
		})
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "duplicate"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "book ID is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("duplicate plain text", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "duplicate", "12"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Duplicated book 12 to \"Copy of Original Book\" (ID: 13).") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
	})

	t.Run("duplicate --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "duplicate", "12", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if b["id"] != float64(13) || b["title"] != "Copy of Original Book" {
			t.Fatalf("unexpected json: %+v", b)
		}
		if _, ok := b["chapters"]; ok {
			t.Fatalf("expected chapters to be omitted from duplicated book json, got: %+v", b["chapters"])
		}
	})
}

func TestBookDelete(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/stories/8" && r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.NotFound(w, r)
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "delete"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "book ID is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("delete cancelled via prompt", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = bytes.NewBufferString("n\n")
		code := cmd.Execute([]string{"book", "delete", "8"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d", code)
		}
		if out.Len() != 0 {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
		if !strings.Contains(errOut.String(), "Deletion cancelled.") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("delete confirmed via prompt", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = bytes.NewBufferString("y\n")
		code := cmd.Execute([]string{"book", "delete", "8"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Deleted book 8.") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
		if !strings.Contains(errOut.String(), "Are you sure you want to delete book 8? [y/N]: ") {
			t.Fatalf("expected prompt on stderr, got: %s", errOut.String())
		}
	})

	t.Run("delete with --yes flag", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "delete", "8", "--yes"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Deleted book 8.") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
	})

	t.Run("delete with -y flag and --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "delete", "8", "-y", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var res map[string]any
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if res["id"] != float64(8) || res["deleted"] != true {
			t.Fatalf("unexpected json: %+v", res)
		}
	})

	t.Run("delete confirmed via prompt with --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = bytes.NewBufferString("y\n")
		code := cmd.Execute([]string{"book", "delete", "8", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var res map[string]any
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if res["id"] != float64(8) || res["deleted"] != true {
			t.Fatalf("unexpected json: %+v", res)
		}
		if !strings.Contains(errOut.String(), "Are you sure you want to delete book 8? [y/N]: ") {
			t.Fatalf("expected prompt on stderr, got: %s", errOut.String())
		}
	})

	t.Run("delete cancelled via prompt with --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = bytes.NewBufferString("n\n")
		code := cmd.Execute([]string{"book", "delete", "8", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if out.Len() != 0 {
			t.Fatalf("expected empty stdout on cancellation, got: %s", out.String())
		}
		if !strings.Contains(errOut.String(), "Deletion cancelled.") {
			t.Fatalf("expected cancellation on stderr, got: %s", errOut.String())
		}
	})
}

func TestBookExport(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/5/export" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Query().Get("format") {
		case "markdown":
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = w.Write([]byte("# Full Manuscript\n\nChapter 1 text.\n\nChapter 2 text."))
		case "docx":
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
			_, _ = w.Write([]byte("PK\x03\x04docx-bytes"))
		default:
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"The selected format is invalid."}`))
		}
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing id", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "book ID is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("export to stdout", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "5"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "# Full Manuscript") {
			t.Fatalf("missing exported manuscript: %s", out.String())
		}
	})

	t.Run("export to file", func(t *testing.T) {
		tmpDir := t.TempDir()
		outFile := filepath.Join(tmpDir, "exported.md")

		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "5", "-o", outFile})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Exported book 5 to "+outFile) {
			t.Fatalf("unexpected output: %s", out.String())
		}

		data, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("failed to read exported file: %v", err)
		}
		if !strings.Contains(string(data), "# Full Manuscript") {
			t.Fatalf("file does not contain expected manuscript: %s", string(data))
		}
	})

	t.Run("export to file --json", func(t *testing.T) {
		tmpDir := t.TempDir()
		outFile := filepath.Join(tmpDir, "exported.md")

		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "5", "--output", outFile, "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var res map[string]any
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if res["id"] != float64(5) || res["output"] != outFile {
			t.Fatalf("unexpected json: %+v", res)
		}
	})

	t.Run("export docx to file", func(t *testing.T) {
		tmpDir := t.TempDir()
		outFile := filepath.Join(tmpDir, "exported.docx")

		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "5", "--format", "docx", "-o", outFile})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Exported book 5 to "+outFile) {
			t.Fatalf("unexpected output: %s", out.String())
		}

		data, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("failed to read exported file: %v", err)
		}
		if string(data) != "PK\x03\x04docx-bytes" {
			t.Fatalf("file does not contain docx bytes: %q", string(data))
		}
	})

	t.Run("invalid format is rejected before the request", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "5", "--format", "pdf"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if out.Len() != 0 {
			t.Fatalf("expected empty stdout, got: %s", out.String())
		}
		if errOut.String() != "error: invalid --format \"pdf\": must be markdown or docx\n" {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("help documents --format", func(t *testing.T) {
		cmd, out, _ := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "export", "--help"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d", code)
		}
		if !strings.Contains(out.String(), "--format string   Export format (markdown, docx)") {
			t.Fatalf("help does not document --format: %s", out.String())
		}
	})
}

func TestBookImport(t *testing.T) {
	tmpDir := t.TempDir()
	docxPath := filepath.Join(tmpDir, "my-novel.docx")
	if err := os.WriteFile(docxPath, []byte("dummy-docx-content"), 0644); err != nil {
		t.Fatalf("failed to create test docx: %v", err)
	}

	var gotFilename, gotContent string
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/stories/import-docx" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		_ = r.ParseMultipartForm(10 << 20)
		title := r.FormValue("title")
		gotFilename, gotContent = "", ""
		if file, header, err := r.FormFile("document"); err == nil {
			gotFilename = header.Filename
			content, _ := io.ReadAll(file)
			gotContent = string(content)
			file.Close()
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         99,
				"title":      title,
				"word_count": 5000,
			},
			"scenes": []map[string]any{
				{"id": 1, "name": "Chapter 1", "order": 0, "word_count": 2500},
				{"id": 2, "name": "Chapter 2", "order": 1, "word_count": 2500},
			},
		})
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	t.Run("missing file arg", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "DOCX file path is required") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("file not found", func(t *testing.T) {
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import", "/path/to/missing.docx"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if !strings.Contains(errOut.String(), "file not found") {
			t.Fatalf("unexpected stderr: %s", errOut.String())
		}
	})

	t.Run("import plain text", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import", docxPath, "--title", "Imported Novel"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "Imported book \"Imported Novel\" (ID: 99) with 2 chapters.") {
			t.Fatalf("unexpected stdout: %s", out.String())
		}
		if gotFilename != "my-novel.docx" || gotContent != "dummy-docx-content" {
			t.Fatalf("unexpected document part: filename %q, content %q", gotFilename, gotContent)
		}
	})

	t.Run("file cannot be opened", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import", "bad\x00name.docx"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if out.Len() != 0 || !strings.Contains(errOut.String(), "error: failed to open file") {
			t.Fatalf("unexpected output: stdout %q, stderr %q", out.String(), errOut.String())
		}
	})

	t.Run("stdin read failure", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = failingReader{}
		code := cmd.Execute([]string{"book", "import", "-"})
		if code != 1 {
			t.Fatalf("expected code 1, got %d", code)
		}
		if out.Len() != 0 || !strings.Contains(errOut.String(), "error importing book: failed to copy file data: stdin broken") {
			t.Fatalf("unexpected output: stdout %q, stderr %q", out.String(), errOut.String())
		}
	})

	t.Run("help documents stdin", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import", "--help"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if !strings.Contains(out.String(), "prosie book import <file.docx | -> [flags]") || !strings.Contains(out.String(), "standard input") {
			t.Fatalf("help does not document stdin: %s", out.String())
		}
	})

	t.Run("import from stdin", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		cmd.In = bytes.NewBufferString("piped-docx-content")
		code := cmd.Execute([]string{"book", "import", "-", "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if errOut.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", errOut.String())
		}
		if gotContent != "piped-docx-content" || gotFilename != "document.docx" {
			t.Fatalf("unexpected document part: filename %q, content %q", gotFilename, gotContent)
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if b["id"] != float64(99) || b["title"] != "Imported Book" {
			t.Fatalf("unexpected json: %+v", b)
		}
	})

	t.Run("import --json", func(t *testing.T) {
		cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
		code := cmd.Execute([]string{"book", "import", docxPath, "--json"})
		if code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		var b map[string]any
		if err := json.Unmarshal(out.Bytes(), &b); err != nil {
			t.Fatalf("invalid json: %v, raw: %s", err, out.String())
		}
		if b["id"] != float64(99) || b["title"] != "my-novel" {
			t.Fatalf("unexpected json: %+v", b)
		}
	})
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("stdin broken") }

// closeTrackingReader records whether a command closed its standard input.
type closeTrackingReader struct {
	*bytes.Buffer
	closed bool
}

func (r *closeTrackingReader) Close() error {
	r.closed = true
	return nil
}

func TestBookCreateRejectsNonPositiveTargetWords(t *testing.T) {
	var bodies []string
	handler := func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(raw))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":42,"title":"Target"}}`))
	}
	_, cfgPath, httpClient := setupTestBookEnv(t, handler)

	for _, value := range []string{"0", "-5"} {
		t.Run(value, func(t *testing.T) {
			bodies = nil
			cmd, out, errOut := newTestRootCmd(cfgPath, httpClient)
			code := cmd.Execute([]string{"book", "create", "--title", "Target", "--target-words", value, "--json"})
			if code != 1 {
				t.Fatalf("expected code 1, got %d. stdout: %s", code, out.String())
			}
			if !strings.Contains(errOut.String(), "error: --target-words must be a positive integer") {
				t.Fatalf("unexpected stderr: %q", errOut.String())
			}
			if out.Len() != 0 || len(bodies) != 0 {
				t.Fatalf("no book may be created: stdout=%q requests=%v", out.String(), bodies)
			}
		})
	}

	t.Run("omitted target stays omitted", func(t *testing.T) {
		bodies = nil
		cmd, _, errOut := newTestRootCmd(cfgPath, httpClient)
		if code := cmd.Execute([]string{"book", "create", "--title", "Target", "--json"}); code != 0 {
			t.Fatalf("expected code 0, got %d. stderr: %s", code, errOut.String())
		}
		if len(bodies) != 1 || strings.TrimSpace(bodies[0]) != `{"title":"Target"}` {
			t.Fatalf("unexpected request bodies: %q", bodies)
		}
	})
}

func TestBookListResponseShapes(t *testing.T) {
	for _, tc := range []struct {
		name, body, output string
		code               int
	}{
		{"envelope", `{"data":[{"title":"One"}]}`, "One", 0},
		{"bare", `[{"title":"Two"}]`, "Two", 0},
		{"normalized", `{"data":[{"story_so_far":"A premise"}]}`, `"premise": "A premise"`, 0},
		{"unrelated", `{"data":[{"error":"bad"}]}`, "decode", 1},
		{"empty", `{"data":[]}`, `[]`, 0},
		{"null", `{"data":null}`, "decode", 1},
		{"wrong shape", `{"data":{}}`, "decode", 1},
		{"invalid JSON", `{"data":[`, "decode", 1},
		{"null item", `{"data":[null]}`, "decode", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cfg, httpClient := setupTestBookEnv(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(tc.body)) })
			cmd, out, errOut := newTestRootCmd(cfg, httpClient)
			code := cmd.Execute([]string{"book", "list", "--json"})
			if code != tc.code {
				t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
			}
			text := out.String()
			if code != 0 {
				text = errOut.String()
			}
			if !strings.Contains(text, tc.output) {
				t.Fatalf("output = %q", text)
			}
		})
	}
}

func TestBookShowZeroID(t *testing.T) {
	_, cfg, httpClient := setupTestBookEnv(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/stories/1" {
			_, _ = w.Write([]byte(`{"data":{"id":0,"title":"Draft"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	})
	cmd, out, errOut := newTestRootCmd(cfg, httpClient)
	if code := cmd.Execute([]string{"book", "show", "1", "--json"}); code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"title": "Draft"`) {
		t.Fatalf("output = %q", out.String())
	}
}

func TestBookShowResponseShapes(t *testing.T) {
	for _, tc := range []struct {
		name, body, output string
		code               int
	}{
		{"bare", `{"id":0,"title":"Draft"}`, `"title": "Draft"`, 0},
		{"envelope", `{"data":{"id":0,"title":"Draft"}}`, `"title": "Draft"`, 0},
		{"empty resource", `{"data":{}}`, "decode", 1},
		{"unrelated object", `{"error":"bad"}`, "decode", 1},
		{"null field", `{"data":{"id":null}}`, "decode", 1},
		{"null resource", `{"data":null}`, "decode", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cfg, httpClient := setupTestBookEnv(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/scenes") {
					_, _ = w.Write([]byte(`{"data":[]}`))
					return
				}
				_, _ = w.Write([]byte(tc.body))
			})
			cmd, out, errOut := newTestRootCmd(cfg, httpClient)
			code := cmd.Execute([]string{"book", "show", "1", "--json"})
			if code != tc.code {
				t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
			}
			text := out.String()
			if code != 0 {
				text = errOut.String()
			}
			if !strings.Contains(text, tc.output) {
				t.Fatalf("output = %q", text)
			}
		})
	}
}
