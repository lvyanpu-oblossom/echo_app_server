package airequest

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/svc"
	"echo_app_golang/util"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func SendRequest(method, path string, reqBody, respBody interface{}, ctx context.Context, svcCtx *svc.ServiceContext) error {
	// 构建请求URL
	url := fmt.Sprintf("%s%s", config.GlobalConfig.ModelSystemMessageService.URL, path)

	fmt.Println(fmt.Sprintf("【ProcessSystemMessageCallback】sendRequest url => %s, req => %s ", url, util.JsonString(reqBody)))

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

	httpClient.SetTimeout(10)

	// 设置请求头
	httpClient.SetHeader("Accept", "application/json")

	// 如果有请求体，设置为JSON
	if reqBody != nil {
		httpClient.SetJSONBody(reqBody)
	}

	// 发送请求
	respData, statusCode, err := httpClient.Send()

	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return fmt.Errorf("【ProcessSystemMessageCallback】unexpected status code: %d, response: %s", statusCode, string(respData))
	}

	// 如果需要解析响应
	if respBody != nil && respData != nil {
		if err := json.Unmarshal(respData, respBody); err != nil {
			return errors.New("【ProcessSystemMessageCallback】failed to unmarshal response")
		}
	}

	// fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(respBody), string(respData)))s
	fmt.Println("【ProcessSystemMessageCallback】End")

	return nil
}
