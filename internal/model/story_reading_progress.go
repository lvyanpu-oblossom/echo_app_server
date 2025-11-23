package model

import (
	"context"
	"echo_app_golang/util"
	"time"

	"github.com/uptrace/bun"
)

// StoryReadingProgress 故事阅读进度模型
type StoryReadingProgress struct {
	bun.BaseModel `bun:"table:story_reading_progress"`

	WorksId  int64     `bun:"works_id,pk"`
	UserId   string    `bun:"user_id,pk"`
	Chapter  int       `bun:"chapter"`
	Offset   int       `bun:"offset"`
	CreateAt time.Time `bun:"create_at"`
	UpdateAt time.Time `bun:"update_at"`
}

// GetStoryReadingProgress 获取故事阅读进度
func GetStoryReadingProgress(db *bun.DB, ctx context.Context, worksId int64, userId string) (*StoryReadingProgress, error) {
	progress := &StoryReadingProgress{}
	err := db.NewSelect().Model(progress).
		Where("works_id = ? AND user_id = ?", worksId, userId).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return progress, nil
}

// UpsertStoryReadingProgress 更新或插入故事阅读进度
func UpsertStoryReadingProgress(db *bun.DB, ctx context.Context, worksId int64, userId string, chapter int, offset int) (isNew bool, err error) {
	progress := &StoryReadingProgress{
		WorksId:  worksId,
		UserId:   userId,
		Chapter:  chapter,
		Offset:   offset,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}

	// check if the record exists
	exists, err := db.NewSelect().Model(progress).
		Where("works_id = ? AND user_id = ?", worksId, userId).
		Exists(ctx)
	if err != nil {
		return false, err
	}
	isNew = !exists

	_, err = db.NewInsert().Model(progress).
		On("DUPLICATE KEY UPDATE").
		Set("chapter = ?", chapter).
		Set("offset = ?", offset).
		Set("update_at = ?", time.Now()).
		Exec(ctx)

	if err != nil {
		return false, err
	}

	return isNew, nil
}

// DeleteStoryReadingProgress 删除故事阅读进度
func DeleteStoryReadingProgress(db *bun.DB, ctx context.Context, worksId int64, userId string) error {
	_, err := db.NewDelete().Model((*StoryReadingProgress)(nil)).
		Where("works_id = ? AND user_id = ?", worksId, userId).
		Exec(ctx)
	return err
}

// GetUserReadingProgress 获取用户的所有阅读进度
func GetUserReadingProgress(db *bun.DB, ctx context.Context, userId string) ([]*StoryReadingProgress, error) {
	var progresses []*StoryReadingProgress
	err := db.NewSelect().Model(&progresses).
		Where("user_id = ?", userId).
		Order("update_at DESC").
		Scan(ctx)
	return progresses, err
}

// GetWorkReadingProgress 获取作品的所有阅读进度（用于统计）
func GetWorkReadingProgress(db *bun.DB, ctx context.Context, worksId int64) ([]*StoryReadingProgress, error) {
	var progresses []*StoryReadingProgress
	err := db.NewSelect().Model(&progresses).
		Where("works_id = ?", worksId).
		Order("update_at DESC").
		Scan(ctx)
	return progresses, err
}

func GetWorkUserReadingProgress(db *bun.DB, ctx context.Context, worksId int64, userId string) (*StoryReadingProgress, error) {
	progress := &StoryReadingProgress{}
	err := db.NewSelect().Model(progress).
		Where("works_id = ? AND user_id = ?", worksId, userId).
		Order("update_at DESC").
		Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return progress, nil
}
