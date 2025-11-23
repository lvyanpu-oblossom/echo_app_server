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

type RemoveActivityWorksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRemoveActivityWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveActivityWorksLogic {
	return &RemoveActivityWorksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemoveActivityWorksLogic) RemoveActivityWorks(req *types.RemoveActivityWorksReq) error {
	// 参数验证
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
		return err
	}
	if activity == nil {
		return config.NewCodeError(404, "activity_not_found")
	}

	// 执行移除
	err = model.RemoveActivityWorks(l.svcCtx.DB, l.ctx, activityId, req.Works)
	if err != nil {
		logx.Errorf("移除活动作品失败: %v", err)
		return err
	}

	logx.Infof("成功从活动 %d 移除 %d 个作品", activityId, len(req.Works))
	return nil
}
