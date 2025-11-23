package explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"fmt"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetActivityWorksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetActivityWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetActivityWorksLogic {
	return &GetActivityWorksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetActivityWorksLogic) GetActivityWorks(req *types.GetActivityWorksReq) (resp *types.GetActivityWorksResp, err error) {
	resp = &types.GetActivityWorksResp{}

	// 参数验证
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	works := make([]types.Work, 0)
	total := 0

	// 从URL路径获取活动ID
	activityId, err := strconv.ParseInt(req.ActivityID, 10, 64)
	if err != nil {
		logx.Errorf("活动ID格式错误: %v", err)
		return nil, config.ErrorParameterInvalid
	}

	tempActivity, err := model.GetActivityById(l.svcCtx.DB, l.ctx, activityId)
	if err != nil || tempActivity == nil || tempActivity.Id == 0 {
		logx.Errorf("查询活动失败: %v", err)
		return nil, config.NewCodeError(404, "activity_not_found")
	}

	if req.PageNo == 1 {
		resp.Activity = types.SimpleActivity{
			Id:          tempActivity.Id,
			Name:        tempActivity.Name,
			Icon:        tempActivity.Icon.String,
			Description: tempActivity.Description,
			Status:      tempActivity.Status,
			Sort:        tempActivity.Sort,
			FromTime:    config.FormatTime(tempActivity.FromTime),
			ToTime:      config.FormatTime(tempActivity.ToTime),
		}
	}

	// 查询数据库
	bindWorks, bindTotal, err := model.GetActivityWorks(l.svcCtx.DB, l.ctx, activityId, req.PageNo, req.PageSize, req.Type)
	if err != nil {
		logx.Errorf("获取活动作品列表失败: %v", err)
		return nil, config.NewCodeError(404, "activity_not_found")
	}

	total = bindTotal

	workIds := make([]int64, 0, len(bindWorks))
	for _, work := range bindWorks {
		workIds = append(workIds, work.WorkId)
	}

	if req.Type == "include" {
		if len(workIds) > 0 {
			workInfos, err := model.GetWorkByIDs(l.svcCtx.DB, l.ctx, workIds)
			if err != nil {
				logx.Errorf("获取活动作品列表失败: %v", err)
				return nil, config.WrapError(err)
			}
			workMap := make(map[int64]*model.Work)
			for _, work := range workInfos {
				fmt.Println("workInfos", work.Id)
				workMap[work.Id] = work
			}

			for _, work := range bindWorks {
				fmt.Println("work", work.WorkId)
				workInfo, ok := workMap[work.WorkId]
				if !ok {
					continue
				}

				tempWork := types.Work{
					Id:          workInfo.Id,
					Name:        workInfo.Name,
					Type:        workInfo.Type,
					Status:      workInfo.Status,
					Avatar:      workInfo.Avatar,
					Favorites:   workInfo.Favorites,
					Visitors:    workInfo.Visitors,
					Description: workInfo.Description,
				}

				tempWork.Additional = workInfo.Additional

				works = append(works, tempWork)
			}
		}
	} else {
		allBindWorks, err := model.GetAllBindActivityWorks(l.svcCtx.DB, l.ctx, activityId, req.PageNo, req.PageSize, req.Type)
		if err != nil {
			logx.Errorf("获取活动作品列表失败: %v", err)
			return nil, config.WrapError(err)
		}

		allBindIds := make([]int64, 0, len(allBindWorks))
		for _, bind_work := range allBindWorks {
			allBindIds = append(allBindIds, bind_work.WorkId)
		}

		unBindWorks, unBindTotal, err := model.GetUnbindWorksAndTotal(l.svcCtx.DB, l.ctx, allBindIds, req.PageNo, req.PageSize, req.WorkType)
		if err != nil {
			logx.Errorf("获取活动作品列表失败: %v", err)
			return nil, config.WrapError(err)
		}

		total = int(unBindTotal)
		for _, work := range unBindWorks {
			tempWork := types.Work{
				Id:          work.Id,
				Name:        work.Name,
				Type:        work.Type,
				Status:      work.Status,
				Avatar:      work.Avatar,
				Favorites:   work.Favorites,
				Visitors:    work.Visitors,
				Description: work.Description,
			}

			tempWork.Additional = work.Additional

			works = append(works, tempWork)
		}
	}

	resp.Total = int64(total)
	resp.Works = works

	fmt.Println("workslen", len(works))

	return resp, nil
}
