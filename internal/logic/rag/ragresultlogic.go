package rag

import (
	"context"
	"echo_app_golang/internal/config"
	"net/http"
	"strings"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RagResultLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRagResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RagResultLogic {
	return &RagResultLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RagResultLogic) RagResult(req *types.RagResultReq) (resp *types.RagResultResp, err error) {
	// 验证请求参数
	if req.TaskID == "" {
		logx.Error("任务ID不能为空")
		return nil, config.NewCodeError(http.StatusBadRequest, "task_id_empty")
	}

	// 验证消息状态
	message := strings.ToLower(strings.TrimSpace(req.Message))
	if message != "success" && message != "failure" {
		logx.Error("无效的消息状态:", req.Message)
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_message_status")
	}

	if message == "success" {
		// 处理成功，删除相关记录
		err = model.DeleteByRagTaskId(l.svcCtx.DB, l.ctx, req.TaskID)
		if err != nil {
			logx.Error("删除RAG任务记录失败:", err)
			return nil, err
		}
		logx.Info("RAG任务处理成功，已删除记录，任务ID:", req.TaskID)
	} else {
		// 处理失败，更新状态和失败时间
		err = model.UpdateRagTaskFailed(l.svcCtx.DB, l.ctx, req.TaskID)
		if err != nil {
			logx.Error("更新RAG任务失败状态失败:", err)
			return nil, err
		}
		logx.Info("RAG任务处理失败，已更新状态，任务ID:", req.TaskID)
	}

	resp = &types.RagResultResp{}
	return resp, nil
}
