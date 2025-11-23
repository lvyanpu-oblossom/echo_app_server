package conversations

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

const (
	memoryModelType = "Domestic"
)

func (l *SendMessageLogic) SearchLongMemory(user string, contents []string) (map[string]interface{}, error) {
	if len(contents) == 0 {
		return nil, nil
	}

	req := map[string]interface{}{
		"userid": user,
		"query":  strings.Join(contents, "\n"),
	}

	resp, err := l.SendRequest(req)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

var systemRoleTemplate = ""

// 创建系统角色内容
func (l *SendMessageLogic) CreateSystemRoleContent(user string, workID string, contents []string) (systemRoleContent string, ragSearchTime int64, ragCost int64, err error) {
	if systemRoleTemplate == "" {
		systemRoleTemplateFile := l.svcCtx.Config.LLMApi[memoryModelType].SystemRoleTemplateFile
		systemRoleTemplateBytes, err := os.ReadFile(systemRoleTemplateFile)
		if err != nil {
			fmt.Println("Read system role template file failed:", err)
			return "", 0, 0, err
		}
		systemRoleTemplate = string(systemRoleTemplateBytes)
	}

	// fmt.Println("systemRoleTemplate => \n", systemRoleTemplate)

	ragSearchStartTime := time.Now()
	res, err := l.SearchLongMemory(user+"-"+workID, contents)
	// res, err := l.SearchLongMemory("111_cyq", contents)
	if err != nil || res == nil || res["code"].(float64) == 1000 {
		fmt.Println("Search long memory failed:", err)
		return "", 0, 0, err
	}
	ragSearchTime = time.Now().Sub(ragSearchStartTime).Milliseconds()

	fmt.Println("Search long memory response => \n", res)

	// 将response解析为多个字段的prompt:user_info,preference,events_list
	groupPrompt := l.parseReponse2Fields(res)

	// 替换模版中的3个变量
	for _, prompt := range groupPrompt {
		fmt.Println("prompt => \n", prompt, len(prompt))
		// systemRoleContent = strings.Replace(systemRoleContent, "{"+group+"}", strings.Join(prompt, "\n"), 1)
		if prompt != nil && len(prompt) > 1 {
			systemRoleContent += strings.Join(prompt, "\n")
		}
	}

	if systemRoleContent != "" {
		systemRoleContent = systemRoleTemplate + "\n\n" + systemRoleContent
	}

	return systemRoleContent, ragSearchTime, int64(res["time_cost"].(float64) * 1000), nil
}

// 将response解析为多个字段的prompt:user_info,preference,events_list
func (l *SendMessageLogic) parseReponse2Fields(res map[string]interface{}) map[string][]string {
	groupPrompt := make(map[string][]string)
	for group := range l.svcCtx.Config.LongMemoryFieldGroups {
		groupPrompt[group] = make([]string, 0)
	}

	for group, value := range res {
		if group == "user_info" {
			m, ok := value.(map[string]interface{})
			fmt.Println("user_info => \n", m)
			if m != nil && len(m) > 0 && ok {
				groupPrompt[group] = append(groupPrompt[group], l.composePrompt(group, m))
			}
		} else {
			arr, ok := value.([]interface{})
			if ok {
				for _, m := range arr {
					mMap, ok := m.(map[string]interface{})
					if ok {
						groupPrompt[group] = append(groupPrompt[group], l.composePrompt(group, mMap))
					}
				}
			}
		}
		groupPrompt[group] = append([]string{l.svcCtx.Config.LongMemoryFieldGroups[group]["cn_key"]}, groupPrompt[group]...)
	}

	return groupPrompt
}

var groupAndFieldKeyAndDisplayName = make(map[string]map[string]string)

func (l *SendMessageLogic) composePrompt(group string, m map[string]interface{}) string {
	if len(groupAndFieldKeyAndDisplayName) == 0 {
		for group, fieldAndCName := range l.svcCtx.Config.LongMemoryFieldGroups {
			for k, v := range fieldAndCName {
				if _, ok := groupAndFieldKeyAndDisplayName[group]; !ok {
					groupAndFieldKeyAndDisplayName[group] = make(map[string]string)
				}
				groupAndFieldKeyAndDisplayName[group][k] = v
			}
		}
	}

	fieldKeyAndDisplayName, ok := groupAndFieldKeyAndDisplayName[group]
	if !ok {
		logx.Errorf("long memory group %s not found", group)
		return ""
	}

	prompt := ""
	for k, v := range m {
		if fmt.Sprintf("%v", v) == "" {
			continue
		}
		if fieldKeyAndDisplayName[k] == "" {
			continue
		}
		prompt += fmt.Sprintf("%s: %v\n", fieldKeyAndDisplayName[k], v)
	}
	return prompt
}

func (l *SendMessageLogic) SendRequest(req interface{}) (map[string]interface{}, error) {
	longMemoryServiceUrl := l.svcCtx.Config.LLMApi[memoryModelType].LongMemoryServiceUrl + "/search/v1"

	reqJSON, err := json.Marshal(req)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	aiServiceURL := longMemoryServiceUrl
	l.Info("aiServiceURL: => ", aiServiceURL)

	// Create HTTP request
	fmt.Println(http.MethodPost, aiServiceURL, string(reqJSON))
	httpReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, aiServiceURL, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	// 设置接口超时为2秒
	client := &http.Client{
		Timeout: 100 * time.Millisecond,
	}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		l.Error("Failed to read response body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		l.Error("Failed to send request to AI service", logx.Field("status_code", httpResp.StatusCode))
		return nil, fmt.Errorf("failed to send request: %v, error: %v", string(respBody), err)
	}

	var resp map[string]interface{}
	err = json.Unmarshal(respBody, &resp)
	if err != nil {
		l.Error("Failed to unmarshal response body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp, nil
}
