package model

import (
	"context"
	"database/sql"
	"echo_app_golang/util"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

const (
	BannerStatusActive   = "active"
	BannerStatusInactive = "inactive"
)

// Banner 横幅模型
type Banner struct {
	bun.BaseModel `bun:"table:banners"`

	Id         int64          `bun:"id,pk,autoincrement"`
	Name       string         `bun:"name"`
	Type       int            `bun:"type"`
	CoverUrl   sql.NullString `bun:"cover_url"`
	LinkUrl    sql.NullString `bun:"link_url"`
	ActivityID int64          `bun:"activity_id"`
	Status     string         `bun:"status"`
	Sort       int            `bun:"sort"`
	FromTime   time.Time      `bun:"from_time"`
	ToTime     time.Time      `bun:"to_time"`
	CreatedAt  time.Time      `bun:"created_at"`
	UpdatedAt  time.Time      `bun:"updated_at"`
}

// GetBanners 获取横幅列表
func GetBanners(db *bun.DB, ctx context.Context, bannerType string, pageNo, pageSize int, fromTime, toTime, idOrName string) ([]*Banner, int, error) {
	var banners []*Banner

	// 构建查询条件
	query := db.NewSelect().Model((*Banner)(nil))

	// 根据类型过滤
	if bannerType != "" && bannerType != "all" {
		query = query.Where("status = ?", bannerType)
	}

	// 时间范围查询
	if fromTime != "" && toTime != "" {
		location, _ := time.LoadLocation("Asia/Shanghai")

		fromTimeStamp, err := time.ParseInLocation(time.DateTime, fromTime, location)
		if err != nil {
			fmt.Println("fromTime 解析错误:", err)
			return nil, 0, err
		}
		fromTimeStamp = fromTimeStamp.UTC()

		toTimeStamp, err := time.ParseInLocation(time.DateTime, toTime, location)
		if err != nil {
			fmt.Println("toTime 解析错误:", err)
			return nil, 0, err
		}
		toTimeStamp = toTimeStamp.AddDate(0, 0, 1).UTC()
		query = query.Where("from_time >= ? AND to_time <= ?", fromTimeStamp, toTimeStamp)
	}

	// 名称或ID查询
	if idOrName != "" {
		query = query.Where("id = ? OR name LIKE ?", idOrName, "%"+idOrName+"%")
	}

	// 获取总数
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	// 获取分页数据
	offset := (pageNo - 1) * pageSize
	err = query.OrderExpr("sort ASC, created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(ctx, &banners)

	return banners, total, util.ParseDBQueryError(err)
}

// GetBannerById 根据ID获取横幅
func GetBannerById(db *bun.DB, ctx context.Context, id int64) (*Banner, error) {
	banner := &Banner{}
	err := db.NewSelect().Model(banner).
		Where("id = ?", id).
		Scan(ctx)

	return banner, util.ParseDBQueryError(err)
}

// CreateBanner 创建横幅
func CreateBanner(db *bun.DB, ctx context.Context, banner *Banner) error {
	banner.CreatedAt = time.Now()
	banner.UpdatedAt = time.Now()

	_, err := db.NewInsert().Model(banner).Exec(ctx)
	return err
}

// UpdateBanner 更新横幅
func UpdateBanner(db *bun.DB, ctx context.Context, id int64, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()

	query := db.NewUpdate().Model((*Banner)(nil)).Where("id = ?", id)

	// 动态设置更新字段
	for field, value := range updates {
		query = query.Set(field+" = ?", value)
	}

	_, err := query.Exec(ctx)
	return err
}

// DeleteBanner 删除横幅
func DeleteBanner(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewUpdate().Model((*Banner)(nil)).
		Set("status = 0").
		Where("id = ?", id).
		Exec(ctx)

	return err
}
