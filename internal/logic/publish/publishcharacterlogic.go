package publish

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"echo_app_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCharacterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishCharacterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCharacterLogic {
	return &PublishCharacterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 注意原代码创建和更新用了两个函数 需要同步更新
func (l *PublishCharacterLogic) PublishCharacter(req *types.PublishCharacterReq) (resp *types.PublishCharacterResp, err error) {
	fmt.Println("PublishCharacter req: ", util.MapToJSON(req))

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

func (l *PublishCharacterLogic) createWork(req *types.PublishCharacterReq) (resp *types.PublishCharacterResp, err error) {
	// 构建additional字段
	additional := l.buildAdditional(req, nil)

	// 构建detail字段
	detail := l.buildDetail(req, nil)

	// 创建新作品
	work := &model.Work{
		AuthorId:        req.AuthorID,
		Name:            req.Name,
		Type:            "character",
		Status:          3, // 默认状态为1（启用）
		Avatar:          req.Avatar,
		Description:     req.Description,
		ParentWorkId:    0, // 无父作品ID，即独立角色
		Favorites:       0,
		Visitors:        0,
		Additional:      additional,
		RecommendStatus: req.RecommendStatus,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		IsDeleted:       0,
		TextPrompt:      sql.NullString{String: req.TextPrompt, Valid: req.TextPrompt != ""},
		CallPrompt:      sql.NullString{String: req.CallPrompt, Valid: req.CallPrompt != ""},
		Detail:          detail,
	}

	// 将extra转换为JSON字符串
	if len(req.Detail3.MemoryFragments) > 0 {
		extraBytes, err := json.Marshal(req.Detail3)
		if err != nil {
			l.Logger.Errorf("Failed to marshal extra: %v", err)
			return nil, err
		}
		var detail3 map[string]interface{}
		err = json.Unmarshal(extraBytes, &detail3)
		if err != nil {
			l.Logger.Errorf("Failed to unmarshal extra: %v", err)
			return nil, err
		}
		work.Detail3 = detail3
	}

	if req.Extra != nil {
		work.Extra = req.Extra
	}

	workID, err := model.InsertWork(l.svcCtx.DB, l.ctx, work)
	if err != nil {
		l.Logger.Errorf("Failed to create work: %v", err)
		return nil, err
	}

	err = l.updateWorkPersona(req, workID)
	if err != nil {
		l.Logger.Errorf("Failed to update work persona: %v", err)
		return nil, err
	}

	return &types.PublishCharacterResp{
		WorkID: int(workID),
	}, nil
}

func (l *PublishCharacterLogic) updateWorkPersona(req *types.PublishCharacterReq, workID int64) error {
	var err error
	if req.Extra != nil && req.Extra["user_agents"] != nil && len(req.Extra["user_agents"].([]interface{})) > 0 {
		userAgents := req.Extra["user_agents"].([]interface{})
		for _, userAgent := range userAgents {
			userAgentMap, ok := userAgent.(map[string]interface{})
			if !ok {
				l.Logger.Errorf("Invalid user_agent format")
				break
			}

			tempGeneral := false

			reputationMap, ok := userAgentMap["reputation"].(map[string]interface{})
			if ok {
				if reputationMap["is_general"] != nil {
					isGen, ok := reputationMap["is_general"].(bool)
					if ok {
						tempGeneral = isGen
					}
				}
			}

			extra := map[string]interface{}{
				"relation":   userAgentMap["relation"],
				"answers":    userAgentMap["answers"],
				"reputation": userAgentMap["reputation"],
				"is_general": tempGeneral,

				"greeting_content": userAgentMap["change_prolog"],
				"greeting_replies": userAgentMap["answers"],
				"greeting_audios":  userAgentMap["greeting_audios"],
			}

			// 没有性别时默认为男性
			if userAgentMap["sex"] == nil || userAgentMap["sex"].(string) == "" {
				userAgentMap["sex"] = "male"
			}

			persona := &model.Persona{
				OwnerId:   strconv.FormatInt(workID, 10),
				OwnerType: "work",
				Name:      userAgentMap["name"].(string),
				// MaskId:    userAgentMap["mask_id"].(string),
				Desc:      userAgentMap["desc"].(string),
				Img:       userAgentMap["img"].(string),
				Sex:       userAgentMap["sex"].(string),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				IsDeleted: false,
				Extra:     extra,
			}

			if userAgentMap["mask_id"] != nil {
				persona.MaskId = userAgentMap["mask_id"].(string)
			}

			var personaItem *model.Persona
			personaItem, err = model.UpsertWorkPersona(l.svcCtx.DB, l.ctx, persona)
			if err != nil {
				l.Logger.Errorf("Failed to create persona: %v", err)
				break
			}

			personaId := personaItem.Id
			userAgentMap["id"] = personaId
		}

		if err != nil {
			fmt.Printf("Failed to create persona: %v", err)
			return err
		}
	}
	return nil
}

func (l *PublishCharacterLogic) updateWork(work *model.Work, req *types.PublishCharacterReq) (resp *types.PublishCharacterResp, err error) {
	additional := l.buildAdditional(req, work)
	detail := l.buildDetail(req, work)
	detail3, err := l.buildDetail3(req.Detail3)
	if err != nil {
		l.Logger.Errorf("Failed to build extra: %v", err)
		return nil, err
	}

	if resp, err = l.updateCharacter(req, additional, detail3, detail); err != nil {
		l.Logger.Errorf("Work update failed: %d | %v", req.WorkID, err)
		return nil, fmt.Errorf("update character failed")
	}

	err = l.updateWorkPersona(req, work.Id)
	if err != nil {
		l.Logger.Errorf("Failed to update work persona: %v", err)
		return nil, err
	}

	return resp, nil
}

// func (l *PublishCharacterLogic) PublishCharacter2(req *types.PublishCharacterReq) (resp *types.PublishCharacterResp, err error) {
// 	// 1. 构建 additional JSON
// 	additional := l.buildAdditional(req)
// 	detail := l.buildDetail(req)
// 	// 2. 构建 extra JSON（仅当 MemoryFragments 非空时）
// 	detail3, err := l.buildDetail3(req.Detail3)
// 	if err != nil {
// 		l.Logger.Errorf("JSON marshal failed: %v", err)
// 		return nil, fmt.Errorf("detail3 data format error")
// 	}

// 	// 3. 核心处理逻辑
// 	if req.WorkID > 0 {
// 		return l.updateCharacter(req, additional, detail3, detail)
// 	} else {
// 		return l.createCharacter(req, additional, detail3)
// 	}
// }

// Helper: 构建 additional JSON 字段
func (l *PublishCharacterLogic) buildAdditional(req *types.PublishCharacterReq, work *model.Work) map[string]interface{} {
	fields := map[string]interface{}{
		"origin_author_name": req.OriginAuthorName,
		"portrait":           req.Portrait,
		"background":         req.Background,
		"classic_video":      req.ClassicVideo,
		"classic_audio":      req.ClassicAudio,
		"timbre":             req.Timbre,
		"gender":             req.Gender,
		"waiting_video":      req.WaitingVideo,
		"bg2replica_video":   req.Bg2ReplicaVideo, // 背景到智能体的变换视频url
		"replica2bg_video":   req.Replica2BgVideo, // 智能体到背景的变换视频url
	}

	additional := make(map[string]interface{})

	if work != nil && work.Additional != nil {
		additional = work.Additional
	}

	for key, val := range fields {
		if val != nil {
			additional[key] = val
		}
		// switch v := val.(type) {
		// case string:
		// 	additional[key] = v
		// case int:
		// 	if v != 0 {
		// 		additional[key] = v
		// 	}
		// case []string:
		// 	if len(v) > 0 {
		// 		additional[key] = v
		// 	}
		// }
	}

	if req.Extra != nil {
		if _, ok := req.Extra["height"]; ok {
			additional["height"] = req.Extra["height"]
		}
		if _, ok := req.Extra["birthday"]; ok {
			additional["birthday"] = req.Extra["birthday"]
		}
		if _, ok := req.Extra["age"]; ok {
			additional["age"] = req.Extra["age"]
		}
		if _, ok := req.Extra["classic_lines"]; ok {
			additional["classic_lines"] = req.Extra["classic_lines"]
		}
		if _, ok := req.Extra["group"]; ok {
			additional["group"] = req.Extra["group"]
		}
		if _, ok := req.Extra["tags"]; ok {
			additional["tags"] = req.Extra["tags"]
		}
		if req.Extra["bgm"] != nil {
			bgmInterface, ok := req.Extra["bgm"].([]interface{})
			if ok {
				bgm := make([]string, 0, len(bgmInterface))
				for _, item := range bgmInterface {
					strItem := item.(string)
					bgm = append(bgm, strItem)
				}
				additional["bgm"] = bgm
			}
		}

		replica_background := ""

		if req.Extra["digital_human_img"] != nil && req.Extra["digital_human_img"].(string) != "" {
			replica_background = req.Extra["digital_human_img"].(string)
		} else {
			// 从agent_img中提取图片信息
			if agentImg, ok := req.Extra["agent_img"].(map[string]interface{}); ok && agentImg != nil {
				// background - 背景的url
				if background, exists := agentImg["background"]; exists && background != nil {
					replica_background = background.(string)
				}
			}
		}

		if replica_background != "" {
			additional["replica_background"] = replica_background
		}
	}

	return additional
}

// Helper: 构建 extra JSON 字段
func (l *PublishCharacterLogic) buildDetail3(extra types.Extra) (map[string]interface{}, error) {
	if len(extra.MemoryFragments) == 0 {
		return nil, nil
	}

	jsonData, err := json.Marshal(extra)
	if err != nil {
		return nil, err
	}
	var detail3 map[string]interface{}
	err = json.Unmarshal(jsonData, &detail3)
	if err != nil {
		return nil, err
	}
	return detail3, nil
}

// 更新现有角色
func (l *PublishCharacterLogic) updateCharacter(req *types.PublishCharacterReq, additional, detail3 map[string]interface{}, detail map[string]interface{}) (*types.PublishCharacterResp, error) {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
		"is_deleted": 0,
	}

	// 动态添加需更新的字段
	addIfNotEmpty(updates, "name", req.Name)
	addIfNotEmpty(updates, "author_id", req.AuthorID)
	addIfNotEmpty(updates, "avatar", req.Avatar)
	addIfNotEmpty(updates, "description", req.Description)
	addIfNotEmpty(updates, "text_prompt", req.TextPrompt)
	addIfNotEmpty(updates, "call_prompt", req.CallPrompt)
	if req.RecommendStatus != 0 {
		updates["recommend_status"] = req.RecommendStatus
	}
	if additional != nil {
		updates["additional"] = additional
	}
	if detail3 != nil {
		updates["detail3"] = detail3
	}
	if detail != nil {
		updates["detail"] = detail
	}

	if req.Extra != nil {
		extraJson, err := json.Marshal(req.Extra)
		if err != nil {
			l.Logger.Errorf("Failed to marshal extra: %v", err)
			return nil, err
		}
		updates["extra"] = sql.NullString{String: string(extraJson), Valid: true}
	}

	if err := model.UpdateWork(l.svcCtx.DB, l.ctx, req.WorkID, updates); err != nil {
		l.Logger.Errorf("Work update failed: %d | %v", req.WorkID, err)
		return nil, fmt.Errorf("update character failed")
	}

	return &types.PublishCharacterResp{WorkID: req.WorkID}, nil
}

// 创建新角色
func (l *PublishCharacterLogic) createCharacter(req *types.PublishCharacterReq, additional, extra map[string]interface{}) (*types.PublishCharacterResp, error) {
	work := &model.Work{
		AuthorId:        req.AuthorID,
		Name:            req.Name,
		Type:            "character",
		Status:          1,
		Avatar:          req.Avatar,
		Description:     req.Description,
		Additional:      additional,
		Extra:           extra,
		RecommendStatus: req.RecommendStatus,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	workID, err := model.InsertWork(l.svcCtx.DB, l.ctx, work)
	if err != nil {
		l.Logger.Errorf("Work creation failed: %v", work)
		return nil, fmt.Errorf("create character failed")
	}

	return &types.PublishCharacterResp{WorkID: int(workID)}, nil
}

// 通用 helper：仅当值非空时添加到 map
func addIfNotEmpty(m map[string]interface{}, key string, value interface{}) {
	switch v := value.(type) {
	case string:
		if v != "" {
			m[key] = v
		}
	case int, int32, int64:
		if v != 0 {
			m[key] = v
		}
	}
}

func (l *PublishCharacterLogic) buildDetail(req *types.PublishCharacterReq, work *model.Work) map[string]interface{} {
	detail := make(map[string]interface{})

	if work != nil && work.Detail != nil {
		detail = work.Detail
	}

	if req.GreetingContent != "" {
		detail["greeting_content"] = req.GreetingContent
	}
	if req.GreetingReplies != nil && len(req.GreetingReplies) > 0 {
		detail["greeting_replies"] = req.GreetingReplies
	}

	if req.GreetingAudios != nil && len(req.GreetingAudios) > 0 {
		detail["greeting_audios"] = req.GreetingAudios
	}

	if req.Extra != nil && req.Extra["bgm"] != nil {
		bgmInterface, ok := req.Extra["bgm"].([]interface{})
		if ok {
			// Convert []interface{} to []string
			bgm := make([]string, 0, len(bgmInterface))
			for _, item := range bgmInterface {
				strItem := item.(string)
				bgm = append(bgm, strItem)
			}
			detail["bgm"] = bgm
		}
	}

	return detail
}
