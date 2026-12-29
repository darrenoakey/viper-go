// SPDX-License-Identifier: MPL-2.0

package lsp4j

import (
	"encoding/json"
	"strings"
	"testing"
)

// LSP4J writes null for the version of a VersionedTextDocumentIdentifier and for processId and rootUri of
// InitializeParams, and leaves out other fields that are null.
func TestNullFields(t *testing.T) {
	seven := 7
	for _, c := range []struct {
		value any
		want  string
	}{
		{&VersionedTextDocumentIdentifier{uri: "a"}, `{"version":null,"uri":"a"}`},
		{&VersionedTextDocumentIdentifier{version: &seven, uri: "a"}, `{"version":7,"uri":"a"}`},
		{&Location{URI: "a"}, `{"uri":"a"}`},
	} {
		got, err := encodeJSON(c.value)
		if err != nil || string(got) != c.want {
			t.Errorf("encodeJSON(%T) = %s, %v; want %s", c.value, got, err, c.want)
		}
	}
	got, err := encodeJSON(&InitializeParams{})
	if err != nil || !strings.Contains(string(got), `"processId":null,"rootUri":null`) || strings.Contains(string(got), "rootPath") {
		t.Errorf("encodeJSON(InitializeParams) = %s, %v", got, err)
	}
}

func TestDecodeUnexportedFields(t *testing.T) {
	var id *VersionedTextDocumentIdentifier
	if err := Decode(json.RawMessage(`{"uri":"a","version":7}`), &id); err != nil {
		t.Fatal(err)
	}
	if id.uri != "a" || id.version == nil || *id.version != 7 {
		t.Errorf("decoded %v", id)
	}
}
