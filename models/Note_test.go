package models

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestNoteJSONContainsPublicFields(t *testing.T) {
	now := time.Now()
	note := Note{BaseModel: BaseModel{ID: 7, CreatedAt: now, UpdatedAt: now, DeletedAt: &now}, Title: "Test", Content: "Text"}
	data, err := json.Marshal(note)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{"id": float64(7), "title": "Test", "content": "Text"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON = %s, want only id, title and content", data)
	}
}

func TestNoteDecodesJSON(t *testing.T) {
	var note Note
	if err := json.Unmarshal([]byte(`{"id":3,"title":"Hello","content":"World"}`), &note); err != nil {
		t.Fatal(err)
	}
	if note.ID != 3 || note.Title != "Hello" || note.Content != "World" {
		t.Fatalf("unexpected note: %+v", note)
	}
}
