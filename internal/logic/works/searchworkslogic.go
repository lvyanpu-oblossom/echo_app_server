package works

import (
	"context"
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchWorksLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	workType string
}

func NewSearchWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext, workType string) *SearchWorksLogic {
	return &SearchWorksLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		workType: workType,
	}
}

func (l *SearchWorksLogic) SearchWorks(req *types.SearchWorksReq) (resp *types.SearchWorksResp, err error) {
	// 验证作品类型
	validTypes := map[string]bool{
		"all":       true,
		"story":     true,
		"character": true,
		"agent":     true,
		"interact":  true,
	}
	if !validTypes[l.workType] {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_work_type")
	}

	// 设置默认值
	if req.Count <= 0 {
		req.Count = 20
	}

	// 搜索作品
	works, err := model.SearchWorks(l.svcCtx.DB, l.ctx, l.workType, req.Keyword, req.Count, req.From)
	if err != nil {
		logx.Error("搜索作品失败:", err)
		return nil, err
	}

	// 构建响应
	workBasicInfos := make([]types.WorkBasicInfo, 0, len(works))
	for _, work := range works {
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
		workBasicInfos = append(workBasicInfos, workBasicInfo)
	}

	resp = &types.SearchWorksResp{
		Works: workBasicInfos,
	}

	// 如果需要总数
	if req.NeedTotal {
		total, err := model.SearchWorksCount(l.svcCtx.DB, l.ctx, l.workType, req.Keyword)
		if err != nil {
			logx.Error("获取搜索作品总数失败:", err)
		} else {
			resp.Total = &total
		}
	}

	// 设置下一页标识
	if len(works) == req.Count {
		lastWork := works[len(works)-1]
		next := strconv.FormatInt(lastWork.CreatedAt.Unix(), 10)
		resp.Next = &next
	}

	return resp, nil
}
