package ai

import (
	"bufio"
	"context"
	"database/sql"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type AIGenerateTypePath string

const (
	Outline        AIGenerateTypePath = "/api/gen_outlines"
	ChapterOutline AIGenerateTypePath = "/api/gen_detail_outlines"
)

type StreamingGenerator struct {
	modelUrl string
	w        http.ResponseWriter
	path     AIGenerateTypePath
	logx.Logger
}

func NewStreamingGenerator(modelUrl string, w http.ResponseWriter, path AIGenerateTypePath) *StreamingGenerator {
	return &StreamingGenerator{
		Logger:   logx.WithContext(context.Background()),
		modelUrl: modelUrl,
		w:        w,
		path:     path,
	}
}

type GenerateOutlineReq struct {
	Perspective  string   `json:"perspective"` // 'first'/'third' 第一人称/第三人称
	Tags         []string `json:"tags"`
	CustomDemand string   `json:"custom_demand"`
	Stream       string   `json:"stream"`
}

type GenerateChapterOutlineReq struct {
	Outlines string `json:"outlines"`
	Outline  string `json:"outline"`
	Stream   string `json:"stream"`
}

func (l *StreamingGenerator) HandleStreamingRequest(svcCtx *svc.ServiceContext, ctx context.Context, aiType string, req interface{}) error {
	httpResp, err := l.SendAIRequest(req)
	if err != nil {
		l.Error("Failed to send AI request", logx.Field("error", err.Error()))
		// 写入错误响应
		l.w.Header().Set("Content-Type", "application/json")
		l.w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(l.w, `{"error": "Failed to send AI request: %s"}`, err.Error())
		return err
	}
	defer httpResp.Body.Close()

	// 检查 AI 服务的响应状态
	if httpResp.StatusCode != http.StatusOK {
		l.Error("AI service returned non-200 status", logx.Field("status", httpResp.StatusCode))
		l.w.Header().Set("Content-Type", "application/json")
		l.w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(l.w, `{"error": "AI service returned status %d"}`, httpResp.StatusCode)
		return err
	}

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	err = l.handleResponse(httpResp.Body, svcCtx, ctx, aiType, req)
	return err
}

func (l *StreamingGenerator) SendAIRequest(req interface{}) (*http.Response, error) {
	// Create the request body
	// Convert to JSON
	reqJSON, err := json.Marshal(req)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	aiServiceURL := fmt.Sprintf("%s%s", l.modelUrl, l.path)
	l.Info("aiServiceURL: => ", aiServiceURL)

	// Create HTTP request
	fmt.Println(http.MethodPost, aiServiceURL, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, aiServiceURL, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	// 设置接口超时分钟为5分钟
	client := &http.Client{
		Timeout: 5 * time.Minute,
	}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	return httpResp, nil
}

// 安全的刷新缓冲区方法
func (l *StreamingGenerator) safeFlush(flusher http.Flusher) {
	if flusher != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					l.Error("Flush panic recovered", logx.Field("recover", r))
				}
			}()
			flusher.Flush()
		}()
	}
}

// Process the streaming response
func (l *StreamingGenerator) handleResponse(body io.ReadCloser, svcCtx *svc.ServiceContext, ctx context.Context, aiType string, req interface{}) error {
	scanner := bufio.NewScanner(body)

	// Stream response back to client
	flusher, ok := l.w.(http.Flusher)
	if !ok {
		l.Error("Streaming not supported")
		return fmt.Errorf("streaming not supported")
	}

	// 添加 nil 检查
	if flusher == nil {
		l.Error("Flusher is nil")
		return fmt.Errorf("flusher is nil")
	}

	var fullContent strings.Builder

	modelName := ""

	for scanner.Scan() {
		line := scanner.Text()
		l.Info("Received line", logx.Field("line", line))

		// 跳过空行
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}

		// 处理 SSE 格式
		if strings.HasPrefix(line, "data:") {
			line = strings.TrimPrefix(line, "data:")
			line = strings.TrimSpace(line)
		}

		// 跳过空的 data 行
		if len(line) == 0 {
			continue
		}

		// 跳过 SSE 的 [DONE] 标记
		if line == "[DONE]" {
			l.Info("Stream completed")
			break
		}

		// Parse the line as JSON
		var chunk struct {
			ModelName string `json:"model"`
			Choices   []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Created int64                  `json:"created"`
			Usage   map[string]interface{} `json:"usage"`
		}

		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			l.Error("Failed to parse chunk", logx.Field("error", err.Error()), logx.Field("line", line))
			continue
		}

		var err error
		var chapterJsonMap map[string]interface{}

		if chunk.Usage != nil {
			if aiType == "chapter_outline" {
				err, chapterJsonMap = l.parseMd(fullContent.String())
				if err != nil || chapterJsonMap == nil {
					fmt.Println("Failed to parse chapter outline")
					return fmt.Errorf("failed to parse chapter outline")
				}
			}

			aiContentId := l.saveToHistory(modelName, fullContent.String(), svcCtx, ctx, aiType, req)
			if aiContentId == 0 {
				fmt.Println("Failed to save to history")
				return fmt.Errorf("failed to save to history")
			}

			jsonResp := ""

			if aiType == "chapter_outline" {
				jsonResp = fmt.Sprintf("{\"content\":\"\", \"id\":%d, \"chapter_json\":%s, \"profile_json\":%s}", aiContentId, chapterJsonMap["chapter"].(string), chapterJsonMap["profile"].(string))
			} else {
				jsonResp = fmt.Sprintf("{\"content\":\"\", \"id\":%d}", aiContentId)
			}

			fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
			l.safeFlush(flusher)
			break
		}

		if len(chunk.Choices) == 0 {
			continue
		}

		if modelName == "" && chunk.ModelName != "" {
			modelName = chunk.ModelName
		}

		// Append to the full content
		fullContent.WriteString(chunk.Choices[0].Delta.Content)

		fixMsg := strings.ReplaceAll(chunk.Choices[0].Delta.Content, "\"", "\\\"")
		fixMsg = strings.ReplaceAll(fixMsg, "\n", "\\n")

		// Stream the chunk to the client
		jsonResp := fmt.Sprintf("{\"content\":\"%s\"}", fixMsg)
		fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
		l.safeFlush(flusher)
	}

	if err := scanner.Err(); err != nil {
		l.Error("Error reading stream", logx.Field("error", err.Error()))
		return fmt.Errorf("error reading stream: %w", err)
	}

	return nil
}

func (l *StreamingGenerator) saveToHistory(modelName, content string, svcCtx *svc.ServiceContext, ctx context.Context, aiType string, req interface{}) int64 {
	aiContentId := int64(0)
	if content == "" {
		return aiContentId
	}

	// Create response JSON for history
	responseData := map[string]interface{}{
		"model_name": modelName,
		"content":    content,
	}

	responseJSON, err := json.Marshal(responseData)
	if err != nil {
		l.Error("Failed to marshal history data", logx.Field("error", err.Error()))
		return aiContentId
	}

	// Create AI content record
	aiContent := &model.AIContent{
		ModelName: modelName,
		Type:      aiType,
		Response:  sql.NullString{String: string(responseJSON), Valid: true},
	}

	if req != nil {
		aiContent.Request = sql.NullString{
			String: util.MapToJSON(req),
			Valid:  true,
		}
	}

	createContent, err := model.CreateAIContent(svcCtx.DB, ctx, aiContent)
	if err != nil {
		fmt.Println("CreateLongAIContent error: ", err)
		return 0
	}

	return createContent.Id
}

func (l *StreamingGenerator) parseMd(content string) (error, map[string]interface{}) {
	markdown := util.InitMarkdown()
	sections, err := util.ParseMarkdown(markdown, content)

	if err != nil {
		fmt.Errorf("ParseMarkdown error: ", err)
		return fmt.Errorf("ParseMarkdown error: ", err), nil
	}

	chapterJson, profileJson := util.ParseChapterProfile(sections, 0)
	if chapterJson == "" || profileJson == "" {
		fmt.Errorf("Failed to parse chapter profile")
		return fmt.Errorf("Failed to parse chapter profile"), nil
	}

	return nil, map[string]interface{}{
		"chapter": chapterJson,
		"profile": profileJson,
	}
}
