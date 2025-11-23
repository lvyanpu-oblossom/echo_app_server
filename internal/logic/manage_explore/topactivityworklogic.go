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

type TopActivityWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTopActivityWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TopActivityWorkLogic {
	return &TopActivityWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TopActivityWorkLogic) TopActivityWork(req *types.ChangeOrderActivityWorkReq) error {
	// 从URL路径获取活动ID和作品ID
	activityId, err := strconv.ParseInt(req.ActivityID, 10, 64)
	if err != nil {
		logx.Errorf("活动ID格式错误: %v", err)
		return config.ErrorParameterInvalid
	}

	workId, err := strconv.ParseInt(req.WorkID, 10, 64)
	if err != nil {
		logx.Errorf("作品ID格式错误: %v", err)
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

	// 验证作品是否存在
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, workId)
	if err != nil {
		logx.Errorf("查询作品失败: %v", err)
		return config.WrapError(err)
	}
	if work == nil {
		return config.NewCodeError(404, "work_not_found")
	}

	// 执行置顶操作
	err = model.TopActivityWork(l.svcCtx.DB, l.ctx, activityId, workId)
	if err != nil {
		logx.Errorf("置顶活动作品失败: %v", err)
		return config.WrapError(err)
	}

	logx.Infof("成功将作品 %d 置顶到活动 %d", workId, activityId)
	return nil
}
