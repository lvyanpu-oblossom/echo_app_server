package personas

import (
	"context"
	"fmt"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePersonaLogic struct {
	logx.Logger
	ctx       context.Context
	svcCtx    *svc.ServiceContext
	personaId int64
}

func NewUpdatePersonaLogic(ctx context.Context, svcCtx *svc.ServiceContext, personaId int64) *UpdatePersonaLogic {
	return &UpdatePersonaLogic{
		Logger:    logx.WithContext(ctx),
		ctx:       ctx,
		svcCtx:    svcCtx,
		personaId: personaId,
	}
}

func (l *UpdatePersonaLogic) UpdatePersona(req *types.UpdatePersonaReq) (resp *types.UpdatePersonaResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)

	// 检查人设是否存在且属于当前用户
	persona, err := model.GetPersonaByID(l.svcCtx.DB, l.ctx, l.personaId, userIdStr, "user")
	if err != nil {
		logx.Error("获取人设失败:", err)
		return nil, err
	}
	if persona == nil {
		logx.Error("人设不存在或不属于该用户")
		return nil, fmt.Errorf("人设不存在或不属于该用户")
	}

	// feat：用户编辑内容合规性检查 Start
	logx.Infof("【echo】【CheckContentCompliance】【UpdatePersona】Start")
	textContent := req.Name + req.Desc
	imgContent := req.Img

	logx.Infof("【echo】【CheckContentCompliance】【UpdatePersona】textContent=%v", textContent)
	logx.Infof("【echo】【CheckContentCompliance】【UpdatePersona】imgContent=%v", imgContent)

	if textContent != "" || imgContent != "" {

		// 检查内容是否合规
		checkContentComplianceResp, err := l.svcCtx.AppBaseService.CheckContentCompliance(l.ctx, map[string]interface{}{
			"text_content": textContent,
			"img_content":  imgContent,
		}, middleware.GetToken(l.ctx))

		if err == nil {
			logx.Infof("【echo】【CheckContentCompliance】【UpdatePersona】checkContentComplianceResp=%v", checkContentComplianceResp)

			// 检查返回的状态码是否为1
			if checkContentComplianceResp.Code != 1 {
				logx.Error("【echo】【CheckContentCompliance】【UpdatePersona】检查内容合规性失败:", checkContentComplianceResp.Message)
				return nil, config.NewCodeError(http.StatusBadRequest, "content_audit_failed")
			}
		}

	}
	logx.Infof("【echo】【CheckContentCompliance】【UpdatePersona】End")
	// feat：用户编辑内容合规性检查 Start

	// 构建更新数据
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Desc != "" {
		updates["description"] = req.Desc
	}
	if req.Img != "" {
		updates["img"] = req.Img
	}
	if req.Sex != "" {
		if req.Sex != "male" && req.Sex != "female" && req.Sex != "other" {
			logx.Error("性别参数无效")
			return nil, fmt.Errorf("性别参数无效")
		}
		updates["sex"] = req.Sex
	}

	// 如果没有任何更新，直接返回
	if len(updates) == 0 {
		return &types.UpdatePersonaResp{}, nil
	}

	// 更新人设
	err = model.UpdatePersona(l.svcCtx.DB, l.ctx, l.personaId, updates)
	if err != nil {
		logx.Error("更新人设失败:", err)
		return nil, err
	}

	updatePersona, err := model.GetPersona(l.svcCtx.DB, l.ctx, l.personaId)
	if err != nil {
		logx.Error("获取人设失败:", err)
		return nil, err
	}

	return &types.UpdatePersonaResp{
		Id:        updatePersona.Id,
		Name:      updatePersona.Name,
		Sex:       updatePersona.Sex,
		Desc:      updatePersona.Desc,
		Img:       updatePersona.Img,
		CreatedAt: updatePersona.CreatedAt.Unix(),
		UpdatedAt: updatePersona.UpdatedAt.Unix(),
	}, nil
}
