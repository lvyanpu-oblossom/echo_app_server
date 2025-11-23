package manage_explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddActivityWorksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddActivityWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddActivityWorksLogic {
	return &AddActivityWorksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddActivityWorksLogic) AddActivityWorks(req *types.AddActivityWorksReq) error {
	if len(req.Works) == 0 {
		return nil
	}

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

	// 执行添加
	err = model.AddActivityWorks(l.svcCtx.DB, l.ctx, activityId, req.Works)
	if err != nil {
		logx.Errorf("添加活动作品失败: %v", err)
		return config.WrapError(err)
	}

	logx.Infof("成功添加 %d 个作品到活动 %d", len(req.Works), activityId)
	return nil
}
