package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNoteCreateRejectsMalformedJSON(t *testing.T) {
	testInvalidNote(t, "{broken")
}

func TestNoteCreateRejectsWrongFieldType(t *testing.T) {
	testInvalidNote(t, `{"title":123}`)
}

func testInvalidNote(t *testing.T, body string) {
	t.Helper()
	response := httptest.NewRecorder()
	NoteCreate(response, httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader(body)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
	var result struct {
		Status  bool   `json:"status"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status || result.Message == "" {
		t.Fatalf("unexpected error response: %+v", result)
	}
}
