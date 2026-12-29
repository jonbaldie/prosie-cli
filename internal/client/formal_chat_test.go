package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestFormalChatRetainsCreatedConversation(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint(stream), func(t *testing.T) {
			var paths []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				paths = append(paths, r.URL.Path)
				if r.URL.Path == "/api/stories/5/conversations" {
					fmt.Fprint(w, `{"id":77}`)
					return
				}
				http.Error(w, `{"message":"send failed"}`, http.StatusBadGateway)
			}))
			defer server.Close()
			var callback func(string)
			if stream {
				callback = func(string) {}
			}
			result, err := New(server.URL, "", server.Client()).Conversations().SendTurn(context.Background(), TurnTarget{BookID: 5}, "hello", callback)
			suffix := ""
			if stream {
				suffix = "/stream"
			}
			if err == nil || !result.Created || result.ConversationID != 77 || !reflect.DeepEqual(paths, []string{"/api/stories/5/conversations", "/api/conversations/77/messages" + suffix}) {
				t.Fatalf("created turn not retained after send failure: result=%+v err=%v requests=%v", result, err, paths)
			}
		})
	}
	t.Run("explicit zero skips creation", func(t *testing.T) {
		var paths []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			paths = append(paths, r.URL.Path)
			fmt.Fprint(w, `{"model":"m"}`)
		}))
		defer server.Close()
		id := 0
		result, err := New(server.URL, "", server.Client()).Conversations().SendTurn(context.Background(), TurnTarget{ConversationID: &id}, "hello", nil)
		if err != nil || result.Created || result.ConversationID != 0 || !reflect.DeepEqual(paths, []string{"/api/conversations/0/messages"}) {
			t.Fatalf("result=%+v err=%v paths=%v", result, err, paths)
		}
	})
	t.Run("zero created id is sent", func(t *testing.T) {
		var paths []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			paths = append(paths, r.URL.Path)
			if len(paths) == 1 {
				fmt.Fprint(w, `{"id":0}`)
				return
			}
			fmt.Fprint(w, `{"model":"m"}`)
		}))
		defer server.Close()
		result, err := New(server.URL, "", server.Client()).Conversations().SendTurn(context.Background(), TurnTarget{BookID: 5}, "hello", nil)
		if err != nil || !result.Created || result.ConversationID != 0 || !reflect.DeepEqual(paths, []string{"/api/stories/5/conversations", "/api/conversations/0/messages"}) {
			t.Fatalf("result=%+v err=%v paths=%v", result, err, paths)
		}
	})
}
