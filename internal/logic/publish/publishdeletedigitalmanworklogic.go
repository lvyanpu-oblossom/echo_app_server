package publish

import (
	"context"
	"encoding/json"
	"time"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishDeleteDigitalManWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishDeleteDigitalManWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishDeleteDigitalManWorkLogic {
	return &PublishDeleteDigitalManWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishDeleteDigitalManWorkLogic) PublishDeleteDigitalManWork(req *types.PublishDeleteDigitalManWorkReq, workId int64) (resp *types.PublishDeleteDigitalManWorkResp, err error) {
	// 1. 查询work表，条件work_id={work_id}
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, workId)
	if err != nil {
		logx.Errorf("Work not found: %v", err)
		return nil, err
	}

	// 1.1 如果work的additional字段中包含replica_id项, 删除additional字段中的replica_id项, 保存work
	additional := work.Additional
	if additional != nil {
		// 检查是否包含replica_id
		if _, exists := additional["replica_id"]; exists {
			// 删除replica_id项
			delete(additional, "replica_id")

			// 重新序列化
			newAdditionalBytes, err := json.Marshal(additional)
			if err != nil {
				logx.Errorf("Failed to marshal additional field: %v", err)
				return nil, err
			}

			// 保存work
			_, err = l.svcCtx.DB.NewUpdate().Model((*model.Work)(nil)).
				Set("additional = ?", string(newAdditionalBytes)).
				Set("updated_at = ?", time.Now()).
				Where("id = ?", workId).
				Exec(l.ctx)

			if err != nil {
				logx.Errorf("Failed to save work: %v", err)
				return nil, err
			}

			logx.Infof("Successfully removed replica_id from work %d (%s)", workId, work.Name)
		}
	} else {
		logx.Infof("Work %d (%s) does not contain replica_id in additional field", workId, work.Name)
	}

	return &types.PublishDeleteDigitalManWorkResp{}, nil
}
