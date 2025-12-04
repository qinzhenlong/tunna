package tunnel

import (
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// SerializeRequest 将 Request 序列化为 msgpack 字节
func SerializeRequest(req *Request) ([]byte, error) {
	data, err := msgpack.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize request: %w", err)
	}
	return data, nil
}

// DeserializeRequest 将 msgpack 字节反序列化为 Request
func DeserializeRequest(data []byte) (*Request, error) {
	var req Request
	err := msgpack.Unmarshal(data, &req)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize request: %w", err)
	}
	return &req, nil
}

// SerializeResponse 将 Response 序列化为 msgpack 字节
func SerializeResponse(resp *Response) ([]byte, error) {
	data, err := msgpack.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize response: %w", err)
	}
	return data, nil
}

// DeserializeResponse 将 msgpack 字节反序列化为 Response
func DeserializeResponse(data []byte) (*Response, error) {
	var resp Response
	err := msgpack.Unmarshal(data, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize response: %w", err)
	}
	return &resp, nil
}

