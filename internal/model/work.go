package model

import (
	"context"
	"database/sql"
	"echo_app_golang/internal/types"
	"echo_app_golang/util"
	"strconv"
	"time"

	"github.com/uptrace/bun"
)

const (
	WorkTypeStory     = "story"
	WorkTypeCharacter = "character"
	AllRecommend = true // 所有都推荐
)

// Work 作品模型
type Work struct {
	bun.BaseModel `bun:"table:works"`

	Id              int64                  `bun:"id,pk,autoincrement"`
	AuthorId        string                 `bun:"author_id"`
	Name            string                 `bun:"name"`
	Type            string                 `bun:"type"`
	Status          int                    `bun:"status"`
	Avatar          string                 `bun:"avatar"`
	Description     string                 `bun:"description"`    // 新增：简介/描述
	ParentWorkId    int64                  `bun:"parent_work_id"` // 新增：父作品ID
	Favorites       int64                  `bun:"favorites"`
	Visitors        int64                  `bun:"visitors"`
	Exposure        int64                  `bun:"exposure"`
	ExposureRate    float64                `bun:"exposure_rate"`
	Additional      map[string]interface{} `bun:"additional"`
	Detail          map[string]interface{} `bun:"detail"`
	Detail2         map[string]interface{} `bun:"detail2"`
	Detail3         map[string]interface{} `bun:"detail3"`
	Extra           map[string]interface{} `bun:"extra"`
	RecommendStatus int                    `bun:"recommend_status"` // 推荐状态
	CreatedAt       time.Time              `bun:"created_at"`
	UpdatedAt       time.Time              `bun:"updated_at"`
	DeletedAt       *time.Time             `bun:"deleted_at"`
	IsDeleted       int                    `bun:"is_deleted"`
	TextPrompt      sql.NullString         `bun:"text_prompt"`
	CallPrompt      sql.NullString         `bun:"call_prompt"`
}

func (work *Work) ExtractBasicInfo() (*types.WorkBasicInfo, error) {
	workBasicInfo := types.WorkBasicInfo{
		Id:          work.Id,
		Name:        work.Name,
		Avatar:      work.Avatar,
		Additional:  work.Additional,
		Favorites:   work.Favorites,
		Visitors:    work.Visitors,
		CreatedAt:   work.CreatedAt.Unix(),
		UpdatedAt:   work.UpdatedAt.Unix(),
		Description: work.Description,
		Type:        work.Type,
	}
	return &workBasicInfo, nil
}

// Favorite 收藏模型
type Favorite struct {
	bun.BaseModel `bun:"table:works_favorites"`

	UserId      string    `bun:"user_id"`
	WorkId      int64     `bun:"works_id"`
	FavoritedAt time.Time `bun:"favorited_at"`
}

// GetWork 获取作品详情
func GetWork(db *bun.DB, ctx context.Context, workId int64) (*Work, error) {
	work := &Work{}
	err := db.NewSelect().Model(work).Where("id = ?", workId).Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return work, nil
}

// GetWork 获取作品详情
func GetWorkExludeExtra(db *bun.DB, ctx context.Context, workId int64) (*Work, error) {
	work := &Work{}
	err := db.NewSelect().Model(work).Where("id = ? AND is_deleted = 0", workId).ExcludeColumn("extra").Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return work, nil
}

// GetUser 获取用户信息
func GetUser(db *bun.DB, ctx context.Context, userId string) (*User, error) {
	user := &User{}
	err := db.NewSelect().Model(user).Where("id = ?", userId).Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}
	return user, nil
}

// CheckFavorite 检查是否已收藏
func CheckFavorite(db *bun.DB, ctx context.Context, userId string, workId int64) (bool, error) {
	count, err := db.NewSelect().Model((*Favorite)(nil)).
		Where("user_id = ? AND works_id = ?", userId, workId).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddFavorite 添加收藏
func AddFavorite(db *bun.DB, ctx context.Context, userId string, workId int64) error {
	favorite := &Favorite{
		UserId:      userId,
		WorkId:      workId,
		FavoritedAt: time.Now(),
	}

	_, err := db.NewInsert().Model(favorite).Exec(ctx)
	if err != nil {
		return err
	}

	// 更新作品收藏数
	_, err = db.NewUpdate().Model((*Work)(nil)).
		Set("favorites = favorites + 1").
		Where("id = ?", workId).
		Exec(ctx)

	return err
}

// RemoveFavorite 移除收藏
func RemoveFavorite(db *bun.DB, ctx context.Context, userId string, workId int64) error {
	_, err := db.NewDelete().Model((*Favorite)(nil)).
		Where("user_id = ? AND works_id = ?", userId, workId).
		Exec(ctx)
	if err != nil {
		return err
	}

	// 更新作品收藏数
	_, err = db.NewUpdate().Model((*Work)(nil)).
		Set("favorites = GREATEST(favorites - 1, 0)").
		Where("id = ?", workId).
		Exec(ctx)

	return err
}

// GetFavoriteWorks 获取收藏作品列表
func GetFavoriteWorks(db *bun.DB, ctx context.Context, userId int64, workType string, limit int, from string) ([]*Work, error) {
	query := db.NewSelect().
		Model((*Work)(nil)).
		Join("INNER JOIN works_favorites f ON work.id = f.works_id").
		Where("f.user_id = ? AND work.is_deleted = 0", userId)

	if workType != "" {
		query = query.Where("work.type = ?", workType)
	}

	if from != "" {
		query = query.Where("f.favorited_at < ?", from)
	}

	var works []*Work
	err := query.Order("f.favorited_at DESC").
		Limit(limit).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

// GetFavoriteWorksCount 获取收藏作品总数
func GetFavoriteWorksCount(db *bun.DB, ctx context.Context, userId int64, workType string) (int, error) {
	query := db.NewSelect().Model((*Favorite)(nil)).
		Where("user_id = ?", userId)

	if workType != "" {
		query = query.Where("type = ?", workType)
	}

	return query.Count(ctx)
}

// SearchWorks 搜索作品
func SearchWorks(db *bun.DB, ctx context.Context, workType string, keyword string, limit int, from string) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("status = ? AND is_deleted = ?", 3, 0)

	// 根据类型过滤
	if workType != "all" {
		query = query.Where("type = ?", workType)
	}

	// 根据关键词搜索
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	// 分页处理
	if from != "" {
		// 将from字符串转换为时间戳
		if timestamp, err := strconv.ParseInt(from, 10, 64); err == nil {
			fromTime := time.Unix(timestamp, 0)
			query = query.Where("created_at < ?", fromTime)
		}
	}

	var works []*Work
	err := query.Order("created_at DESC").
		Limit(limit).
		Scan(ctx, &works)

	return works, err
}

// SearchWorksCount 搜索作品总数
func SearchWorksCount(db *bun.DB, ctx context.Context, workType string, keyword string) (int, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("status = ? AND is_deleted = ?", 3, 0)

	// 根据类型过滤
	if workType != "all" {
		query = query.Where("type = ?", workType)
	}

	// 根据关键词搜索
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	return query.Count(ctx)
}

// GetRecommendWorks 获取推荐作品
func GetRecommendWorks(db *bun.DB, ctx context.Context, workType string, count int) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ?", 0, 3, 1)

	if workType != "" && workType != "all" {
		query = query.Where("type = ?", workType)
	}

	var works []*Work
	err := query.OrderExpr("RAND()").
		Limit(count).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

func GetRecommendCharacters(db *bun.DB, ctx context.Context, userId string, count int) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ? AND type = ?", 0, 3, 1, WorkTypeCharacter).
		Where("id NOT IN (select work_id from conversations where user_id = ?)", userId)

	var works []*Work
	err := query.OrderExpr("RAND()").
		Limit(count).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

func GetRecommendWorksOrderByVisitors(db *bun.DB, ctx context.Context, userId string, offset, limit int) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ? AND type = ?", 0, 3, 1, WorkTypeCharacter)

	if !AllRecommend {
		query = query.Where("id NOT IN (select work_id from conversations where user_id = ?)", userId)
	}
	
	var works []*Work
	err := query.Order("exposure_rate DESC").
		Limit(limit).
		Offset(offset).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

func GetTalkedWorksOrderByVisitors(db *bun.DB, ctx context.Context, userId string, offset, limit int) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ? AND type = ?", 0, 3, 1, WorkTypeCharacter)

	if !AllRecommend {
		query = query.Where("id IN (select work_id from conversations where user_id = ?)", userId)
	}

	var works []*Work
	err := query.OrderExpr("RAND()").
		Limit(limit).
		Offset(offset).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

func GetRecommendWorksCount(db *bun.DB, ctx context.Context, userId string) (int, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ? AND type = ?", 0, 3, 1, WorkTypeCharacter)

	if !AllRecommend {
		query = query.Where("id NOT IN (select work_id from conversations where user_id = ?)", userId)
	}
		
	count, err := query.Count(ctx)
	if err != nil {
		return 0, util.ParseDBQueryError(err)
	}

	return count, util.ParseDBQueryError(err)
}

func GetRecommendCharactersNoUser(db *bun.DB, ctx context.Context, count int) ([]*Work, error) {
	query := db.NewSelect().Model((*Work)(nil)).
		Where("is_deleted = ? AND status = ? AND recommend_status = ? AND type = ?", 0, 3, 1, WorkTypeCharacter)

	var works []*Work
	err := query.OrderExpr("RAND()").
		Limit(count).
		Scan(ctx, &works)

	return works, util.ParseDBQueryError(err)
}

func IncrWorkVisitors(db *bun.DB, ctx context.Context, workId int64, work *Work) error {
	if work.Exposure == 0 {
		work.Exposure = 1
	}
	exposureRate := float64(work.Visitors+1) / float64(work.Exposure)

	_, err := db.NewUpdate().Model((*Work)(nil)).
		Set("visitors = visitors + 1").
		Set("exposure_rate = ?", exposureRate).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", workId).
		Exec(ctx)
	return err
}

func IncrWorkExposure(db *bun.DB, ctx context.Context, workId int64, work *Work) error {
	if work.Visitors == 0 {
		work.Visitors = 1
	}
	exposureRate := float64(work.Visitors) / float64(work.Exposure+1)

	_, err := db.NewUpdate().Model((*Work)(nil)).
		Set("exposure = exposure + 1").
		Set("exposure_rate = ?", exposureRate).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", workId).
		Exec(ctx)
	return err
}

func GetWorkByIDs(db *bun.DB, ctx context.Context, ids []int64) ([]*Work, error) {
	var works []*Work
	query := db.NewSelect().Model((*Work)(nil)).Where("id IN (?)", bun.In(ids)).Where("is_deleted = 0")
	err := query.Scan(ctx, &works)
	return works, err
}

func GetUnbindWorksAndTotal(db *bun.DB, ctx context.Context, ids []int64, pageNo int, pageSize int, workType string) ([]*Work, int64, error) {
	var works []*Work
	query := db.NewSelect().Model(&works).Where("is_deleted = 0")
	if len(ids) > 0 {
		query = query.Where("id NOT IN (?)", bun.In(ids))
	}

	if workType != "" {
		query = query.Where("type = ?", workType)
	}
	count, err := query.Count(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	queryList := db.NewSelect().Model(&works).Where("is_deleted = 0")
	if workType != "" {
		queryList = queryList.Where("type = ?", workType)
	}
	if len(ids) > 0 {
		queryList = queryList.Where("id NOT IN (?)", bun.In(ids))
	}
	err = queryList.Offset((pageNo - 1) * pageSize).Limit(pageSize).Scan(ctx)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}
	return works, int64(count), err
}

func UpdateWork(db *bun.DB, ctx context.Context, workId int, updates map[string]interface{}) error {
	query := db.NewUpdate().Model((*Work)(nil)).Where("id = ?", workId)

	// 动态设置更新字段
	for field, value := range updates {
		query = query.Set(field+" = ?", value)
	}

	_, err := query.Exec(ctx)
	return err
}

// UpdateWorkStatus 更新作品状态（推荐状态和删除状态）
func UpdateWorkStatus(db *bun.DB, ctx context.Context, workId int64, recommendStatus int, isDeleted int) error {
	query := db.NewUpdate().Model((*Work)(nil)).
		Set("recommend_status = ?", recommendStatus).
		Set("is_deleted = ?", isDeleted).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", workId)

	// 根据删除状态设置 deleted_at
	if isDeleted != 0 {
		query = query.Set("deleted_at = ?", time.Now())
	} else {
		query = query.Set("deleted_at = ?", nil)
	}

	_, err := query.Exec(ctx)
	return err
}

// UpdateChildWorksStatus 更新子作品状态
func UpdateChildWorksStatus(db *bun.DB, ctx context.Context, parentWorkId int64, isDeleted int) error {
	query := db.NewUpdate().Model((*Work)(nil)).
		Set("is_deleted = ?", isDeleted).
		Set("updated_at = ?", time.Now()).
		Where("parent_work_id = ?", parentWorkId)

	// 根据删除状态设置 deleted_at
	if isDeleted != 0 {
		query = query.Set("deleted_at = ?", time.Now())
	} else {
		query = query.Set("deleted_at = ?", nil)
	}

	_, err := query.Exec(ctx)
	return err
}

func InsertWork(db *bun.DB, ctx context.Context, work *Work) (int64, error) {
	_, err := db.NewInsert().Model(work).Exec(ctx)
	return work.Id, err
}

// GetChildWorksCount 获取子作品数量
func GetChildWorksCount(db *bun.DB, ctx context.Context, parentWorkId int64) (int, error) {
	count, err := db.NewSelect().Model((*Work)(nil)).
		Where("parent_work_id = ?", parentWorkId).
		Count(ctx)
	return count, err
}
