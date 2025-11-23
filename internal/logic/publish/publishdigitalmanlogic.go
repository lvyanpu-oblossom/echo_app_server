package publish

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"encoding/json"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishDigitalManLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishDigitalManLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishDigitalManLogic {
	return &PublishDigitalManLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishDigitalManLogic) PublishDigitalMan(req *types.PublishDigitalManReq, workId int64) (resp *types.PublishDigitalManResp, err error) {
	// 1. 检查作品是否存在
	var work model.Work
	err = l.svcCtx.DB.NewSelect().Model(&work).
		Where("id = ? AND is_deleted = 0", workId).
		Scan(l.ctx)
	if err != nil {
		return nil, config.NewCodeError(http.StatusNotFound, "work_not_found")
	}

	var additional = work.Additional
	if additional == nil {
		additional = make(map[string]interface{})
	}

	// 3. 添加 replica_id 到 additional 字段
	additional["replica_id"] = req.ReplicaID

	// 3. 添加 replica_model 到 additional 字段
	additional["replica_model"] = req.ReplicaModel

	additional["replica_background"] = req.ReplicaBackground

	// 4. 序列化 additional 字段
	additionalJSON, err := json.Marshal(additional)
	if err != nil {
		return nil, err
	}

	// 5. 更新 works 表
	_, err = l.svcCtx.DB.NewUpdate().Model((*model.Work)(nil)).
		Set("additional = ?", string(additionalJSON)).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", workId).
		Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	return &types.PublishDigitalManResp{}, nil
}
