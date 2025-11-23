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

type CreatePersonaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePersonaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePersonaLogic {
	return &CreatePersonaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePersonaLogic) CreatePersona(req *types.CreatePersonaReq) (resp *types.CreatePersonaResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)

	// 验证输入
	if req.Name == "" {
		logx.Error("人设名称不能为空")
		return nil, fmt.Errorf("人设名称不能为空")
	}
	if req.Sex != "male" && req.Sex != "female" && req.Sex != "other" {
		logx.Error("性别参数无效")
		return nil, fmt.Errorf("性别参数无效")
	}

	// feat：用户编辑内容合规性检查 Start
	logx.Infof("【echo】【CheckContentCompliance】【CreatePersona】Start")
	textContent := req.Name + req.Desc
	imgContent := req.Img

	logx.Infof("【echo】【CheckContentCompliance】【CreatePersona】textContent=%v", textContent)
	logx.Infof("【echo】【CheckContentCompliance】【CreatePersona】imgContent=%v", imgContent)

	if textContent != "" || imgContent != "" {

		// 检查内容是否合规
		checkContentComplianceResp, err := l.svcCtx.AppBaseService.CheckContentCompliance(l.ctx, map[string]interface{}{
			"text_content": textContent,
			"img_content":  imgContent,
		}, middleware.GetToken(l.ctx))

		if err == nil {
			logx.Infof("【echo】【CheckContentCompliance】【CreatePersona】checkContentComplianceResp=%v", checkContentComplianceResp)

			// 检查返回的状态码是否为1
			if checkContentComplianceResp.Code != 1 {
				logx.Error("【echo】【CheckContentCompliance】【CreatePersona】检查内容合规性失败:", checkContentComplianceResp.Message)
				return nil, config.NewCodeError(http.StatusBadRequest, "content_audit_failed")
			}
		}

	}
	logx.Infof("【echo】【CheckContentCompliance】【CreatePersona】End")
	// feat：用户编辑内容合规性检查 Start

	// 使用新的创建用户人设函数
	persona, err := model.CreateUserPersona(l.svcCtx.DB, l.ctx, userIdStr, req.Name, req.Desc, req.Img, req.Sex, nil)
	if err != nil {
		logx.Error("创建人设失败:", err)
		return nil, err
	}

	// 获取用户当前人设
	currentPersonasId, err := model.GetCurrentPersonaId(l.svcCtx.DB, l.ctx, userIdStr)
	if err != nil {
		logx.Error("获取人设列表失败:", err)
		return nil, err
	}

	// 如果用户没有当前人设，设置当前人设
	if currentPersonasId == 0 {
		err = model.SetCurrentPersona(l.svcCtx.DB, l.ctx, userIdStr, persona.Id)
		if err != nil {
			logx.Error("设置当前人设失败:", err)
			return nil, err
		}
	}

	return &types.CreatePersonaResp{
		Id:        persona.Id,
		Name:      persona.Name,
		Sex:       persona.Sex,
		Desc:      persona.Desc,
		Img:       persona.Img,
		CreatedAt: persona.CreatedAt.Unix(),
		UpdatedAt: persona.UpdatedAt.Unix(),
	}, nil
}
