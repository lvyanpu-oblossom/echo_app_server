package manage_explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateActivityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateActivityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateActivityLogic {
	return &UpdateActivityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateActivityLogic) UpdateActivity(req *types.UpdateActivityReq) error {
	// 从URL路径获取活动ID
	activityId, err := strconv.ParseInt(req.ActivityID, 10, 64)
	if err != nil {
		logx.Errorf("活动ID格式错误: %v", err)
		return config.ErrorParameterInvalid
	}

	// 验证活动是否存在
	activity, err := model.GetActivityById(l.svcCtx.DB, l.ctx, activityId)
	if err != nil {
		logx.Errorf("查询活动失败: %v", err)
		return config.WrapError(err)
	}
	if activity == nil {
		return config.NewCodeError(404, "activity_not_found")
	}

	// 构建更新字段
	updates := make(map[string]interface{})

	// 更新名称
	if req.Name != "" {
		updates["name"] = req.Name
	}

	// 更新描述
	if req.Description != "" {
		updates["description"] = req.Description
	}

	// 更新状态
	if req.Status != "" {
		updates["status"] = req.Status
	}

	// 更新排序
	if req.Sort >= 0 {
		updates["sort"] = req.Sort
	}

	location, _ := time.LoadLocation("Asia/Shanghai")

	// 更新时间
	if req.FromTime != "" {
		// 时间格式验证
		fromTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.FromTime, location)
		if err != nil {
			return err
		}
		fromTime = fromTime.UTC()
		updates["from_time"] = fromTime
	}

	if req.ToTime != "" {
		toTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.ToTime, location)
		if err != nil {
			return err
		}
		toTime = toTime.UTC()
		updates["to_time"] = toTime
	}

	// 验证时间逻辑（如果两个时间都更新了）
	if len(updates) > 0 {
		if fromTime, ok := updates["from_time"].(time.Time); ok {
			if toTime, ok := updates["to_time"].(time.Time); ok {
				if fromTime.After(toTime) {
					return config.NewCodeError(400, "from_time_cannot_be_after_to_time")
				}
			} else if req.ToTime == "" {
				// 只更新了开始时间，需要与现有的结束时间比较
				if fromTime.After(activity.ToTime) {
					return config.NewCodeError(400, "from_time_cannot_be_after_to_time")
				}
			}
		} else if req.FromTime == "" && req.ToTime != "" {
			// 只更新了结束时间，需要与现有的开始时间比较
			if toTime, ok := updates["to_time"].(time.Time); ok {
				if activity.FromTime.After(toTime) {
					return config.NewCodeError(400, "from_time_cannot_be_after_to_time")
				}
			}
		}
	}

	// 更新图标
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}

	// 如果没有需要更新的字段，直接返回
	if len(updates) == 0 {
		return nil
	}

	// 执行更新
	err = model.UpdateActivity(l.svcCtx.DB, l.ctx, activityId, updates)
	if err != nil {
		logx.Errorf("更新活动失败: %v", err)
		return config.WrapError(err)
	}

	logx.Infof("活动更新成功，ID: %d", activityId)
	return nil
}
