package whatsappdau

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer TEST_TOKEN" {
			t.Errorf("Authorization = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["to"] != "77010000000" || body["type"] != "text" {
			t.Errorf("unexpected body: %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.TEST"}]}`))
	}))
	defer srv.Close()

	client := NewWhatsappClient(context.Background(), srv.URL, "TEST_TOKEN", srv.Client())
	resp, err := client.SendMessage("77010000000", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Messages) != 1 || resp.Messages[0].Id != "wamid.TEST" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestSendInteractiveListReturnsErrorOnHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"invalid token"}}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	client := NewWhatsappClient(context.Background(), srv.URL, "BAD_TOKEN", srv.Client())
	_, err := client.SendInteractiveList("77010000000", "Choose", "Menu", []ListItem{{ID: "1", Title: "Option"}})
	if err == nil {
		t.Fatal("expected error for 401 response")
	}
}
