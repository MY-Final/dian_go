package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManagerCachesAndRefreshesToken(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"token","expires_in":7200}`))
	}))
	defer server.Close()

	manager := &Manager{AppID: "app", ClientSecret: "secret", Endpoint: server.URL, HTTPClient: server.Client()}
	first, err := manager.Token(context.Background())
	if err != nil || first != "token" {
		t.Fatalf("first token = %q, err = %v", first, err)
	}
	second, err := manager.Token(context.Background())
	if err != nil || second != "token" {
		t.Fatalf("second token = %q, err = %v", second, err)
	}
	if calls != 1 {
		t.Fatalf("token endpoint called %d times, want 1", calls)
	}
}

func TestManagerAcceptsStringExpiry(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"token","expires_in":"7200"}`))
	}))
	defer server.Close()

	manager := &Manager{AppID: "app", ClientSecret: "secret", Endpoint: server.URL, HTTPClient: server.Client()}
	if token, err := manager.Token(context.Background()); err != nil || token != "token" {
		t.Fatalf("token = %q, err = %v", token, err)
	}
}
