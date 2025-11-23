package model

import (
	"context"
	"database/sql"
	"echo_app_golang/internal/config"
	"echo_app_golang/util"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/uptrace/bun"
)

const (
	MessageRoleSystem    = "system"
	MessageRoleUser      = "user"
	MessageRoleAssistant = "assistant"

	MessageTypeText                 = "text"                   // 文本消息
	MessageTypeCall                 = "call"                   // 通话消息
	MessageTypeUnlockMemoryFragment = "unlock_memory_fragment" // 解锁记忆片段
	MessageTypeMultiAgentEvent      = "multi_agent_event"      // 多智能体事件
)

// 系统消息类型
var MessagesTypeSystems = []string{
	"video_call_duration", // 视频通话时长
	"audio_call_duration", // 音频通话时长
}

// Conversation 会话模型
type Conversation struct {
	bun.BaseModel `bun:"table:conversations"`

	Id            int64     `bun:"id,pk,autoincrement"`
	UserId        string    `bun:"user_id"`
	WorkId        int64     `bun:"work_id"`
	PersonaId     int64     `bun:"persona_id"` // 人设ID
	Type          string    `bun:"type"`
	LastMessageId int64     `bun:"last_message_id"`
	CreatedAt     time.Time `bun:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at"`
	Unread        int       `bun:"unread"`
}

// Message 消息模型
type WorksMessage struct {
	bun.BaseModel `bun:"table:works_messages"`

	Id        int64                  `bun:"id,pk,autoincrement"`
	WorkId    int64                  `bun:"work_id"`
	UserId    string                 `bun:"user_id"`
	PersonaId int64                  `bun:"persona_id"` // 人设ID
	Role      string                 `bun:"role"`       // "user" | "assistant"
	Content   string                 `bun:"content"`
	Like      int                    `bun:"like"` // 0: 无; 1: 点赞; -1: 点踩
	Comments  sql.NullString         `bun:"comments"`
	CreatedAt time.Time              `bun:"created_at"`
	UpdatedAt time.Time              `bun:"updated_at"`
	Type      string                 `bun:"type"` // "text" | "call" | "system"
	Extra     map[string]interface{} `bun:"extra"`
	IsDeleted bool                   `bun:"is_deleted"`
}

// MessageDeleted 已删除消息模型
type MessageDeleted struct {
	bun.BaseModel `bun:"table:works_messages_deleted"`

	Id        int64          `bun:"id,pk,autoincrement"`
	WorkId    int64          `bun:"work_id"`
	UserId    string         `bun:"user_id"`
	Role      string         `bun:"role"` // "user" | "assistant"
	Content   string         `bun:"content"`
	Like      int            `bun:"like"` // 0: 无; 1: 点赞; -1: 点踩
	Comments  sql.NullString `bun:"comments"`
	CreatedAt time.Time      `bun:"created_at"`
	UpdatedAt time.Time      `bun:"updated_at"`
	DeletedAt time.Time      `bun:"deleted_at"`
}

// GetConversations 获取用户会话列表
func GetConversations(db *bun.DB, ctx context.Context, userId string, limit int, from string) ([]*Conversation, int, error) {
	query := db.NewSelect().Model((*Conversation)(nil)).
		Where("user_id = ?", userId).Where("is_deleted = ?", 0)

	// 分页处理
	if from != "" {
		if timestamp, err := time.Parse(time.RFC3339, from); err == nil {
			query = query.Where("updated_at < ?", timestamp)
		}
	}

	remainCount, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var conversations []*Conversation
	err = query.Order("updated_at DESC").
		Where("is_deleted = ?", 0).
		Limit(limit).
		Scan(ctx, &conversations)

	return conversations, remainCount, err
}

// GetConversationByWorkId 根据作品ID获取会话
func GetConversationByWorkId(db *bun.DB, ctx context.Context, userId string, workId int64) (*Conversation, error) {
	conversation := &Conversation{}
	err := db.NewSelect().Model(conversation).
		Where("user_id = ? AND work_id = ?", userId, workId).
		Where("is_deleted = ?", 0).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return conversation, nil
}

// CreateConversation 创建会话
func CreateConversation(db *bun.DB, ctx context.Context, userId string, workId int64, convType string) (*Conversation, error) {
	conversation := &Conversation{
		UserId:    userId,
		WorkId:    workId,
		Type:      convType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err := db.NewInsert().Model(conversation).Exec(ctx)
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

func UpdateConversationLastMessage(db *bun.DB, ctx context.Context, conversationId int64, messageId int64) error {
	_, err := db.NewUpdate().Model((*Conversation)(nil)).
		Set("last_message_id = ?", messageId).
		Set("is_deleted = ?", 0).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", conversationId).
		Exec(ctx)
	return err
}

func UpdateConversationLastMessageAndIncrUnread(db *bun.DB, ctx context.Context, conversationId int64, messageId int64) error {
	_, err := db.NewUpdate().Model((*Conversation)(nil)).
		Set("last_message_id = ?", messageId).
		Set("is_deleted = ?", 0).
		Set("unread = unread + 1").
		Set("updated_at = ?", time.Now()).
		Where("id = ?", conversationId).
		Exec(ctx)
	return err
}

// GetMessages 获取会话消息列表
func GetMessages(db *bun.DB, ctx context.Context, userId string, workId int64, personaID int64, limit int, from string) ([]*WorksMessage, error) {
	query := db.NewSelect().Model((*WorksMessage)(nil)).
		Where("user_id = ? AND work_id = ? AND persona_id = ?", userId, workId, personaID)

	// 分页处理
	if from != "" {
		// if timestamp, err := time.Parse(time.RFC3339, from); err == nil {
		// 	query = query.Where("created_at < ?", timestamp)
		// }
		value, err := strconv.ParseInt(from, 10, 64)
		if err == nil {
			query = query.Where("id < ?", value)
		}
	}

	var messages []*WorksMessage
	err := query.Order("id DESC").
		Limit(limit).
		Scan(ctx, &messages)

	return messages, err
}

// GetMessagesExceptCall 获取会话消息列表，不包含call类型的消息
func GetMessagesExceptCall(db *bun.DB, ctx context.Context, userId string, workId int64, limit int, from string, personaID int64) ([]*WorksMessage, error) {
	query := db.NewSelect().Model((*WorksMessage)(nil)).
		Where("user_id = ? AND work_id = ? AND persona_id = ? AND type != ? AND is_deleted = 0", userId, workId, personaID, MessageTypeCall)

	// 分页处理
	if from != "" {
		value, err := strconv.ParseInt(from, 10, 64)
		if err == nil {
			query = query.Where("id < ?", value)
		}
		// if timestamp, err := time.Parse(time.RFC3339, from); err == nil {
		// 	query = query.Where("created_at < ?", timestamp)
		// }
	}

	var messages []*WorksMessage
	err := query.Order("id DESC").
		Limit(limit).
		Scan(ctx, &messages)

	return messages, err
}

// CreateMessage 创建消息
func CreateMessage(db *bun.DB, ctx context.Context, workId int64, role string, content string, userId string, messageType string, extra map[string]interface{}, personaID int64) (*WorksMessage, error) {
	message := &WorksMessage{
		WorkId:    workId,
		Role:      role,
		UserId:    userId,
		PersonaId: personaID,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Type:      messageType,
		Extra:     extra,
	}

	fmt.Println("personaID:", personaID)

	// 若前一条消息是事件消息且is_accept==false则直接把这条事件消息的is_deleted设置为1
	lastMessage, err := GetLastMessage(db, ctx, userId, workId, personaID)
	if err == nil && lastMessage != nil {
		if lastMessage.Type == MessageTypeMultiAgentEvent && lastMessage.Extra != nil {
			if isAcceptI, ok := lastMessage.Extra["is_accept"]; ok {
				if isAccept, ok := isAcceptI.(bool); ok {
					if !isAccept {
						DeleteMessage(db, ctx, lastMessage.Id, userId)
					}
				}
			} else {
				DeleteMessage(db, ctx, lastMessage.Id, userId)
			}
		}
	}

	_, err = db.NewInsert().Model(message).Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 更新会话的更新时间
	_, err = db.NewUpdate().Model((*Conversation)(nil)).
		Set("updated_at = ?", time.Now()).
		Set("last_message_id = ?", message.Id).
		Set("is_deleted = ?", 0).
		Where("work_id = ?", workId).
		Where("user_id = ?", userId).
		Exec(ctx)

	return message, err
}

func DeleteMessage(db *bun.DB, ctx context.Context, messageId int64, userId string) error {
	_, err := db.NewUpdate().Model((*WorksMessage)(nil)).
		Set("is_deleted = ?", 1).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", messageId).
		Where("user_id = ?", userId).
		Exec(ctx)
	return err
}

func GetMessageByIdAndType(db *bun.DB, ctx context.Context, messageId int64, userId string) (*WorksMessage, error) {
	message := &WorksMessage{}
	err := db.NewSelect().Model(message).
		Where("id = ?", messageId).
		Where("user_id = ?", userId).
		Where("type = ?", MessageTypeMultiAgentEvent).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return message, nil
}

func AcceptMessage(db *bun.DB, ctx context.Context, messageId int64, userId string) (*WorksMessage, error) {
	message, err := GetMessageByIdAndType(db, ctx, messageId, userId)
	if err != nil {
		return nil, err
	}
	if message == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "message_not_found")
	}

	message.Extra["is_accept"] = true
	_, err = db.NewUpdate().Model(message).
		Set("extra = ?", message.Extra).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", messageId).
		Exec(ctx)
	return message, err
}

// UpdateMessageLike 更新消息点赞状态
func UpdateMessageLike(db *bun.DB, ctx context.Context, messageId int64, likeStatus int, comments string) error {
	_, err := db.NewUpdate().Model((*WorksMessage)(nil)).
		Set("`like` = ?", likeStatus).
		Set("comments = ?", comments).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", messageId).
		Exec(ctx)

	return err
}

// 系统消息回调接口更新extra
func UpdateMessageExtra(db *bun.DB, ctx context.Context, messageId int64, extra map[string]interface{}) error {
	_, err := db.NewUpdate().Model((*WorksMessage)(nil)).
		Set("extra = ?", extra).
		Where("id = ?", messageId).
		Exec(ctx)

	return err
}

// GetLastMessage 获取会话最后一条消息
func GetLastMessage(db *bun.DB, ctx context.Context, userId string, workId int64, personaID int64) (*WorksMessage, error) {
	message := &WorksMessage{}
	err := db.NewSelect().Model(message).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaID).
		Where("user_id = ?", userId).
		Order("id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return message, nil
}

// 获取最后几条Assistant消息
func GetUserAssistantLastMessages(db *bun.DB, ctx context.Context, userId string, workId int64, limit int, personaID int64) ([]*WorksMessage, error) {
	messages := []*WorksMessage{}
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaID).
		Order("id DESC").
		Where("role != ?", MessageRoleSystem).
		Limit(limit).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// 获取最后几条消息
func GetLastMessages(db *bun.DB, ctx context.Context, userId string, workId int64, limit int, personaID int64) ([]*WorksMessage, error) {
	messages := []*WorksMessage{}
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaID).
		Order("id DESC").
		Limit(limit).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// DeleteConversation 删除会话
func DeleteConversation(db *bun.DB, ctx context.Context, conversationId int64, userId string) error {
	// 开始事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. 获取会话信息
	conversation := &Conversation{}
	err = tx.NewSelect().Model(conversation).
		Where("id = ? AND user_id = ?", conversationId, userId).
		Where("is_deleted = ?", 0).
		Scan(ctx)
	if err != nil {
		return util.ParseDBQueryError(err)
	}

	// 2. 获取该会话的所有消息
	var messages []*WorksMessage
	err = tx.NewSelect().Model(&messages).
		Where("work_id = ? AND user_id = ?", conversation.WorkId, userId).
		Where("persona_id = ?", conversation.PersonaId).
		Scan(ctx, &messages)
	if err != nil {
		return err
	}

	// 3. 将消息移动到 message_deleted 表
	for _, message := range messages {
		deletedMessage := &MessageDeleted{
			Id:        message.Id,
			WorkId:    message.WorkId,
			UserId:    message.UserId,
			Role:      message.Role,
			Content:   message.Content,
			Like:      message.Like,
			Comments:  message.Comments,
			CreatedAt: message.CreatedAt,
			UpdatedAt: message.UpdatedAt,
			DeletedAt: time.Now(),
		}

		_, err = tx.NewInsert().Model(deletedMessage).Exec(ctx)
		if err != nil {
			return err
		}
	}

	// updatetime 25/09/17 删除conversation时不再删除works_messages 表中的消息
	// // 4. 删除 works_messages 表中的消息
	// _, err = tx.NewDelete().Model((*WorksMessage)(nil)).
	// 	Where("work_id = ? AND user_id = ?", conversation.WorkId, userId).
	// 	Where("persona_id = ?", conversation.PersonaId).
	// 	Exec(ctx)
	// if err != nil {
	// 	return err
	// }

	// 5. 删除会话
	_, err = tx.NewUpdate().Model((*Conversation)(nil)).
		Set("is_deleted = ?", 1).
		Set("updated_at = ?", time.Now()).
		Where("id = ? AND user_id = ?", conversationId, userId).
		Where("persona_id = ?", conversation.PersonaId).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 提交事务
	return tx.Commit()
}

// GetMessageById 根据消息ID获取消息
func GetMessageById(db *bun.DB, ctx context.Context, messageId int64) (*WorksMessage, error) {
	message := &WorksMessage{}
	err := db.NewSelect().Model(message).
		Where("id = ?", messageId).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return message, nil
}

// GetMessageByIds 根据消息ID获取消息
func GetMessageByIdsAndRole(db *bun.DB, ctx context.Context, messageIds []int64, role string) ([]*WorksMessage, error) {
	message := []*WorksMessage{}
	err := db.NewSelect().Model(&message).
		Where("id IN (?)", bun.In(messageIds)).
		Where("role = ?", role).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return message, nil
}

type WorksMessagesLog struct {
	bun.BaseModel `bun:"table:works_messages_log"`

	Id             int64     `bun:"id,pk,autoincrement"`
	AssistantMsgId int64     `bun:"assistant_msg_id"`
	UserMsgId      int64     `bun:"user_msg_id"`
	LlmRequest     string    `bun:"llm_request"`
	RagTime        int64     `bun:"rag_time"`
	LlmTime        int64     `bun:"llm_time"`
	InputTokens    int       `bun:"input_tokens"`
	OutputTokens   int       `bun:"output_tokens"`
	CreatedAt      time.Time `bun:"created_at"`
	UpdatedAt      time.Time `bun:"updated_at"`
	RagPrompt      string    `bun:"rag_prompt"`
	RagCost        int64     `bun:"rag_cost"`
	RequestId      string    `bun:"request_id"`
	RequestModel   string    `bun:"request_model"`
}

func CreateMessageLog(db *bun.DB, serviceCallInfo ServiceCallInfo) error {
	messageLog := &WorksMessagesLog{
		AssistantMsgId: serviceCallInfo.AssistantMsgId,
		UserMsgId:      serviceCallInfo.UserMsgId,
		LlmRequest:     serviceCallInfo.LLMRequest,
		RagTime:        serviceCallInfo.RagSearchTime,
		LlmTime:        serviceCallInfo.LlmTime,
		InputTokens:    serviceCallInfo.InputTokens,
		OutputTokens:   serviceCallInfo.OutputTokens,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		RagPrompt:      serviceCallInfo.RagPrompt,
		RagCost:        serviceCallInfo.RagCost,
		RequestId:      serviceCallInfo.LLMCallInfo.RequestId,
		RequestModel:   serviceCallInfo.LLMCallInfo.RequestModel,
	}

	_, err := db.NewInsert().Model(messageLog).Exec(context.Background())
	return err
}

type ServiceCallInfo struct {
	UserMsgId      int64  `json:"user_msg_id"`
	AssistantMsgId int64  `json:"assistant_msg_id"`
	LLMRequest     string `json:"llm_request"`
	RagSearchTime  int64  `json:"rag_search_time"`
	RagPrompt      string `json:"rag_prompt"`
	RagCost        int64  `json:"rag_cost"`
	LLMCallInfo
}
type LLMCallInfo struct {
	LlmTime      int64  `json:"llm_time"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	RequestId    string `json:"request_id"`
	RequestModel string `json:"request_model"`
}

// getTotalUnreadCount 获取用户未读消息总数
func GetTotalUnreadCount(db *bun.DB, ctx context.Context, userId string) (int, error) {
	var count int
	err := db.NewSelect().ColumnExpr("COALESCE(SUM(unread), 0)").
		Model((*Conversation)(nil)).
		Where("user_id = ?", userId).
		Where("is_deleted = ?", 0).
		Scan(ctx, &count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetUnreadCountByWorkId(db *bun.DB, ctx context.Context, userId string, workId int64) (int, error) {
	conversation := &Conversation{}
	err := db.NewSelect().
		Model(conversation).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("is_deleted = ?", 0).
		Scan(ctx)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}
	return conversation.Unread, nil
}

// UpdateConversationUnread 更新会话未读消息数
func UpdateConversationUnread(db *bun.DB, ctx context.Context, userId string, workId int64, unread int) error {
	_, err := db.NewUpdate().Model((*Conversation)(nil)).
		Set("unread = ?", unread).
		Set("updated_at = ?", time.Now()).
		Where("user_id = ? AND work_id = ?", userId, workId).
		Exec(ctx)
	return err
}

func GetLastUserMessage(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) (*WorksMessage, error) {
	message := &WorksMessage{}
	err := db.NewSelect().Model(message).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("role = ?", MessageRoleUser).
		Order("id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return message, nil
}

func GetLastUserMessages(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, limit int) (*[]*WorksMessage, error) {
	messages := &[]*WorksMessage{}
	err := db.NewSelect().Model(messages).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("role = ?", MessageRoleUser).
		Order("id DESC").
		Limit(limit).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return messages, nil
}

func GetLastEvents(db *bun.DB, userID string, workId, personaID int64, count int) ([]map[string]interface{}, error) {
	messages := &[]*WorksMessage{}
	err := db.NewSelect().Model(messages).
		Where("user_id = ?", userID).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaID).
		Where("type = ?", "multi_agent_event").
		Order("id DESC").
		Limit(count).
		Scan(context.Background())
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	if len(*messages) == 0 {
		return nil, nil
	}

	res := make([]map[string]interface{}, 0, len(*messages))
	for _, message := range *messages {
		res = append(res, message.Extra)
	}

	return res, nil
}

// 距离上次接受事件的轮数
func GetLastEvent(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64) (*WorksMessage, error) {
	var lastEvent *WorksMessage
	err := db.NewSelect().Model(lastEvent).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("extra->'$.is_accept' = ?", 1). // true=1, false=0
		Order("id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return lastEvent, nil
}

func GetLastFollowupMessages(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, limit int) ([]*WorksMessage, error) {
	var lastMessages []*WorksMessage
	err := db.NewSelect().Model(&lastMessages).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("extra->'$.is_followup' = ?", 1). // true=1, false=0
		Order("id DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return lastMessages, nil
}

func GetMessageCountAfter(db *bun.DB, userId string, workId int64, personaId int64, minMessageID int64) (int, error) {
	var count int
	err := db.NewSelect().
		Model((*ConversationsRounds)(nil)).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("id > ?", minMessageID).
		Scan(context.Background(), &count)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}
	return count, nil
}

func GetMessageCountByTime(db *bun.DB, ctx context.Context, userId string, startTime time.Time, endTime time.Time) (int, error) {
	count, err := db.NewSelect().
		Model((*WorksMessage)(nil)).
		Where("user_id = ?", userId).
		Where("role = ?", MessageRoleUser).
		// Where("created_at BETWEEN ? AND ?", startTime.Format("2006-01-02 15:04:05"), endTime.Format("2006-01-02 15:04:05")).
		Where("created_at BETWEEN ? AND ?", startTime.Format("2006-01-02 15:04:05.000"), endTime.Format("2006-01-02 15:04:05.000")). 
		Count(ctx)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}

	return count, nil
}

func GetUserMessageExists(db *bun.DB, ctx context.Context, userId string) (bool, error) {
	var workMsg *WorksMessage
	exists, err := db.NewSelect().Model(workMsg).
		Where("user_id = ? and role = ?", userId, "user").
		Exists(ctx)

	if err != nil {
		return true, err
	}

	return exists, nil
}

func GetMessagesByTimeStamp(db *bun.DB, ctx context.Context, userId string, workId int64, personaId int64, startTime time.Time, endTime time.Time) (*[]*WorksMessage, error) {
	messages := &[]*WorksMessage{}
	err := db.NewSelect().Model(messages).
		Where("user_id = ?", userId).
		Where("work_id = ?", workId).
		Where("persona_id = ?", personaId).
		Where("created_at BETWEEN ? AND ?", startTime.Format("2006-01-02 15:04:05.000"), endTime.Format("2006-01-02 15:04:05.000")).
		Column("role", "content").
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return messages, nil
}
