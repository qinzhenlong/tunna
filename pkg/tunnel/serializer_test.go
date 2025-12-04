package tunnel

import (
	"testing"
)

func TestSerializeDeserializeRequest(t *testing.T) {
	req := &Request{
		TargetHint: "test-service",
		Method:     "POST",
		Path:       "/api/test",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: []byte(`{"test": "data"}`),
	}

	// Serialize
	data, err := SerializeRequest(req)
	if err != nil {
		t.Fatalf("Failed to serialize: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Serialized data is empty")
	}

	// Deserialize
	deserialized, err := DeserializeRequest(data)
	if err != nil {
		t.Fatalf("Failed to deserialize: %v", err)
	}

	if deserialized.TargetHint != req.TargetHint {
		t.Errorf("TargetHint mismatch. Expected: %s, Got: %s", req.TargetHint, deserialized.TargetHint)
	}

	if deserialized.Method != req.Method {
		t.Errorf("Method mismatch. Expected: %s, Got: %s", req.Method, deserialized.Method)
	}

	if deserialized.Path != req.Path {
		t.Errorf("Path mismatch. Expected: %s, Got: %s", req.Path, deserialized.Path)
	}

	if string(deserialized.Body) != string(req.Body) {
		t.Errorf("Body mismatch. Expected: %s, Got: %s", req.Body, deserialized.Body)
	}
}

func TestSerializeDeserializeResponse(t *testing.T) {
	resp := &Response{
		StatusCode: 200,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: []byte(`{"result": "success"}`),
	}

	// Serialize
	data, err := SerializeResponse(resp)
	if err != nil {
		t.Fatalf("Failed to serialize: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Serialized data is empty")
	}

	// Deserialize
	deserialized, err := DeserializeResponse(data)
	if err != nil {
		t.Fatalf("Failed to deserialize: %v", err)
	}

	if deserialized.StatusCode != resp.StatusCode {
		t.Errorf("StatusCode mismatch. Expected: %d, Got: %d", resp.StatusCode, deserialized.StatusCode)
	}

	if string(deserialized.Body) != string(resp.Body) {
		t.Errorf("Body mismatch. Expected: %s, Got: %s", resp.Body, deserialized.Body)
	}
}

