package conversations

import (
	"context"
	"echo_app_golang/internal/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
)

type EventCardInfo struct {
	EventCardTitle   string `json:"event_card_title"`
	EventCardType    string `json:"event_card_type"`
	EventCardContent string `json:"event_card_content"`
	EventCardReply   string `json:"character_reply"`
}

func (l *SendMessageLogic) GenerateEventCard(url string, apiKey string, reqData interface{}) (*EventCardInfo, error) {
	// Convert to JSON
	body, err := json.Marshal(reqData)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}
	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// 添加Bearer Token验证
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	fmt.Println("GenerateEventCard req data:", string(body))

	// Send the request
	client := &http.Client{
		Timeout: time.Second * 8,
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, resp body: %s", httpResp.StatusCode, err)
	}

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var aiResponse EventCardInfo
	if err := json.Unmarshal(respBody, &aiResponse); err != nil {
		return nil, err
	}

	return &aiResponse, nil

}

func (l *SendMessageLogic) prepareEventCardRequest(memorySystemRoleContent, systemRoleContent string) interface{} {
	var userAgents string
	relation := ""
	if l.persona != nil {
		userAgents = l.persona.Desc

		if l.persona.Extra != nil {
			if relI, ok := l.persona.Extra["relation"]; ok {
				if rel, ok := relI.(string); ok {
					relation = rel
				}
			}
		}
	}

	sex := "other"
	// 解析additional字段
	if genderI, ok := l.work.Additional["gender"]; ok {
		if gender, ok := genderI.(int); ok {
			if gender == 1 {
				sex = "male"
			} else if gender == 2 {
				sex = "female"
			}
		}
	}

	reqData := map[string]interface{}{
		"name":          l.work.Name,
		"sex":           sex,
		"messages":      l.getLastMessages(l.svcCtx.Config.EventCard.LastEventCount),
		"user_agents":   userAgents,
		"user_memory":   memorySystemRoleContent,
		"system_prompt": systemRoleContent,
		// 	"reputation":    l.reputation,
		"relation_desc": relation,
	}

	for key, value := range l.work.Extra {
		reqData[key] = value
	}

	eventList, err := model.GetLastEvents(l.svcCtx.DB, l.userID, l.workId, l.personaID, l.svcCtx.Config.EventCard.LastEventCount)
	if err != nil {
		logc.Error(l.ctx, "GetLastEvents failed, err: %v", err)
	}
	if eventList == nil {
		eventList = []map[string]interface{}{}
	}
	reqData["event_list"] = eventList
	return reqData
}
