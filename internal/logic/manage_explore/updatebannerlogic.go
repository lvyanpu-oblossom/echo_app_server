package manage_explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"fmt"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBannerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateBannerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBannerLogic {
	return &UpdateBannerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateBannerLogic) UpdateBanner(req *types.UpdateBannerReq) error {
	// 从URL路径获取横幅ID
	bannerId, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		logx.Errorf("横幅ID格式错误: %v", err)
		return config.ErrorParameterInvalid
	}

	if req.Type == 1 {
		// 验证活动是否存在
		tempActivity, err := model.GetActivityById(l.svcCtx.DB, l.ctx, req.ActivityID)
		if err != nil {
			logx.Errorf("查询活动失败: %v", err)
			return err
		}

		fmt.Println("tempActivity", tempActivity == nil)
		if tempActivity == nil || tempActivity.Id == 0 {
			return config.NewCodeError(404, "activity_not_found")
		}
	}

	// 验证横幅是否存在
	banner, err := model.GetBannerById(l.svcCtx.DB, l.ctx, bannerId)
	if err != nil {
		logx.Errorf("查询横幅失败: %v", err)
		return err
	}
	if banner == nil {
		return config.NewCodeError(404, "banner_not_found")
	}

	// 构建更新字段
	updates := make(map[string]interface{})

	// 更新名称
	if req.Name != "" {
		updates["name"] = req.Name
	}

	// 更新类型
	if req.Type != 0 {
		updates["type"] = req.Type
	}

	// 更新链接URL
	if req.LinkUrl != "" {
		updates["link_url"] = req.LinkUrl
	}

	if req.ActivityID != 0 {
		updates["activity_id"] = req.ActivityID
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
				if fromTime.After(banner.ToTime) {
					return config.NewCodeError(400, "from_time_cannot_be_after_to_time")
				}
			}
		} else if req.FromTime == "" && req.ToTime != "" {
			// 只更新了结束时间，需要与现有的开始时间比较
			if toTime, ok := updates["to_time"].(time.Time); ok {
				if banner.FromTime.After(toTime) {
					return config.NewCodeError(400, "from_time_cannot_be_after_to_time")
				}
			}
		}
	}

	// 更新封面图片
	if req.Cover != "" {
		updates["cover_url"] = req.Cover
	}

	// 如果没有需要更新的字段，直接返回
	if len(updates) == 0 {
		return nil
	}

	// 执行更新
	err = model.UpdateBanner(l.svcCtx.DB, l.ctx, bannerId, updates)
	if err != nil {
		logx.Errorf("更新横幅失败: %v", err)
		return config.WrapError(err)
	}

	logx.Infof("横幅更新成功，ID: %d", bannerId)
	return nil
}
