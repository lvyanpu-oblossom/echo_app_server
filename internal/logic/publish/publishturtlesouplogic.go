package publish

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishTurtleSoupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishTurtleSoupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishTurtleSoupLogic {
	return &PublishTurtleSoupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishTurtleSoupLogic) PublishTurtleSoup(req *types.PublishTurtleSoupReq) (resp *types.PublishTurtleSoupResp, err error) {
	// todo: add your logic here and delete this line
	workID := req.WorkID
	if workID > 0 {
		work, err := model.GetWork(l.svcCtx.DB, l.ctx, int64(workID))
		if err != nil {
			l.Logger.Errorf("Failed to get work: %v", err)
			return nil, err
		}
		if work == nil {
			l.Logger.Errorf("Work not found: %d", workID)
			return nil, config.NewCodeError(http.StatusNotFound, "work_not_found")
		}

		return l.updateWork(work, req)
	}
	
	return l.createWork(req)
}

func (l *PublishTurtleSoupLogic) createWork(req *types.PublishTurtleSoupReq) (resp *types.PublishTurtleSoupResp, err error) {
	// 构建additional字段
	detail := l.buildDetail(req, nil)

	// 创建新作品
	work := &model.Work{
		AuthorId:        "",
		Name:            req.Name,
		Type:            "turtle_soup",
		Status:          3, // 默认状态为1（启用）
		Avatar:          req.Cover,
		Description:     req.Description,
		ParentWorkId:    0, // 无父作品ID，即独立角色
		Favorites:       0,
		Visitors:        0,
		Additional:      map[string]interface{}{},
		RecommendStatus: 1,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		IsDeleted:       0,
		TextPrompt:      sql.NullString{},
		CallPrompt:      sql.NullString{},
		Detail:          detail,
	}


	workID, err := model.InsertWork(l.svcCtx.DB, l.ctx, work)
	if err != nil {
		l.Logger.Errorf("Failed to create work: %v", err)
		return nil, err
	}

	fmt.Println("workID:", workID)

	return &types.PublishTurtleSoupResp{
		WorkID: int(workID),
	}, nil
}

func (l *PublishTurtleSoupLogic) updateWork(work *model.Work, req *types.PublishTurtleSoupReq) (resp *types.PublishTurtleSoupResp, err error) {
	detail := l.buildDetail(req, work)

	updates := map[string]interface{}{
		"updated_at": time.Now(),
		"is_deleted": 0,
	}

	// 动态添加需更新的字段
	addIfNotEmpty(updates, "name", req.Name)
	addIfNotEmpty(updates, "avatar", req.Cover)
	addIfNotEmpty(updates, "description", req.Description)
	if detail != nil {
		updates["detail"] = detail
	}

	if err := model.UpdateWork(l.svcCtx.DB, l.ctx, req.WorkID, updates); err != nil {
		l.Logger.Errorf("Work update failed: %d | %v", req.WorkID, err)
		return nil, fmt.Errorf("update character failed")
	}

	return &types.PublishTurtleSoupResp{WorkID: req.WorkID}, nil
}

func (l *PublishTurtleSoupLogic) buildDetail(req *types.PublishTurtleSoupReq, work *model.Work) map[string]interface{} {
	fields := map[string]interface{}{
		"answer": req.Answer,
		"question": req.Question,
		"round": req.Round,
	}

	detail := make(map[string]interface{})

	if work != nil && work.Additional != nil {
		detail = work.Additional
	}

	for key, val := range fields {
		if val != nil {
			detail[key] = val
		}
	}

	return detail
}

