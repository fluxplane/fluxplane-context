package context

import (
	"encoding/json"
	"testing"
)

func TestBlockJSON(t *testing.T) {
	block := Block{
		ID:      "b1",
		Kind:    "text",
		Title:   "Context",
		Content: "hello",
		Source:  &Source{Plugin: "test", Instance: "default"},
	}
	raw, err := json.Marshal(block)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var decoded Block
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded.ID != block.ID || decoded.Source == nil || decoded.Source.Plugin != "test" {
		t.Fatalf("decoded = %#v", decoded)
	}
}
