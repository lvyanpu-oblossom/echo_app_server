package conversations

import (
	"context"
	"fmt"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProcessSystemMessageCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProcessSystemMessageCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProcessSystemMessageCallbackLogic {
	return &ProcessSystemMessageCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProcessSystemMessageCallbackLogic) ProcessSystemMessageCallback(req *types.ProcessSystemMessageCallbackReq) (resp *types.ProcessSystemMessageCallbackResp, err error) {

	// 系统消息回调接口
	fmt.Println("【ProcessSystemMessageCallback】 req.Id:", req.Id)

	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Code:", req.Extra.Code)
	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Msg:", req.Extra.Msg)

	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Title:", req.Extra.Title)
	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Time:", req.Extra.Time)
	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Location:", req.Extra.Location)
	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.NoteContent:", req.Extra.NoteContent)
	fmt.Println("【ProcessSystemMessageCallback】 req.Extra.Moment:", req.Extra.Moment)

	msgExtra := map[string]interface{}{}

	msgExtra["NoteCallbackStatus"] = req.Extra.Code
	msgExtra["NoteCallbackMsg"] = req.Extra.Msg

	if req.Extra.Code != 0 && req.Extra.Code == 1 {
		msgExtra["title"] = req.Extra.Title
		msgExtra["time"] = req.Extra.Time
		msgExtra["location"] = req.Extra.Location
		msgExtra["note_content"] = req.Extra.NoteContent
		msgExtra["moment"] = req.Extra.Moment
	}

	if req.Id == 0 {
		resp = &types.ProcessSystemMessageCallbackResp{
			Code:    1,
			Message: "error id is 0",
		}
		return resp, err
	}

	// 获取最后一条消息
	oldMessage, err := model.GetMessageById(l.svcCtx.DB, l.ctx, req.Id)
	if err != nil {
		logx.Error("【ProcessSystemMessageCallback】获取消息失败:", err)

		resp = &types.ProcessSystemMessageCallbackResp{
			Code:    1,
			Message: "获取消息失败 id=" + fmt.Sprintf("%d", req.Id),
		}
		return resp, err
	}

	// 合并Extra字段：保留老值中的其他字段，只更新或添加本次传入的字段
	if oldMessage.Extra != nil {

		// 笔记回调状态NoteCallbackStatus 0 未回调 1回调成功 2回调失败
		// 当现在笔记回调状态已经是1时，直接返回成功
		if oldMessage.Extra["NoteCallbackStatus"] != nil && oldMessage.Extra["NoteCallbackStatus"].(float64) == 1 {

			resp = &types.ProcessSystemMessageCallbackResp{
				Code:    0,
				Message: "success",
			}

			return resp, err
		}

		// 创建一个新的map来存储合并后的结果
		mergedExtra := make(map[string]interface{})

		// 先将老消息中的所有Extra字段复制到mergedExtra
		for k, v := range oldMessage.Extra {
			mergedExtra[k] = v
		}

		// 然后将本次传入的字段更新或添加到mergedExtra
		for k, v := range msgExtra {
			mergedExtra[k] = v
		}

		// 使用合并后的Extra
		msgExtra = mergedExtra
	}

	err = model.UpdateMessageExtra(l.svcCtx.DB, l.ctx, req.Id, msgExtra)
	if err != nil {
		logx.Error("【ProcessSystemMessageCallback】更新用户消息Extra失败:", err)

		resp = &types.ProcessSystemMessageCallbackResp{
			Code:    1,
			Message: "error",
		}

		return resp, err
	}

	resp = &types.ProcessSystemMessageCallbackResp{
		Code:    0,
		Message: "success",
	}

	return resp, err
}
