package chatcmd

import (
	"flag"
	"testing"
)

func TestMessageInput_ContinuingConversation_MultiWordMessage(t *testing.T) {
	target, message, err := messageInput(flag.NewFlagSet("send", flag.ContinueOnError), []string{"hello", "world", "-c", "12"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if target.ConversationID == nil || *target.ConversationID != 12 {
		t.Fatalf("expected conversation 12, got %+v", target)
	}
	if message != "hello world" {
		t.Fatalf("message = %q, want %q", message, "hello world")
	}
}

func TestMessageInput_ContinuingConversation_SingleWordMessage(t *testing.T) {
	target, message, err := messageInput(flag.NewFlagSet("send", flag.ContinueOnError), []string{"--conversation", "0", "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if target.ConversationID == nil || *target.ConversationID != 0 {
		t.Fatalf("expected conversation 0, got %+v", target)
	}
	if message != "hello" {
		t.Fatalf("message = %q, want %q", message, "hello")
	}
}

func TestMessageInput_NewConversation_MultiWordMessage(t *testing.T) {
	target, message, err := messageInput(flag.NewFlagSet("send", flag.ContinueOnError), []string{"42", "hello", "world"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if target.BookID != 42 || target.ConversationID != nil {
		t.Fatalf("expected a new conversation for book 42, got %+v", target)
	}
	if message != "hello world" {
		t.Fatalf("message = %q, want %q", message, "hello world")
	}
}
