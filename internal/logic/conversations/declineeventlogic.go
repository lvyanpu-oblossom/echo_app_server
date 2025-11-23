package conversations

import (
	"context"
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"echo_app_golang/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeclineEventLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeclineEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeclineEventLogic {
	return &DeclineEventLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeclineEventLogic) DeclineEvent(req *types.DeclineEventReq) (resp *types.DeclineEventResp, err error) {
	messageId, err := strconv.ParseInt(req.MessageId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "message_id_invalid")
	}

	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusBadRequest, "user_not_found")
	}

	message, err := model.GetMessageByIdAndType(l.svcCtx.DB, l.ctx, messageId, userId)
	if err != nil {
		return nil, err
	}

	if message == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "message_not_found")
	}

	err = model.DeleteMessage(l.svcCtx.DB, l.ctx, messageId, userId)
	if err != nil {
		return nil, err
	}

	return
}
