package util

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type HttpClient struct {
	client      *http.Client      // 基础客户端
	url         string            // 请求地址
	method      string            // HTTP方法（GET/POST等）
	headers     map[string]string // 请求头
	queryParams url.Values        // URL查询参数
	jsonData    interface{}       // JSON数据体
	formData    url.Values        // 表单数据
	body        []byte            // 请求体
	proxy       string            // 代理地址
	timeout     time.Duration     // 超时时间
	retries     int               // 重试次数
	logger      Logger            // 日志记录器接口
}

// 初始化客户端（链式调用的起点）
func NewHttpClient(method, url string) *HttpClient {
	return &HttpClient{
		client:  http.DefaultClient,
		headers: make(map[string]string),
		method:  method,
		url:     url,
		timeout: 60 * time.Second,
	}
}

func (h *HttpClient) SetTimeout(second int) *HttpClient {
	h.timeout = time.Duration(second) * time.Second
	return h
}

func (h *HttpClient) SetMethod(method string) *HttpClient {
	h.method = method
	return h
}

// 设置URL和HTTP方法
func (h *HttpClient) SetURL(url string) *HttpClient {
	h.url = url
	return h
}

// 添加请求头
func (h *HttpClient) SetHeader(key, value string) *HttpClient {
	h.headers[key] = value
	return h
}

// SetLogger 设置日志记录器
func (h *HttpClient) SetLogger(logger Logger) *HttpClient {
	h.logger = logger
	return h
}

func (h *HttpClient) PrintCurl() *HttpClient {
	curlCmd := h.GetCurlCommand()
	if h.logger != nil {
		h.logger.Printf("CURL命令: %s", curlCmd)
	} else {
		fmt.Println(curlCmd)
	}
	return h
}

// 添加URL查询参数
func (h *HttpClient) SetQueryParam(key, value string) *HttpClient {
	if h.queryParams == nil {
		h.queryParams = make(url.Values)
	}
	h.queryParams.Add(key, value)
	return h
}

// 批量添加URL查询参数
func (h *HttpClient) SetQueryParams(kvs map[string]string) *HttpClient {
	if h.queryParams == nil {
		h.queryParams = make(url.Values)
	}

	// 遍历map并逐个添加参数
	for key, value := range kvs {
		h.queryParams.Add(key, value)
	}
	return h
}

// 设置JSON请求体（自动添加Content-Type）
func (h *HttpClient) SetJSONBody(data interface{}) *HttpClient {
	h.jsonData = data
	h.headers["Content-Type"] = "application/json"
	return h
}

func (h *HttpClient) SetBody(data []byte) *HttpClient {
	h.body = data
	return h
}

// 设置表单数据（自动编码为x-www-form-urlencoded）
func (h *HttpClient) SetFormData(data map[string]string) *HttpClient {
	h.formData = url.Values{}
	for k, v := range data {
		h.formData.Add(k, v)
	}
	h.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return h
}

// 设置代理
func (h *HttpClient) SetProxy(proxyURL string) *HttpClient {
	proxy, _ := url.Parse(proxyURL)
	h.client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	return h
}

func (h *HttpClient) Send() ([]byte, int, error) {
	var body io.Reader

	// 处理JSON或表单数据
	if h.jsonData != nil {
		jsonBytes, _ := json.Marshal(h.jsonData)
		body = bytes.NewReader(jsonBytes)
	} else if h.formData != nil {
		body = strings.NewReader(h.formData.Encode())
	} else if h.body != nil {
		body = bytes.NewReader(h.body)
	}

	// 构建请求对象
	req, err := http.NewRequest(h.method, h.url, body)
	if err != nil {
		return nil, -1, err
	}

	// 设置请求头
	for k, v := range h.headers {
		req.Header.Set(k, v)
	}

	// 添加查询参数
	if h.queryParams != nil {
		req.URL.RawQuery = h.queryParams.Encode()
	}

	h.client.Timeout = h.timeout

	// 发送请求（支持重试）
	var resp *http.Response
	for i := 0; i <= h.retries; i++ {
		resp, err = h.client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			break
		}
		time.Sleep(time.Second * time.Duration(i))
	}
	if resp == nil {
		return nil, -1, errors.New("request failed")
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)

	return respData, resp.StatusCode, err
}

// 发送请求并返回校验器（用于链式校验）
func (h *HttpClient) SendAndValidate(t *testing.T) *ResponseValidator {
	respData, statusCode, err := h.Send()

	validator := NewValidator(t, statusCode, respData, err)
	if h.logger != nil {
		validator.SetLogger(h.logger)
	}
	return validator
}

// 获取curl命令
func (h *HttpClient) GetCurlCommand() string {
	urlAndQueryParams := h.url
	if h.queryParams != nil {
		urlAndQueryParams += fmt.Sprintf("?%s", h.queryParams.Encode())
	}
	curlCmd := fmt.Sprintf("curl -X %s \"%s\"", h.method, urlAndQueryParams)
	for k, v := range h.headers {
		curlCmd += fmt.Sprintf(" -H \"%s: %s\"", k, v)
	}

	if h.jsonData != nil {
		jsonBytes, _ := json.Marshal(h.jsonData)
		curlCmd += fmt.Sprintf(" --data '%s'", string(jsonBytes))
	}
	if h.formData != nil {
		curlCmd += fmt.Sprintf(" --data-urlencode '%s'", h.formData.Encode())
	}
	if h.body != nil {
		curlCmd += fmt.Sprintf(" --data '%s'", string(h.body))
	}
	return curlCmd
}
