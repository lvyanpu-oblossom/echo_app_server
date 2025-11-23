package model

import (
	"context"
	"database/sql"
	"echo_app_golang/internal/config"
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/uptrace/bun"
)

// FollowupPushInfo 用户推送信息表
type FollowupPushInfo struct {
	bun.BaseModel `bun:"table:followup_push_info"`

	Id           int64     `bun:"id,pk,autoincrement"`
	UserId       string    `bun:"user_id"`
	LastPushTime time.Time `bun:"last_push_time"` // 最后一次推送的时间
	PushInfo     string    `bun:"push_info"`      // JSON格式：[{"character1":3},{"character2":1}] 角色和次数，跨天时清空
	CreatedAt    time.Time `bun:"created_at"`
}

// PushInfoItem 推送信息项
type PushInfoItem struct {
	WorkId int64 `json:"work_id"`
	Count  int   `json:"count"`
}

// GetFollowupPushInfo 获取用户推送信息
func GetFollowupPushInfo(db *bun.DB, ctx context.Context, userId string) (*FollowupPushInfo, error) {
	var pushInfo FollowupPushInfo
	err := db.NewSelect().Model(&pushInfo).Where("user_id = ?", userId).Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, util.ParseDBQueryError(err)
	}
	return &pushInfo, nil
}

// CreateFollowupPushInfo 创建用户推送信息
func CreateFollowupPushInfo(db *bun.DB, ctx context.Context, userId string, characterId int64) (*FollowupPushInfo, error) {
	pushInfo := &FollowupPushInfo{
		UserId:       userId,
		CreatedAt:    time.Now().UTC(),
		LastPushTime: time.Now().UTC(),
		PushInfo:     fmt.Sprintf(`[{"work_id": %d, "count": 1}]`, characterId),
	}
	_, err := db.NewInsert().Model(pushInfo).Exec(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return pushInfo, nil
}

// UpdateFollowupPushInfo 更新用户推送信息
func UpdateFollowupPushInfo(db *bun.DB, ctx context.Context, userId string, lastPushTime time.Time, pushInfo []PushInfoItem) error {
	pushInfoJson, err := json.Marshal(pushInfo)
	if err != nil {
		return err
	}

	_, err = db.NewUpdate().Model((*FollowupPushInfo)(nil)).
		Set("last_push_time = ?", lastPushTime).
		Set("push_info = ?", string(pushInfoJson)).
		Where("user_id = ?", userId).
		Exec(ctx)

	return util.ParseDBQueryError(err)
}

// ParsePushInfo 解析推送信息JSON
func (f *FollowupPushInfo) ParsePushInfo() ([]PushInfoItem, error) {
	if f.PushInfo == "" {
		return []PushInfoItem{}, nil
	}

	var items []PushInfoItem
	err := json.Unmarshal([]byte(f.PushInfo), &items)
	if err != nil {
		return nil, err
	}
	return items, nil
}

// IsToday 检查是否是今天的推送信息 (使用UTC时间比较)
func (f *FollowupPushInfo) IsToday() bool {
	if f.LastPushTime.IsZero() {
		return false
	}

	now := time.Now().UTC()
	lastPush := f.LastPushTime.UTC()

	// 检查是否是同一天
	return now.Year() == lastPush.Year() &&
		now.YearDay() == lastPush.YearDay()
}

type WorkAndPersona struct {
	WorkId    int64 `bun:"work_id"`
	PersonaId int64 `bun:"persona_id"`
}

func SelectCharacterByPriorityRank(db *bun.DB, ctx context.Context, priority map[string]config.PriorityConfig, userId string, exceptedWorkIds []int64) ([]WorkAndPersona, error) {
	// 定义结果结构体
	type PriorityResult struct {
		WorkId          int64     `bun:"work_id"`
		PersonaId       int64     `bun:"persona_id"`
		DaysSinceLast   int       `bun:"days_since_last"`
		MessageCount    int       `bun:"message_count"`
		LastMessageTime time.Time `bun:"last_message_time"`
		Priority        int       `bun:"priority"`
	}

	// 构建有序的优先级条件（按优先级排序）
	type PriorityRule struct {
		Name   string
		Config config.PriorityConfig
	}

	var rules []PriorityRule
	for name, conf := range priority {
		rules = append(rules, PriorityRule{Name: name, Config: conf})
	}

	// 按优先级排序，确保CASE语句的正确顺序
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].Config.Priority < rules[j].Config.Priority
	})

	// 构建CASE语句
	caseSQL := "CASE "
	for _, rule := range rules {
		p := rule.Config
		caseSQL += fmt.Sprintf(`
			WHEN DATEDIFF(NOW(), MAX(works_messages.created_at)) BETWEEN %d AND %d 
			     AND COUNT(*) BETWEEN %d AND %d THEN %d `,
			p.DaysMin, p.DaysMax, p.MessageCountMin, p.MessageCountMax, p.Priority)
	}
	caseSQL += "ELSE 999 END"

	// 执行查询
	var results []PriorityResult
	query := db.NewSelect().
		ColumnExpr("works_messages.work_id").
		ColumnExpr("works_messages.persona_id").
		ColumnExpr("DATEDIFF(NOW(), MAX(works_messages.created_at)) as days_since_last").
		ColumnExpr("COUNT(*) as message_count").
		ColumnExpr("MAX(works_messages.created_at) as last_message_time").
		ColumnExpr("(?) as priority", bun.Safe(caseSQL)).
		Table("works_messages").
		Join("JOIN conversations AS c").
		JoinOn("c.user_id = works_messages.user_id").
		JoinOn("c.work_id = works_messages.work_id").
		JoinOn("c.persona_id = works_messages.persona_id").
		JoinOn("c.is_deleted = 0").
		Where("works_messages.user_id = ?", userId).
		Where("works_messages.type = 'text'").
		Group("works_messages.work_id", "works_messages.persona_id").
		Having("COUNT(*) >= 1").
		Order("priority ASC", "message_count DESC")

	if len(exceptedWorkIds) > 0 {
		query = query.Where("works_messages.work_id NOT IN (?)", bun.In(exceptedWorkIds))
	}

	err := query.Scan(ctx, &results)

	if err != nil {
		return nil, err
	}

	// 提取work_id列表
	var workAndPersonas []WorkAndPersona
	for _, result := range results {
		if result.Priority != 999 { // 只返回匹配优先级规则的
			fmt.Println("workId:", result.WorkId, "personaId:", result.PersonaId, "priority:", result.Priority)
			workAndPersonas = append(workAndPersonas, WorkAndPersona{WorkId: result.WorkId, PersonaId: result.PersonaId})
		}
	}

	return workAndPersonas, nil
}
