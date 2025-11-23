package favorites

import (
	"context"
	"strconv"
	"time"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFavoriteWorksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFavoriteWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFavoriteWorksLogic {
	return &GetFavoriteWorksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFavoriteWorksLogic) GetFavoriteWorks(req *types.GetFavoriteWorksReq) (resp *types.GetFavoriteWorksResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)
	if userIdStr == "" {
		return &types.GetFavoriteWorksResp{
			Works: []types.FavoriteWorkInfo{},
		}, nil
	}

	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil {
		// return &types.GetFavoriteWorksResp{
		// 	Works: []types.FavoriteWorkInfo{},
		// }, nil
		return nil, err
	}

	// 设置默认值
	count := req.Count
	if count <= 0 {
		count = 20
	}
	if count > 100 {
		count = 100 // 限制最大数量
	}

	// 获取收藏作品列表
	works, err := model.GetFavoriteWorks(l.svcCtx.DB, l.ctx, userId, req.Type, count+1, req.From)
	if err != nil {
		logx.Error("获取收藏作品列表失败:", err)
		// return &types.GetFavoriteWorksResp{
		// 	Works: []types.FavoriteWorkInfo{},
		// }, nil
		return nil, err
	}

	// 构建响应
	resp = &types.GetFavoriteWorksResp{
		Works: make([]types.FavoriteWorkInfo, 0),
	}

	hasNext := len(works) > count
	if hasNext {
		works = works[:count] // 截取实际需要的数量
	}

	for _, work := range works {
		favoriteWorkInfo := types.FavoriteWorkInfo{
			Id:          work.Id,
			Name:        work.Name,
			Avatar:      work.Avatar,
			Favorites:   work.Favorites,
			Visitors:    work.Visitors,
			FavoritedAt: work.CreatedAt.Unix(), // 这里应该是favorited_at，但模型中没有join到favorites表的时间
			Additional:  work.Additional,
			CreatedAt:   work.CreatedAt.Unix(),
			UpdatedAt:   work.UpdatedAt.Unix(),
			Description: work.Description,
			Type:        work.Type,
		}
		resp.Works = append(resp.Works, favoriteWorkInfo)
	}

	// 设置下一页游标
	if hasNext && len(works) > 0 {
		// 使用最后一个作品的favorited_at作为下一页的from
		nextFrom := time.Unix(works[len(works)-1].CreatedAt.Unix(), 0).Format("2006-01-02 15:04:05")
		resp.Next = &nextFrom
	}

	// 获取总数（如果需要）
	if req.NeedTotal {
		total, err := model.GetFavoriteWorksCount(l.svcCtx.DB, l.ctx, userId, req.Type)
		if err == nil {
			resp.Total = &total
		}
	}

	return resp, nil
}
