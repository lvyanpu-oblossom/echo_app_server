package stories

import (
	"context"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReportReadingProgressLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId int64
}

func NewReportReadingProgressLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId int64) *ReportReadingProgressLogic {
	return &ReportReadingProgressLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *ReportReadingProgressLogic) ReportReadingProgress(req *types.ReportReadingProgressReq) (resp *types.ReportReadingProgressResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)
	// 验证请求参数
	if req.Chapter < 0 || req.Offset < 0 {
		return nil, config.ErrorParameterInvalid
	}

	// 检查作品是否存在
	_, err = model.GetWork(l.svcCtx.DB, l.ctx, l.workId)
	if err != nil {
		return nil, err
	}

	// 更新或插入阅读进度
	isNew, err := model.UpsertStoryReadingProgress(l.svcCtx.DB, l.ctx, l.workId, userIdStr, req.Chapter, req.Offset)
	if err != nil {
		logx.Error("更新阅读进度失败:", err)
		return nil, err
	}

	// 当前用户是第一次阅读该作品（即添加记录时），works表的visitors字段加1
	if isNew {
		err = model.IncrWorkVisitors(l.svcCtx.DB, l.ctx, l.workId, &model.Work{})
		if err != nil {
			logx.Error("增加作品访问量失败:", err)
			return nil, err
		}
	}

	return nil, nil
}
