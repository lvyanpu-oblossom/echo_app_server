package AppBase

import (
	"context"
	"echo_app_golang/util"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/zeromicro/go-zero/core/logx"
)

// AppBase
type AppBase struct {
	Config *Config // 客户端配置
}

// NewAppBase 创建一个新的Appbase客户端
func NewAppBase(baseURL string) *AppBase {
	return &AppBase{
		Config: NewConfig(baseURL),
	}
}

// NewAppBaseWithConfig 使用自定义配置创建一个新的AI客户端
func NewAppBaseWithConfig(config *Config) *AppBase {
	if config == nil {
		config = DefaultConfig()
	}
	return &AppBase{
		Config: config,
	}
}

// buildQueryPath 构建带查询参数的请求路径
func buildQueryPath(path string, params interface{}) string {
	if params == nil {
		return path
	}

	query := make(url.Values)
	jsonData, _ := json.Marshal(params)
	var paramMap map[string]interface{}
	json.Unmarshal(jsonData, &paramMap)

	for k, v := range paramMap {
		if v != nil {
			switch val := v.(type) {
			case string:
				if val != "" {
					query.Add(k, val)
				}
			case float64:
				query.Add(k, fmt.Sprintf("%d", int64(val)))
			case int64:
				query.Add(k, fmt.Sprintf("%d", val))
			case int:
				query.Add(k, fmt.Sprintf("%d", val))
			}
		}
	}

	if len(query) > 0 {
		return fmt.Sprintf("%s?%s", path, query.Encode())
	}
	return path
}

// sendRequest 发送HTTP请求并解析响应
// method: HTTP方法（GET, POST等）
// path: API路径（不包含BaseURL）
// reqBody: 请求体（将被序列化为JSON）
// respBody: 响应体（将被反序列化，必须是指针类型）
func (c *AppBase) sendRequest(method, path string, reqBody, respBody interface{}, ctx context.Context, token string) error {
	// 构建请求URL
	url := fmt.Sprintf("%s%s", c.Config.BaseURL, path)

	// 处理 GET 请求的查询参数
	if method == http.MethodGet {
		url = buildQueryPath(url, reqBody)
		reqBody = nil // GET 请求不需要请求体
	}

	fmt.Println(fmt.Sprintf("sendRequest url => %s, req => %s ", url, util.JsonString(reqBody)))

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

	// 设置请求头
	httpClient.SetHeader("Accept", "application/json")
	httpClient.SetHeader("Authorization", "Bearer "+token)

	fmt.Println("getToken", token)

	// 如果有请求体，设置为JSON
	if reqBody != nil {
		httpClient.SetJSONBody(reqBody)
	}

	// 发送请求
	respData, statusCode, err := httpClient.Send()

	if err != nil {
		fmt.Println("sendRequest err", err)
		return err
	}

	// 400为业务错误，跳过报错进行解析
	if statusCode != http.StatusOK && statusCode != http.StatusBadRequest {
		return fmt.Errorf("unexpected status code: %d, response: %s", statusCode, string(respData))
	}

	// 如果需要解析响应
	if respBody != nil && respData != nil {
		if err := json.Unmarshal(respData, respBody); err != nil {
			return errors.New("failed to unmarshal response")
		}
	}

	fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(respBody), string(respData)))

	return nil
}

func (c *AppBase) BehaviorUpload(ctx context.Context, req map[string]interface{}, token string) error {

	err := c.sendRequest(http.MethodPost, "/ad_attribution/behavior_upload", req, nil, ctx, token)
	if err != nil {
		fmt.Println("BehaviorUpload err", err)
		return err
	}

	return nil
}

type CheckContentComplianceDatResp struct {
	Data CheckContentComplianceResp `json:"data"`
}

type CheckContentComplianceResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *AppBase) CheckContentCompliance(ctx context.Context, req map[string]interface{}, token string) (*CheckContentComplianceResp, error) {

	// 如果需要解析响应
	resp := &CheckContentComplianceDatResp{}

	err := c.sendRequest(http.MethodPost, "/api/content_audit_task/alltype", req, resp, ctx, token)
	if err != nil {
		fmt.Println("【echo】【CheckContentCompliance】 err", err)
		fmt.Printf("【echo】【CheckContentCompliance】 err resp=%v", resp)

		logx.Error("【echo】【CheckContentCompliance】【sendRequest】err，请检查请求地址是否正确", err)

		// 当请求异常，返回默认值
		checkContentComplianceResp := &CheckContentComplianceResp{
			Code:    1,
			Message: "内容审核请求异常，暂不影响主流程",
		}
		resp.Data = *checkContentComplianceResp
	}

	return &resp.Data, nil
}
