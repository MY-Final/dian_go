package wire

import (
	"encoding/json"
	"testing"
)

func TestPayloadRoundTrip(t *testing.T) {
	original := Payload{ID: "id", Op: 0, S: 12, T: "READY", D: json.RawMessage(`{"session_id":"session"}`)}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Payload
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != original.ID || decoded.Op != original.Op || decoded.S != original.S || decoded.T != original.T || string(decoded.D) != string(original.D) {
		t.Fatalf("decoded = %#v", decoded)
	}
}
