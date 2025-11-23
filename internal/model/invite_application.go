package model

import (
	"context"
	"database/sql"
	"echo_app_golang/util"
	"math/rand"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

// InviteApplication 邀请申请模型
type InviteApplication struct {
	bun.BaseModel `bun:"table:invite_applies"`

	Id             int64          `bun:"id,pk,autoincrement"`
	UserId         string         `bun:"user_id"`
	Email          string         `bun:"email"`
	Purpose        sql.NullString `bun:"purpose"`
	Status         string         `bun:"status"` // pending, approved, declined
	CreateTime     int64          `bun:"create_time"`
	ApproveTime    sql.NullInt64  `bun:"approve_time"`
	DeclineReason  sql.NullString `bun:"decline_reason"`
	InviteCode     sql.NullString `bun:"invite_code"`
	RewardConfigId sql.NullInt64  `bun:"reward_config_id"`
	Used           bool           `bun:"used"`
	UsedTime       sql.NullInt64  `bun:"used_time"`
	UsedBy         sql.NullString `bun:"used_by"`
	CreatedAt      time.Time      `bun:"created_at"`
	UpdatedAt      time.Time      `bun:"updated_at"`
}

// GetInviteApplicationsByUserId 获取用户的邀请申请
func GetInviteApplicationsByUserId(db *bun.DB, ctx context.Context, userId string) ([]*InviteApplication, error) {
	var applications []*InviteApplication
	err := db.NewSelect().Model(&applications).
		Where("user_id = ?", userId).
		Order("id DESC").
		Scan(ctx)
	return applications, util.ParseDBQueryError(err)
}

// GetInviteApplications 获取邀请申请列表（管理端）
func GetInviteApplications(db *bun.DB, ctx context.Context, status string, email string, startTime, endTime int64, page, pageSize int) ([]*InviteApplication, int, error) {
	var applications []*InviteApplication
	query := db.NewSelect().Model(&applications)

	// 状态筛选
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	// 邮箱筛选
	if email != "" {
		query = query.Where("email LIKE ?", "%"+email+"%")
	}

	// 时间范围筛选
	if startTime > 0 {
		query = query.Where("create_time >= ?", startTime)
	}
	if endTime > 0 {
		query = query.Where("create_time <= ?", endTime)
	}

	// 获取总数
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	// 获取分页数据
	offset := (page - 1) * pageSize
	err = query.Order("id DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(ctx)

	return applications, total, util.ParseDBQueryError(err)
}

// CreateInviteApplication 创建邀请申请
func CreateInviteApplication(db *bun.DB, ctx context.Context, application *InviteApplication) error {
	application.CreatedAt = time.Now()
	application.UpdatedAt = time.Now()
	_, err := db.NewInsert().Model(application).Exec(ctx)
	return err
}

// UpdateInviteApplication 更新邀请申请
func UpdateInviteApplication(db *bun.DB, ctx context.Context, id int64, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()

	query := db.NewUpdate().Model((*InviteApplication)(nil)).Where("id = ?", id)
	for field, value := range updates {
		query = query.Set(field+" = ?", value)
	}

	_, err := query.Exec(ctx)
	return err
}

func GetInviteApplicationByID(db *bun.DB, ctx context.Context, id int64) (*InviteApplication, error) {
	application := &InviteApplication{}
	err := db.NewSelect().Model(application).Where("id = ?", id).Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return application, nil
}

// GetInviteApplicationByCode 根据邀请码获取申请记录
func GetInviteApplicationByCode(db *bun.DB, ctx context.Context, inviteCode string) (*InviteApplication, error) {
	application := &InviteApplication{}
	err := db.NewSelect().Model(application).
		Where("invite_code = ?", strings.ToUpper(inviteCode)).
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return application, nil
}

// GenerateInviteCode 生成邀请码
func GenerateInviteCode(length int) string {
	// 使用简单的随机字符串生成，实际使用中可以使用更复杂的算法
	chars := "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	code := ""
	for i := 0; i < length; i++ {
		code += string(chars[rand.Intn(len(chars))])
	}
	return code
}

// CheckEmailExists 检查邮箱是否已有待审核的申请
func CheckEmailExists(db *bun.DB, ctx context.Context, email string) (bool, error) {
	count, err := db.NewSelect().Model((*InviteApplication)(nil)).
		Where("email = ?", email).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
