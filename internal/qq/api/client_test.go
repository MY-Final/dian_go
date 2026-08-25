package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testToken string

func (t testToken) Token(context.Context) (string, error) { return string(t), nil }

func TestClientAddsAuthorizationAndDecodesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/test" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "QQBot token" {
			t.Errorf("authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()
	var response struct {
		OK bool `json:"ok"`
	}
	client := &Client{BaseURL: server.URL, HTTPClient: server.Client(), Token: testToken("token")}
	if err := client.Do(context.Background(), http.MethodGet, "/test", nil, &response); err != nil {
		t.Fatal(err)
	}
	if !response.OK {
		t.Fatal("response was not decoded")
	}
}

func TestClientReturnsTypedHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("denied"))
	}))
	defer server.Close()
	client := &Client{BaseURL: server.URL, HTTPClient: server.Client()}
	err := client.Do(context.Background(), http.MethodGet, "/test", nil, nil)
	apiErr, ok := err.(*Error)
	if !ok || apiErr.StatusCode != http.StatusForbidden || apiErr.Body != "denied" {
		t.Fatalf("unexpected error: %#v", err)
	}
}
