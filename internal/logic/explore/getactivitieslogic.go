package explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetActivitiesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetActivitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetActivitiesLogic {
	return &GetActivitiesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetActivitiesLogic) GetActivities(req *types.GetActivitiesReq) (resp *types.GetActivitiesResp, err error) {
	// 参数验证
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 查询数据库
	activities, total, err := model.GetActivities(l.svcCtx.DB, l.ctx, req.PageNo, req.PageSize, req.Type, req.FromTime, req.ToTime, req.IdOrName)
	if err != nil {
		logx.Errorf("获取活动列表失败: %v", err)
		return nil, config.WrapError(err)
	}

	// 构建响应
	resp = &types.GetActivitiesResp{
		Total:      int64(total),
		Activities: make([]types.Activity, 0, len(activities)),
	}

	for _, activity := range activities {
		activityItem := types.Activity{
			Id:          activity.Id,
			Name:        activity.Name,
			Icon:        activity.Icon.String,
			Description: activity.Description,
			Status:      activity.Status,
			Sort:        activity.Sort,
			FromTime:    config.FormatTime(activity.FromTime),
			ToTime:      config.FormatTime(activity.ToTime),
		}

		if req.SubWorkCount > 0 {
			bindWorks, bindTotal, err := model.GetActivityWorks(l.svcCtx.DB, l.ctx, activity.Id, 1, req.SubWorkCount, req.Type)
			if err != nil {
				logx.Errorf("获取活动作品列表失败: %v", err)
				break
			}

			activityItem.Works = make([]types.Work, 0, bindTotal)

			if bindWorks != nil && len(bindWorks) > 0 {
				workIds := make([]int64, 0, len(bindWorks))
				for _, work := range bindWorks {
					workIds = append(workIds, work.WorkId)
				}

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

					activityItem.Works = append(activityItem.Works, tempWork)
				}
			}
		}

		resp.Activities = append(resp.Activities, activityItem)
	}

	if err != nil {
		return nil, config.WrapError(err)
	}

	return resp, nil
}
