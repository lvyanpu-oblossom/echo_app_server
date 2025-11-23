package rag

import (
	"context"
	"fmt"
	"time"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"echo_app_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type RagQueryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRagQueryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RagQueryLogic {
	return &RagQueryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RagQueryLogic) RagQuery(req *types.RagQueryReq) (resp *types.RagQueryResp, err error) {
	limit := 100
	if req.Count > 0 {
		limit = req.Count
	}
	offset := 0
	// 待处理的RAG消息
	toProcessUserMessageMap := make(map[string][]*model.WorksMessage)
	hasMore := true
	for hasMore {
		toProcessUserMessageMap, hasMore, err = l.queryToProcessMessages(offset, limit)
		if err != nil {
			return nil, err
		}
		// 如果获取到的消息数量大于0，或者没有更多消息，则退出循环
		if len(toProcessUserMessageMap) > 0 || !hasMore {
			break
		}
		offset += limit
	}

	processingMessageIds := make([]int64, 0)
	userContentsMap := make(map[string][]string)
	for id, messages := range toProcessUserMessageMap {
		for _, message := range messages {
			userContentsMap[id] = append(userContentsMap[id], message.Content)
			processingMessageIds = append(processingMessageIds, message.Id)
		}
	}

	// 更新这些消息的rag_task_id
	ragTaskID := util.CreateUUID()
	err = model.UpdateRagTaskId(l.svcCtx.DB, l.ctx, processingMessageIds, ragTaskID)
	if err != nil {
		return nil, err
	}

	// 构建响应数据
	userContents := make([]types.UserContentInfo, 0)
	for userID, contents := range userContentsMap {
		userContents = append(userContents, types.UserContentInfo{
			UserID:  userID,
			Content: contents,
		})
	}

	resp = &types.RagQueryResp{
		TaskID: ragTaskID,
		Data:   userContents,
	}

	return resp, nil
}

func (l *RagQueryLogic) queryToProcessMessages(offset, limit int) (toProcessUserMessageMap map[string][]*model.WorksMessage, hasMore bool, err error) {
	// 获取待处理的RAG消息
	regMessageRelations, err := model.GetPendingRagMessages(l.svcCtx.DB, l.ctx, offset, limit)
	if err != nil {
		logx.Error("获取待处理RAG消息失败:", err)
		return nil, hasMore, err
	}

	// 没有待处理的消息，返回空响应
	if len(regMessageRelations) == 0 {
		return nil, hasMore, nil
	}

	// 如果获取到的消息数量等于limit，则还有更多消息
	if len(regMessageRelations) == limit {
		hasMore = true
	}

	messageIds := make([]int64, 0)
	for _, message := range regMessageRelations {
		messageIds = append(messageIds, message.MessageId)
	}

	// 获取message_id对应的content
	workMessages, err := model.GetMessageByIdsAndRole(l.svcCtx.DB, l.ctx, messageIds, model.MessageRoleUser)
	if err != nil {
		return nil, hasMore, err
	}

	messageMap := make(map[int64]string)
	for _, message := range workMessages {
		messageMap[message.Id] = message.Content
	}

	userMessageMap := make(map[string][]*model.WorksMessage)
	for _, message := range workMessages {
		id := fmt.Sprintf("%s-%d", message.UserId, message.WorkId)
		userMessageMap[id] = append(userMessageMap[id], message)
	}

	toProcessUserMessageMap = make(map[string][]*model.WorksMessage)

	for id, messages := range userMessageMap {
		if len(messages) >= 10 { // 如果消息数量大于等于10
			toProcessUserMessageMap[id] = messages
		} else if time.Since(messages[len(messages)-1].CreatedAt) >= 10*time.Minute { // 最后一条消息创建时间距现在>=10分钟
			toProcessUserMessageMap[id] = messages
		}
	}

	return toProcessUserMessageMap, hasMore, nil
}
