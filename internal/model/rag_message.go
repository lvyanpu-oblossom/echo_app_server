package model

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type RagMessageRelation struct {
	bun.BaseModel `bun:"table:rag_message_relation"`

	Id        int64      `bun:"id,pk,autoincrement"`
	RagTaskId string     `bun:"rag_task_id"`
	MessageId int64      `bun:"message_id"`
	Status    string     `bun:"status"`
	CreatedAt time.Time  `bun:"created_at"`
	StartedAt *time.Time `bun:"started_at"`
	FailedAt  *time.Time `bun:"failed_at"`
}

// GetPendingRagMessages 获取待处理的RAG消息
func GetPendingRagMessages(db *bun.DB, ctx context.Context, offset, limit int) (regMessageRelations []*RagMessageRelation, err error) {
	// 首先尝试获取 rag_task_id 为空且 status 为空的记录
	err = db.NewSelect().Model(&regMessageRelations).
		Where("rag_task_id = ? AND status = ?", "", "").
		Offset(offset).
		Order("id ASC").
		Limit(limit).
		Scan(ctx)

	if err != nil {
		return nil, err
	}

	// 如果记录数量小于limit，则查找超时的记录（created_at > 1分钟）
	if len(regMessageRelations) < limit {
		timeoutThreshold := time.Now().Add(-time.Minute)
		timeoutMessages := make([]*RagMessageRelation, 0)
		err = db.NewSelect().Model(&timeoutMessages).
			Where("rag_task_id != ? AND started_at < ? and status = ?", "", timeoutThreshold, "").
			Order("id ASC").
			Limit(limit - len(regMessageRelations)).
			Scan(ctx)

		if err != nil {
			return nil, err
		}
		regMessageRelations = append(regMessageRelations, timeoutMessages...)
	}

	return regMessageRelations, nil
}

// CreateRagMessageRelation 创建RAG消息关系记录
func CreateRagMessageRelation(db *bun.DB, ctx context.Context, messageIds []int64) error {
	var relations []*RagMessageRelation
	for _, messageId := range messageIds {
		relation := &RagMessageRelation{
			RagTaskId: "", // 初始为空
			MessageId: messageId,
			Status:    "", // 初始为空
			CreatedAt: time.Now(),
		}
		relations = append(relations, relation)
	}

	_, err := db.NewInsert().Model(&relations).Exec(ctx)
	return err
}

// UpdateRagTaskId 更新RAG任务ID
func UpdateRagTaskId(db *bun.DB, ctx context.Context, messageIds []int64, ragTaskId string) error {
	_, err := db.NewUpdate().Model((*RagMessageRelation)(nil)).
		Set("rag_task_id = ?", ragTaskId).
		Set("started_at = ?", time.Now()).
		Where("message_id IN (?)", bun.In(messageIds)).
		Exec(ctx)
	return err
}

// DeleteByRagTaskId 根据RAG任务ID删除记录
func DeleteByRagTaskId(db *bun.DB, ctx context.Context, ragTaskId string) error {
	_, err := db.NewDelete().Model((*RagMessageRelation)(nil)).
		Where("rag_task_id = ?", ragTaskId).
		Exec(ctx)
	return err
}

// 执行RAG任务失败
func UpdateRagTaskFailed(db *bun.DB, ctx context.Context, ragTaskId string) error {
	_, err := db.NewUpdate().Model((*RagMessageRelation)(nil)).
		Set("status = ?", "failed").
		Set("failed_at = ?", time.Now()).
		Where("rag_task_id = ?", ragTaskId).
		Exec(ctx)
	return err
}
