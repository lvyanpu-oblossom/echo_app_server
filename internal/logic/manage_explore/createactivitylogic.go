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

type CreateActivityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateActivityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateActivityLogic {
	return &CreateActivityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateActivityLogic) CreateActivity(req *types.CreateActivityReq) (resp *types.CreateActivityResp, err error) {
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

	// 创建活动模型
	activity := &model.Activity{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		Sort:        req.Sort,
		FromTime:    fromTime,
		ToTime:      toTime,
	}

	// 设置图标
	if req.Icon != "" {
		activity.Icon.String = req.Icon
		activity.Icon.Valid = true
	}

	// 插入数据库
	err = model.CreateActivity(l.svcCtx.DB, l.ctx, activity)
	if err != nil {
		logx.Errorf("创建活动失败: %v", err)
		return nil, config.WrapError(err)
	}

	// 构建响应
	resp = &types.CreateActivityResp{
		Id: activity.Id,
	}

	logx.Infof("活动创建成功，ID: %d", activity.Id)
	return resp, nil
}
