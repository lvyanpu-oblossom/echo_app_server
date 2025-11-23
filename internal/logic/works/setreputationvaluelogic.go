package works

import (
	"context"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetReputationValueLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetReputationValueLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetReputationValueLogic {
	return &SetReputationValueLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetReputationValueLogic) SetReputationValue(req *types.SetReputationValueReq) (resp *types.SetReputationValueResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, req.WorkId)
	if err != nil {
		logx.Error("获取会话失败:", err)
		return nil, err
	}

	currentPersonasId := int64(0)
	if conversation != nil {
		currentPersonasId = conversation.PersonaId
	}

	err = model.SetUserPersonaReputationValue(l.svcCtx.DB, l.ctx, userId, req.WorkId, currentPersonasId, req.Value)
	if err != nil {
		return nil, err
	}
	return &types.SetReputationValueResp{}, nil
}
