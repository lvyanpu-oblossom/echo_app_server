package works

import (
	"context"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRelationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetRelationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRelationLogic {
	return &SetRelationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetRelationLogic) SetRelation(req *types.SetRelationReq) (resp *types.SetRelationResp, err error) {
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

	err = model.SetUserPersonaCurrentBondRelation(l.svcCtx.DB, l.ctx, userId, req.WorkId, currentPersonasId, req.Relation)
	if err != nil {
		return nil, err
	}
	return &types.SetRelationResp{}, nil
}
