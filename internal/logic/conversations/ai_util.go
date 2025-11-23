package conversations

import (
	"bufio"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// 发送流式请求并将流式内容写入到writer中，最后返回完整内容
func (l *SendMessageLogic) sendStreamRequestAndSendResponse(reqBody interface{}) (string, model.LLMCallInfo, error) {
	var llmCallInfo model.LLMCallInfo
	llmStartTime := time.Now()
	httpResp, err := l.sendRequest(reqBody)

	reqBodyJson := util.MapToJSON(reqBody)
	fmt.Println("sendStreamRequest reqBodyJson => ", reqBodyJson)

	if err != nil {
		fmt.Println("sendRequest err => \n", err)
		return "", llmCallInfo, config.NewCodeError(http.StatusBadGateway, "Failed to connect remote model server")
	}

	defer httpResp.Body.Close()

	llmCallInfo.LlmTime = time.Now().Sub(llmStartTime).Milliseconds()

	if httpResp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(httpResp.Body)
		if err != nil {
			fmt.Println("ReadAll err => \n", err)
		}
		fmt.Println("err body => ", string(body))
		return "", llmCallInfo, fmt.Errorf("unexpected status code: %d, errbody: %s", httpResp.StatusCode, string(body))
	}

	// Process the streaming response
	scanner := bufio.NewScanner(httpResp.Body)

	// Use a buffer to accumulate the full content for history
	var fullContent strings.Builder

	// Stream response back to client
	flusher, ok := l.w.(http.Flusher)
	if !ok {
		l.Error("Streaming not supported")
		return "", llmCallInfo, fmt.Errorf("streaming not supported")
	}

	ch := make(chan bool, 10)
	defer func() {
		close(ch)
	}()
	timeout := l.svcCtx.Config.WeChatBot.LLMTimeoutSeconds
	if timeout > 0 {
		go func() {
			select {
			case <-ch:
			case <-time.After(time.Duration(timeout) * time.Second):
				err := l.svcCtx.WeChatBot.SendError("alert", "alert", "call LLM non stream timeout", "call LLM non stream timeout")
				if err != nil {
					l.Error("Failed to send error to WeChatBot", logx.Field("error", err.Error()))
				}
			}
			for range ch {
			}
		}()
	}

	requestId := ""
	requestModel := ""

	wordCount := 0
	for scanner.Scan() {
		ch <- true
		line := scanner.Text()
		line = strings.TrimPrefix(line, "data:")
		fmt.Println("line: => ", line)
		if len(line) == 0 {
			continue
		}

		if strings.TrimSpace(line) == "[DONE]" {
			continue
		}

		// Parse the line as JSON
		var chunk struct {
			Id      string `json:"id"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Model   string `json:"model"`
			Created int64  `json:"created"`
			Usage   struct {
				CompletionTokens    int `json:"completion_tokens"`
				PromptTokens        int `json:"prompt_tokens"`
				TotalTokens         int `json:"total_tokens"`
				PromptTokensDetails struct {
					CachedTokens int `json:"cached_tokens"`
				} `json:"prompt_tokens_details"`
				CompletionTokensDetails struct {
					ReasoningTokens int `json:"reasoning_tokens"`
				} `json:"completion_tokens_details"`
			} `json:"usage"`
		}

		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			l.Error("Failed to parse chunk", logx.Field("error", err.Error()), logx.Field("line", line))
			continue
		}

		if len(chunk.Choices) == 0 {
			continue
		}

		if strings.TrimSpace(chunk.Choices[0].Delta.Content) == "" {
			continue
		}

		// Append to the full content
		fullContent.WriteString(chunk.Choices[0].Delta.Content)
		wordCount += len([]rune(chunk.Choices[0].Delta.Content))

		fixMsg := strings.ReplaceAll(chunk.Choices[0].Delta.Content, "\"", "\\\"")
		fixMsg = strings.ReplaceAll(fixMsg, "\n", "\\n")

		// Stream the chunk to the client
		jsonResp := fmt.Sprintf("{\"content\":\"%s\"}", fixMsg)
		fmt.Fprintf(l.w, "{\"data\": %s}\n\n", jsonResp)

		// Prepare HTTP response for streaming
		l.w.Header().Set("Content-Type", "text/event-stream")
		l.w.Header().Set("Cache-Control", "no-cache")
		l.w.Header().Set("Connection", "keep-alive")
		l.w.WriteHeader(http.StatusOK)
		flusher.Flush()

		if chunk.Usage.PromptTokens > 0 {
			llmCallInfo.InputTokens = chunk.Usage.PromptTokens
		}
		if chunk.Usage.CompletionTokens > 0 {
			llmCallInfo.OutputTokens = chunk.Usage.CompletionTokens
		}

		if chunk.Id != "" && requestId == "" {
			requestId = chunk.Id
		}
		if chunk.Model != "" && requestModel == "" {
			requestModel = chunk.Model
		}
	}

	llmCallInfo.RequestId = requestId
	llmCallInfo.RequestModel = requestModel

	if err := scanner.Err(); err != nil {
		l.Error("Error reading stream", logx.Field("error", err.Error()))
		return "", llmCallInfo, fmt.Errorf("error reading stream: %w", err)
	}

	return fullContent.String(), llmCallInfo, nil
}

func (l *SendMessageLogic) mockSendStreamRequestAndSendResponse(reqBody interface{}) (string, model.LLMCallInfo, error) {
	return "TEST", model.LLMCallInfo{}, nil
}

func (l *SendMessageLogic) sendRequestAndParseResponse(reqBody interface{}) (*AiResponse, error) {
	httpResp, err := l.sendRequest(reqBody)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", httpResp.StatusCode)
	}

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var aiResponse AiResponse
	if err := json.Unmarshal(body, &aiResponse); err != nil {
		return nil, err
	}

	return &aiResponse, nil
}

func (l *SendMessageLogic) sendRequest(reqBody interface{}) (*http.Response, error) {
	modelInfo := config.GetDefaultLLMApiConfig()
	if modelInfo == nil {
		return nil, config.ErrorParameterInvalid
	}
	llmApi := l.svcCtx.Config.LLMApi[modelInfo.Region]
	aiServiceURL := llmApi.Url
	logx.Info("aiServiceURL: => ", aiServiceURL)
	apiKey := llmApi.Key

	// Convert to JSON
	body, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}
	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, aiServiceURL, strings.NewReader(string(body)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// 添加Bearer Token验证
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	return httpResp, nil
}

type AiResponse struct {
	Choices []struct {
		FinishReason string      `json:"finish_reason"`
		Index        int         `json:"index"`
		Logprobs     interface{} `json:"logprobs"`
		Message      struct {
			Content string `json:"content"`
			Role    string `json:"role"`
		} `json:"message"`
	} `json:"choices"`
	Created     int64  `json:"created"`
	Id          string `json:"id"`
	Model       string `json:"model"`
	ServiceTier string `json:"service_tier"`
	Object      string `json:"object"`
	Usage       struct {
		CompletionTokens    int `json:"completion_tokens"`
		PromptTokens        int `json:"prompt_tokens"`
		TotalTokens         int `json:"total_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
		CompletionTokensDetails struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	} `json:"usage"`
}
