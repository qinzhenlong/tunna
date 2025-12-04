package tunnel

// Request 表示隧道请求消息
type Request struct {
	TargetHint string            `msgpack:"target_hint"`
	Method     string            `msgpack:"method"`
	Path       string            `msgpack:"path"`
	Headers    map[string]string `msgpack:"headers"`
	Body       []byte            `msgpack:"body"`
}

// Response 表示隧道响应消息
type Response struct {
	StatusCode  int               `msgpack:"status_code"`
	Headers     map[string]string `msgpack:"headers"`
	Body        []byte            `msgpack:"body"`
	ErrorMessage string           `msgpack:"error_message,omitempty"`
}

