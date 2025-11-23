package model

import (
	"context"
	"database/sql"
	"echo_app_golang/util"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

const (
	ActivityStatusUnlisted = "inactive" // 未上架
	ActivityStatusListed   = "active"   // 已上架
	ActivityTypeAll        = "all"      // 所有活动
)

// Activity 活动模型
type Activity struct {
	bun.BaseModel `bun:"table:activities"`

	Id          int64          `bun:"id,pk,autoincrement"`
	Name        string         `bun:"name"`
	Icon        sql.NullString `bun:"icon"`
	Description string         `bun:"description"`
	Status      string         `bun:"status"` // inactive:未上架，active:已上架
	Sort        int            `bun:"sort"`
	FromTime    time.Time      `bun:"from_time"`
	ToTime      time.Time      `bun:"to_time"`
	CreatedAt   time.Time      `bun:"created_at"`
	UpdatedAt   time.Time      `bun:"updated_at"`
}

// ActivityWork 活动作品关联模型
type ActivityWork struct {
	bun.BaseModel `bun:"table:activities_works"`

	Id         int64     `bun:"id,pk,autoincrement"`
	ActivityId int64     `bun:"activity_id"`
	WorkId     int64     `bun:"work_id"`
	Sort       int       `bun:"sort"`
	CreatedAt  time.Time `bun:"created_at"`
	UpdatedAt  time.Time `bun:"updated_at"`
}

// GetActivities 获取活动列表
func GetActivities(db *bun.DB, ctx context.Context, pageNo, pageSize int, activityStatus string, fromTime, toTime, idOrName string) ([]*Activity, int, error) {
	var query *bun.SelectQuery
	if activityStatus == ActivityTypeAll {
		query = db.NewSelect()
	} else {
		query = db.NewSelect().Where("status = ?", activityStatus)
	}
	// 获取总数
	total, err := query.
		Model((*Activity)(nil)).
		Count(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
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

	// 获取分页数据
	var activities []*Activity
	err = query.
		Model(&activities).
		OrderExpr("sort ASC, created_at DESC").
		Offset((pageNo - 1) * pageSize).
		Limit(pageSize).
		Scan(ctx)

	return activities, total, err
}

// GetActivityById 根据ID获取活动
func GetActivityById(db *bun.DB, ctx context.Context, id int64) (*Activity, error) {
	activity := &Activity{}
	err := db.NewSelect().Model(activity).
		Where("id = ?", id).
		Scan(ctx)

	return activity, util.ParseDBQueryError(err)
}

// CreateActivity 创建活动
func CreateActivity(db *bun.DB, ctx context.Context, activity *Activity) error {
	activity.CreatedAt = time.Now()
	activity.UpdatedAt = time.Now()

	_, err := db.NewInsert().Model(activity).Exec(ctx)
	return err
}

// UpdateActivity 更新活动
func UpdateActivity(db *bun.DB, ctx context.Context, id int64, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()

	query := db.NewUpdate().Model((*Activity)(nil)).Where("id = ?", id)

	// 动态设置更新字段
	for field, value := range updates {
		query = query.Set(field+" = ?", value)
	}

	_, err := query.Exec(ctx)
	return err
}

// DeleteActivity 删除活动
func DeleteActivity(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewUpdate().Model((*Activity)(nil)).
		Set("is_deleted = 1, deleted_at = ?", time.Now()).
		Where("id = ? AND is_deleted = 0", id).
		Exec(ctx)

	return err
}

// GetActivityWorks 获取活动作品列表（生成 display_sort 连号）
func GetActivityWorks(db *bun.DB, ctx context.Context, activityId int64, pageNo, pageSize int, includeType string) ([]*ActivityWork, int, error) {
	var works []*ActivityWork
	var err error
	query := db.NewSelect()
	total := 0

	query = query.Where("activity_id = ?", activityId)
	total, err = query.
		Model((*ActivityWork)(nil)).
		Count(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	// 获取分页数据
	query = db.NewSelect().
		Model(&works).
		OrderExpr("sort ASC, created_at DESC").
		Offset((pageNo - 1) * pageSize).
		Limit(pageSize)

	err = query.
		Where("activity_id = ?", activityId).
		Scan(ctx)

	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	return works, total, nil
}

func GetLastActivityWork(db *bun.DB, ctx context.Context, activityId int64) (*ActivityWork, error) {
	activityWork := &ActivityWork{}
	err := db.NewSelect().Model(activityWork).
		Where("activity_id = ?", activityId).
		OrderExpr("sort DESC").
		Limit(1).
		Scan(ctx)

	return activityWork, util.ParseDBQueryError(err)
}

// AddActivityWorks 添加活动作品
func AddActivityWorks(db *bun.DB, ctx context.Context, activityId int64, workIds []int64) error {
	// 获取当前最大排序值
	var maxSort int
	err := db.NewSelect().Model((*ActivityWork)(nil)).
		Column("sort").
		Where("activity_id = ?", activityId).
		OrderExpr("sort DESC").
		Limit(1).
		Scan(ctx, &maxSort)

	if err != nil && err != sql.ErrNoRows {
		return err
	}

	// 批量插入
	activityWorks := make([]*ActivityWork, 0, len(workIds))
	for i, workId := range workIds {
		activityWork := &ActivityWork{
			ActivityId: activityId,
			WorkId:     workId,
			Sort:       maxSort + i + 1,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		activityWorks = append(activityWorks, activityWork)
	}

	_, err = db.NewInsert().Model(&activityWorks).Exec(ctx)
	return err
}

// RemoveActivityWorks 移除活动作品
func RemoveActivityWorks(db *bun.DB, ctx context.Context, activityId int64, workIds []int64) error {
	_, err := db.NewDelete().Model((*ActivityWork)(nil)).
		Where("activity_id = ? AND work_id IN (?)", activityId, bun.In(workIds)).
		Exec(ctx)

	return err
}

// TopActivityWork 将作品置顶
func TopActivityWork(db *bun.DB, ctx context.Context, activityId, workId int64) error {
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// 获取当前最小排序值
		var minSort int
		err := tx.NewSelect().
			Model((*ActivityWork)(nil)).
			Column("sort").
			Where("activity_id = ?", activityId).
			OrderExpr("sort ASC").
			Limit(1).
			Scan(ctx, &minSort)

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				// 没有作品时，从 0 开始
				minSort = 0
			} else {
				return err
			}
		}

		// 更新作品排序为最小值减1
		_, err = tx.NewUpdate().
			Model((*ActivityWork)(nil)).
			Set("sort = ?", minSort-1).
			Set("updated_at = ?", time.Now()).
			Where("activity_id = ? AND work_id = ?", activityId, workId).
			Exec(ctx)

		return err
	})
}

// BottomActivityWork 将作品置底
func BottomActivityWork(db *bun.DB, ctx context.Context, activityId, workId int64) error {
	// 获取当前最大排序值
	var maxSort int
	err := db.NewSelect().Model((*ActivityWork)(nil)).
		Column("sort").
		Where("activity_id = ?", activityId).
		OrderExpr("sort DESC").
		Limit(1).
		Scan(ctx, &maxSort)

	if err != nil {
		return err
	}

	// 更新作品排序为最大值加1
	_, err = db.NewUpdate().Model((*ActivityWork)(nil)).
		Set("sort = ?, updated_at = ?", maxSort+1, time.Now()).
		Where("activity_id = ? AND work_id = ?", activityId, workId).
		Exec(ctx)

	return err
}

// GetActivityWorks 获取活动作品列表（生成 display_sort 连号）
func GetAllBindActivityWorks(db *bun.DB, ctx context.Context, activityId int64, pageNo, pageSize int, includeType string) ([]*ActivityWork, error) {
	var works []*ActivityWork
	var err error

	err = db.NewSelect().
		Model(&works).
		Where("activity_id = ?", activityId).
		Scan(ctx)

	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return works, nil
}
