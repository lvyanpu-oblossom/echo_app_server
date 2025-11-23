package ai

import (
	"bufio"
	"bytes"
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

const (
	// 测试用的message_id
	TestMessageID = "1"
)

// TestGetConversations 测试获取会话列表接口
func TestGetConversations(t *testing.T) {
	t.Run("获取会话列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations", BaseURL)).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.conversations").
			ExpectJSONFieldExists("data.next")
	})

	t.Run("获取会话列表带分页", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations", BaseURL)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("count", "10").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.conversations").
			PrintBody()
	})

	t.Run("获取会话列表带from参数", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations", BaseURL)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("from", "2024-01-01T00:00:00Z").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.conversations").
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations", BaseURL)).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestSendMessage 测试发送消息接口
func TestSendMessage(t *testing.T) {
	t.Run("发送单条消息", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/%s", BaseURL, "9")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"contents": []string{"你好，这是一条测试消息"},
				"stream":   false,
			}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.user_messages").
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation")
	})

	t.Run("发送多条消息", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"contents": []string{"第一条消息", "第二条消息", "第三条消息"},
				"stream":   false,
			}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.user_messages").
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation")
	})
}

// TestGetMessages 测试获取历史消息接口
func TestGetMessages(t *testing.T) {
	t.Run("获取历史消息", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/works/%s?count=10", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.messages").
			ExpectJSONFieldExists("data.next")
	})

	t.Run("获取历史消息带分页", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("count", "10").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.messages").
			PrintBody()
	})

	t.Run("获取历史消息带from参数", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("from", "2024-01-01T00:00:00Z").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.messages").
			PrintBody()
	})

	t.Run("获取不存在的会话消息", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/works/%s", BaseURL, "999999")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(404).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/works/%s", BaseURL, TestWorkID)).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestLikeMessage 测试点赞消息接口
func TestLikeMessage(t *testing.T) {
	t.Run("点赞消息", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, "12")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": 1,
				"comments": map[string]interface{}{
					"text": "这是一条评论",
				},
			}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.code").
			ExpectJSONFieldExists("data.message")
	})

	t.Run("点踩消息", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, TestMessageID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": -1,
				"comments": map[string]interface{}{
					"text": "这是一条负面评论",
				},
			}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.code").
			ExpectJSONFieldExists("data.message")
	})

	t.Run("取消点赞", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, TestMessageID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": 0,
				"comments":    map[string]interface{}{},
			}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.code").
			ExpectJSONFieldExists("data.message")
	})

	t.Run("无效的点赞状态", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, TestMessageID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": 2,
				"comments":    map[string]interface{}{},
			}).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})

	t.Run("点赞不存在的消息", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, "999999")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": 1,
				"comments":    map[string]interface{}{},
			}).
			SendAndValidate(t).
			ExpectStatusCode(404).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/like", BaseURL, TestMessageID)).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"like_status": 1,
				"comments":    map[string]interface{}{},
			}).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

func TestSendMultiMessages(t *testing.T) {
	for i := 0; i < 20; i++ {
		TestSendMessageNonStream(t)
	}
}

// TestSendMessageNonStream 测试发送消息接口（非流式）
func TestSendMessageNonStream(t *testing.T) {
	req := map[string]interface{}{
		"contents": []string{"你好，这是一条测试消息" + time.Now().Format("2006-01-02 15:04:05.000"), "这是第二条消息" + time.Now().Format("2006-01-02 15:04:05.000")},
		"stream":   false,
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	client := &http.Client{}
	reqHTTP, err := http.NewRequest("POST", fmt.Sprintf("%s/conversations/works/114", BaseURL), bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// 设置请求头
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", TestToken)

	// 发送请求
	resp, err := client.Do(reqHTTP)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))

	// 验证响应状态码
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode)
	}

	// 解析JSON响应
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	// 验证响应结构
	if data, ok := response["data"].(map[string]interface{}); ok {
		if _, ok := data["user_messages"]; !ok {
			t.Error("Expected user_messages field in response")
		}
		if _, ok := data["assistant_message"]; !ok {
			t.Error("Expected assistant_message field in response")
		}
		if _, ok := data["conversation"]; !ok {
			t.Error("Expected conversation field in response")
		}
	} else {
		t.Error("Expected data field in response")
	}
}

// TestSendMessageStream 测试发送消息接口（流式）
func TestSendMessageStream(t *testing.T) {
	req := map[string]interface{}{
		"contents": []string{"你好，这是一条流式测试消息", "这是第二条流式消息"},
		"stream":   true,
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	client := &http.Client{}
	reqHTTP, err := http.NewRequest("POST", fmt.Sprintf("%s/conversations/works/110", BaseURL), bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// 设置请求头
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", TestToken)

	// 发送请求
	resp, err := client.Do(reqHTTP)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Status Code: %d\n", resp.StatusCode)

	// 读取流式响应
	reader := bufio.NewReader(resp.Body)
	lineCount := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("Stream ended normally")
				break
			}
			fmt.Printf("Error reading stream: %v\n", err)
			break
		}
		lineCount++
		fmt.Printf("Received line %d: %s", lineCount, line)
	}

	if lineCount == 0 {
		t.Error("Expected to receive at least one line from stream")
	}
}

// TestSendMessageMultipleContents 测试发送多条消息
func TestSendMessageMultipleContents(t *testing.T) {
	req := map[string]interface{}{
		"contents": []string{
			"第一条消息：你好，AI助手",
			"第二条消息：我想和你聊天",
			"第三条消息：请给我讲个故事",
			"第四条消息：谢谢你的陪伴",
		},
		"stream": false,
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	client := &http.Client{}
	reqHTTP, err := http.NewRequest("POST", "http://localhost:8888/api/conversations/works/1", bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// 设置请求头
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJlY2hvX2FwcF90ZXN0IiwiZXhwIjozNTUxOTg5MTM3LCJpYXQiOjE3NTE5ODkxMzcsIm5hbWUiOiJVc2VyX3p4N1AzRSIsInN1YiI6IjE5NDI2MDkzNTcwODI0NjQyNTYifQ.vaweM3-zDWLF39imEKmTXFCnoSf1aV6G-wlkh5EiVYk")

	// 发送请求
	resp, err := client.Do(reqHTTP)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))

	// 验证响应状态码
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode)
	}

	// 解析JSON响应
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	// 验证响应结构
	if data, ok := response["data"].(map[string]interface{}); ok {
		if userMessages, ok := data["user_messages"].([]interface{}); ok {
			// 验证用户消息数量
			if len(userMessages) != 4 {
				t.Errorf("Expected 4 user messages, got %d", len(userMessages))
			}
		} else {
			t.Error("Expected user_messages array in response")
		}

		if _, ok := data["assistant_message"]; !ok {
			t.Error("Expected assistant_message field in response")
		}

		if _, ok := data["conversation"]; !ok {
			t.Error("Expected conversation field in response")
		}
	} else {
		t.Error("Expected data field in response")
	}
}

func TestSendMessageStream2MultiTimes(t *testing.T) {
	for i := 0; i < 10; i++ {
		TestSendMessageStream2(t)
	}
}

func TestSendMessageStream2(t *testing.T) {
	req := map[string]interface{}{
		"contents": []string{"你说呢"},
		"stream":   true,
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	client := &http.Client{}
	reqHTTP, err := http.NewRequest("POST", "http://localhost:8888/api/conversations/works/109", bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// 设置请求头
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NTI4MzAwMzksImlhdCI6MTc1MjgzMDAzOSwibmFtZSI6IuS9nOWutl94S1k1QlAiLCJzdWIiOiIxOTQ1Nzk2MTM0NzY1MDcyMzg0In0.iCPsY4npqtngFFXRyT4zxPQLF0dj14qlsgtANUVg3LE")

	// 发送请求
	resp, err := client.Do(reqHTTP)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("Status Code: %d\n", resp.StatusCode)

	// 读取流式响应
	reader := bufio.NewReader(resp.Body)
	lineCount := 0
	for {
		_, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("Stream ended normally")
				break
			}
			fmt.Printf("Error reading stream: %v\n", err)
			break
		}
		lineCount++
		// fmt.Printf("Received line %d: %s", lineCount, line)
	}

	if lineCount == 0 {
		t.Error("Expected to receive at least one line from stream")
	}

	fmt.Println("line count: ", lineCount)

	fmt.Println("--------------------------------")
}

// 发送消息，并删除会话
func TestDeleteConversation(t *testing.T) {
	util.NewHttpClient("DELETE", fmt.Sprintf("%s/conversations/%s", BaseURL, "30")).
		SetHeader("Authorization", TestToken).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		PrintBody()
}

// 测试发送call类型的消息

// TestSendMessageCall 测试发送消息接口（非流式）
func TestSendMessageCall(t *testing.T) {
	req := map[string]interface{}{
		"contents": []string{"你好，这是一条测试消息" + time.Now().Format("2006-01-02 15:04:05.000"), "这是第二条消息" + time.Now().Format("2006-01-02 15:04:05.000")},
		"stream":   false,
		"type":     "call",
		"extra":    map[string]interface{}{"call_type": "test"},
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	client := &http.Client{}
	reqHTTP, err := http.NewRequest("POST", "http://localhost:8888/api/conversations/works/7", bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// 设置请求头
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", TestToken)

	// 发送请求
	resp, err := client.Do(reqHTTP)
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response Body: %s\n", string(body))

	// 验证响应状态码
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode)
	}

	// 解析JSON响应
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	// 验证响应结构
	if data, ok := response["data"].(map[string]interface{}); ok {
		if _, ok := data["user_messages"]; !ok {
			t.Error("Expected user_messages field in response")
		}
		if _, ok := data["assistant_message"]; !ok {
			t.Error("Expected assistant_message field in response")
		}
		if _, ok := data["conversation"]; !ok {
			t.Error("Expected conversation field in response")
		}
	} else {
		t.Error("Expected data field in response")
	}
}

func TestSendMessageSystem(t *testing.T) {
	req := map[string]interface{}{
		"type": "system",
	}

	t.Run("发送系统消息成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/7", BaseURL)).
			SetJSONBody(req).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation")
	})
}

func TestSendMessageSystemWithVideoDuration(t *testing.T) {
	req := map[string]interface{}{
		"role": "system",
		"type": "video_call_duration",
		"extra": map[string]interface{}{
			"duration": 100,
		},
	}

	t.Run("发送系统消息成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/7", BaseURL)).
			SetJSONBody(req).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation")
	})
}

// 测试清除未读消息
func TestMarkAsRead(t *testing.T) {
	body := `{"persona_id": 1}`
	util.NewHttpClient("PATCH", fmt.Sprintf("%s/conversations/works/200/read", BaseURL)).
		SetHeader("Authorization", TestToken).
		SetBody([]byte(body)).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		PrintBody()
}

// TestAcceptEvent 测试接受事件接口
func TestAcceptEvent(t *testing.T) {
	t.Run("接受事件成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/works/messages/%s/accept", BaseURL, "8319")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation")
	})
}

// TestDeclineEvent 测试拒绝事件接口
func TestDeclineEvent(t *testing.T) {
	t.Run("拒绝事件成功", func(t *testing.T) {
		util.NewHttpClient("PATCH", fmt.Sprintf("%s/conversations/works/messages/%s/decline", BaseURL, "8316")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}
