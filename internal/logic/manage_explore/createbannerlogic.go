package manage_explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBannerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateBannerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBannerLogic {
	return &CreateBannerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateBannerLogic) CreateBanner(req *types.CreateBannerReq) (resp *types.CreateBannerResp, err error) {
	if req.Sort < 0 {
		req.Sort = 0
	}

	location, _ := time.LoadLocation("Asia/Shanghai")

	// 时间格式验证
	fromTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.FromTime, location)
	if err != nil {
		return nil, err
	}
	fromTime = fromTime.UTC()

	toTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.ToTime, location)
	if err != nil {
		return nil, err
	}
	toTime = toTime.UTC()

	// 验证时间逻辑
	if fromTime.After(toTime) {
		return nil, err
	}

	// 创建横幅模型
	banner := &model.Banner{
		Name:     req.Name,
		Type:     req.Type,
		Status:   req.Status,
		Sort:     req.Sort,
		FromTime: fromTime,
		ToTime:   toTime,
	}

	// 设置链接URL（如果提供）
	if req.LinkUrl != "" {
		banner.LinkUrl.String = req.LinkUrl
		banner.LinkUrl.Valid = true
	}

	if req.ActivityID != 0 {
		banner.ActivityID = req.ActivityID
	}

	if req.Type == 1 {
		// 验证活动是否存在
		tempActivity, err := model.GetActivityById(l.svcCtx.DB, l.ctx, req.ActivityID)
		if err != nil {
			logx.Errorf("查询活动失败: %v", err)
			return nil, err
		}
		if tempActivity == nil || tempActivity.Id == 0 {
			return nil, config.NewCodeError(404, "activity_not_found")
		}
	}

	// 设置封面图片（如果提供）
	if req.Cover != "" {
		banner.CoverUrl.String = req.Cover
		banner.CoverUrl.Valid = true
	}

	// 插入数据库
	err = model.CreateBanner(l.svcCtx.DB, l.ctx, banner)
	if err != nil {
		logx.Errorf("创建横幅失败: %v", err)
		return nil, config.WrapError(err)
	}

	// 构建响应
	resp = &types.CreateBannerResp{
		Id: banner.Id,
	}

	logx.Infof("横幅创建成功，ID: %d", banner.Id)
	return resp, nil
}
