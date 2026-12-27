package utils

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestCheckOrderAndSortParams(t *testing.T) {
	for _, tc := range []struct{ order, sort, wantOrder, wantSort string }{
		{"", "", "ASC", "ID"},
		{"invalid", "title", "ASC", "title"},
		{"DESC", "content", "DESC", "content"},
		{"ASC", "id", "ASC", "id"},
	} {
		t.Run(tc.order+"/"+tc.sort, func(t *testing.T) {
			order, sort := tc.order, tc.sort
			CheckOrderAndSortParams(&order, &sort)
			if order != tc.wantOrder || sort != tc.wantSort {
				t.Fatalf("got (%q, %q), want (%q, %q)", order, sort, tc.wantOrder, tc.wantSort)
			}
		})
	}
}

func TestRespondEncodesMessage(t *testing.T) {
	response := httptest.NewRecorder()
	Respond(response, Message(true, "OK"))
	if response.Result().Header.Get("Content-Type") != "application/json" {
		t.Fatal("expected JSON content type")
	}
	var got map[string]interface{}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != true || got["message"] != "OK" || len(got) != 2 {
		t.Fatalf("unexpected response: %v", got)
	}
}
