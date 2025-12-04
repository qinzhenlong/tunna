package tunnel

import (
	"io"
	"net/http"
)

// HTTPRequestToTunnel 将 HTTP 请求转换为隧道 Request
func HTTPRequestToTunnel(req *http.Request, targetHint string) (*Request, error) {
	// 读取 body
	var body []byte
	if req.Body != nil {
		var err error
		body, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		// 重置 body 以便可能重用
		req.Body.Close()
	}

	// 将 headers 转换为 map
	headers := make(map[string]string)
	for key, values := range req.Header {
		if len(values) > 0 {
			// 使用逗号连接多个值
			headers[key] = values[0]
			for i := 1; i < len(values); i++ {
				headers[key] += "," + values[i]
			}
		}
	}

	return &Request{
		TargetHint: targetHint,
		Method:     req.Method,
		Path:       req.URL.Path,
		Headers:    headers,
		Body:       body,
	}, nil
}

// TunnelToHTTPResponse 将隧道 Response 转换为 HTTP 响应
func TunnelToHTTPResponse(resp *Response, w http.ResponseWriter) error {
	// 设置状态码
	w.WriteHeader(resp.StatusCode)

	// 设置 headers
	for key, value := range resp.Headers {
		w.Header().Set(key, value)
	}

	// 写入 body
	if len(resp.Body) > 0 {
		_, err := w.Write(resp.Body)
		if err != nil {
			return err
		}
	}

	return nil
}

// TunnelToHTTPRequest 将隧道 Request 转换为 HTTP 请求
func TunnelToHTTPRequest(tunnelReq *Request, baseURL string) (*http.Request, error) {
	// 构建完整 URL
	fullURL := baseURL + tunnelReq.Path

	// 创建 HTTP 请求
	req, err := http.NewRequest(tunnelReq.Method, fullURL, nil)
	if err != nil {
		return nil, err
	}

	// 设置 headers
	for key, value := range tunnelReq.Headers {
		req.Header.Set(key, value)
	}

	// 如果存在则设置 body
	if len(tunnelReq.Body) > 0 {
		req.Body = io.NopCloser(&bodyReader{data: tunnelReq.Body})
		req.ContentLength = int64(len(tunnelReq.Body))
	}

	return req, nil
}

// bodyReader 是用于 body 数据的简单读取器
type bodyReader struct {
	data []byte
	pos  int
}

func (r *bodyReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

