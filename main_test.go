package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLogPathCallsHandler(t *testing.T) {
	called := false
	handler := LogPath(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/notes" {
			t.Errorf("path = %q, want /notes", r.URL.Path)
		}
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/notes", nil))
	if !called {
		t.Fatal("next handler was not called")
	}
}

func TestLogPathPreservesResponse(t *testing.T) {
	handler := LogPath(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("accepted"))
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/notes", nil))
	if response.Code != http.StatusAccepted || response.Body.String() != "accepted" {
		t.Fatalf("response = %d %q", response.Code, response.Body.String())
	}
}
