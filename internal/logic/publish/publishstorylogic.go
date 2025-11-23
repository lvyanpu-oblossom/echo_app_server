package publish

import (
	"context"
	"database/sql"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"encoding/json"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishStoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// GetNestedTyped 动态获取多层map[string]interface{}的值，并断言为T类型，失败时返回自定义错误
func GetNestedTyped[T any](data map[string]interface{}, path string) (T, error) {
	var zero T
	keys := strings.Split(path, ".")
	current := interface{}(data)
	for _, key := range keys {
		m, ok := current.(map[string]interface{})
		if !ok {
			return zero, config.NewCodeError(config.ErrorParameterInvalid.Code, config.ErrorParameterInvalid.Message+": path="+path)
		}
		current, ok = m[key]
		if !ok {
			return zero, config.NewCodeError(config.ErrorParameterInvalid.Code, config.ErrorParameterInvalid.Message+": path="+path)
		}
	}
	val, ok := current.(T)
	if !ok {
		return zero, config.NewCodeError(config.ErrorParameterInvalid.Code, config.ErrorParameterInvalid.Message+": path="+path+" type assert fail")
	}
	return val, nil
}

func NewPublishStoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishStoryLogic {
	return &PublishStoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishStoryLogic) PublishStory(req *types.PublishStoryReq) (resp *types.PublishStoryResp, err error) {
	var workID int64

	// 1) 如果 request.work_id 存在：软删除子作品，然后更新主作品
	if req.WorkID > 0 {
		// 1.1 从works表中软删除，条件parent_work_id={request.work_id}
		_, err := l.svcCtx.DB.NewUpdate().Model((*model.Work)(nil)).
			Set("is_deleted = ?", 1).
			Set("deleted_at = ?", time.Now()).
			Where("parent_work_id = ?", req.WorkID).
			Exec(l.ctx)
		if err != nil {
			return nil, err
		}
	}

	// 使用 upsertWork 统一处理创建或更新
	workID, err = l.upsertWork(req)
	if err != nil {
		return nil, err
	}

	// 创建或更新角色
	characterIDs, err := l.upsertCharacters(req, workID)
	if err != nil {
		return nil, err
	}

	return &types.PublishStoryResp{
		WorkID:       workID,
		CharacterIDs: characterIDs,
	}, nil
}

// upsertWork: 统一处理创建或更新works表的字段，如果workID为0则创建新记录，否则更新现有记录
func (l *PublishStoryLogic) upsertWork(req *types.PublishStoryReq) (int64, error) {
	taskOutput := req.TaskOutput

	// avatar
	avatar := req.Cover
	if avatar == "" {
		if v, err := GetNestedTyped[string](taskOutput, "story_cover.portrait"); err == nil {
			avatar = v
		}
	}

	// description
	description := ""
	if v, err := GetNestedTyped[string](taskOutput, "story_foreword.foreword.cn"); err == nil {
		description = v
	}

	// additional
	additional := map[string]interface{}{
		"origin_author_name": req.OriginAuthorName,
	}
	tags := req.Tags
	if len(tags) == 0 {
		if v, err := GetNestedTyped[string](taskOutput, "story_extraction.novel_type"); err == nil {
			tags = []string{v}
		}
	}
	additional["tags"] = tags

	// 添加 recommend_video
	if v, err := GetNestedTyped[string](taskOutput, "story_foreword_video.video"); err == nil {
		additional["recommend_video"] = v
	}

	// detail
	detail := map[string]interface{}{}
	if description != "" {
		detail["foreword"] = description
	}

	// detail2
	detail2 := map[string]interface{}{}

	// detail3
	detail3 := map[string]interface{}{"chapters": req.Chapters}
	if v, err := GetNestedTyped[[]interface{}](taskOutput, "multi_voices.chapters"); err == nil {
		// 转换 multi_voices.chapters 数据为需要的格式
		convertedChapters := make([]interface{}, 0)
		for _, chapter := range v {
			if chapterMap, ok := chapter.(map[string]interface{}); ok {
				paragraphs, _ := GetNestedTyped[[]interface{}](chapterMap, "paragraphs")
				convertedParagraphs := make([]interface{}, 0)
				for _, paragraph := range paragraphs {
					if paragraphMap, ok := paragraph.(map[string]interface{}); ok {
						convertedParagraphs = append(convertedParagraphs, map[string]interface{}{
							"duration_ms": paragraphMap["duration_ms"],
							"content":     paragraphMap["cleaned_text_no_tags"],
						})
					}
				}
				convertedChapter := map[string]interface{}{
					"paragraphs": convertedParagraphs,
					"audio_url":  chapterMap["chapter_audio_filename"],
				}
				convertedChapters = append(convertedChapters, convertedChapter)
			}
		}
		detail3["voices"] = map[string]interface{}{"chapters": convertedChapters}
	}

	// extra
	extra := map[string]interface{}{"task_output": taskOutput}

	// 设置 recommend_status，默认为0
	recommendStatus := 0
	if req.RecommendStatus > 0 {
		recommendStatus = int(req.RecommendStatus)
	}

	if req.WorkID > 0 {
		// 更新现有作品记录
		_, err := l.svcCtx.DB.NewUpdate().Model((*model.Work)(nil)).
			Set("name = ?", req.Name).
			Set("author_id = ?", req.AuthorID).
			Set("type = ?", "story").
			Set("avatar = ?", avatar).
			Set("description = ?", description).
			Set("additional = ?", additional).
			Set("detail = ?", detail).
			Set("detail2 = ?", detail2).
			Set("detail3 = ?", detail3).
			Set("extra = ?", extra).
			Set("recommend_status = ?", recommendStatus).
			Set("updated_at = ?", time.Now()).
			Where("id = ?", req.WorkID).
			Exec(l.ctx)

		if err != nil {
			return 0, err
		}
		return req.WorkID, nil
	} else {
		// 创建新作品记录
		storyWork := &model.Work{
			AuthorId:        req.AuthorID,
			Name:            req.Name,
			Type:            "story",
			Status:          3,
			Avatar:          avatar,
			Description:     description,
			ParentWorkId:    0,
			Favorites:       0,
			Visitors:        0,
			Additional:      additional,
			Detail:          detail,
			Detail2:         detail2,
			Detail3:         detail3,
			Extra:           extra,
			RecommendStatus: recommendStatus,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
			IsDeleted:       0,
		}

		_, err := l.svcCtx.DB.NewInsert().Model(storyWork).Exec(l.ctx)
		if err != nil {
			return 0, err
		}
		return storyWork.Id, nil
	}
}

// upsertCharacters: 统一处理创建或更新角色表的字段，如果角色存在则更新，否则创建
func (l *PublishStoryLogic) upsertCharacters(req *types.PublishStoryReq, parentWorkID int64) (map[string]int64, error) {
	taskOutput := req.TaskOutput
	characterList := []interface{}{}
	if v, err := GetNestedTyped[[]interface{}](taskOutput, "story_extraction.character_settings"); err == nil {
		characterList = v
	}
	characterAvatars := map[string]interface{}{}
	if v, err := GetNestedTyped[map[string]interface{}](taskOutput, "character_avatars.characters"); err == nil {
		characterAvatars = v
	}
	characterTimbres := map[string]interface{}{}
	if v, err := GetNestedTyped[map[string]interface{}](taskOutput, "character_timbre.timbres"); err == nil {
		characterTimbres = v
	}
	characterPrompts := map[string]interface{}{}
	if v, err := GetNestedTyped[map[string]interface{}](taskOutput, "character_prompt.characters"); err == nil {
		characterPrompts = v
	}

	characterIDs := make(map[string]int64)

	for _, c := range characterList {
		character, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := GetNestedTyped[string](character, "name")
		stages, _ := GetNestedTyped[[]interface{}](character, "stages")
		var appearances, greetingContent string
		if len(stages) > 0 {
			if stage, ok := stages[0].(map[string]interface{}); ok {
				appearances, _ = GetNestedTyped[string](stage, "backgrounds")
				greetingContent, _ = GetNestedTyped[string](stage, "greeting_content")
			}
		}
		// avatar/portrait/background
		var avatar, portrait, background string
		if characterAvatars != nil {
			if av, ok := characterAvatars[name].(map[string]interface{}); ok {
				avatar, _ = GetNestedTyped[string](av, "avatar")
				portrait, _ = GetNestedTyped[string](av, "portrait")
				background, _ = GetNestedTyped[string](av, "background")
			}
		}

		// timbre
		var timbre string
		if characterTimbres != nil {
			if timbreData, ok := characterTimbres[name].(map[string]interface{}); ok {
				if matchedVoice, ok := timbreData["matched_voice"].(map[string]interface{}); ok {
					timbre, _ = GetNestedTyped[string](matchedVoice, "user")
				}
			}
		}

		var gender int
		if stage, ok := stages[0].(map[string]interface{}); ok {
			if v, err := GetNestedTyped[string](stage, "gender"); err == nil {
				if v == "男" {
					gender = 1
				} else if v == "女" {
					gender = 2
				} else {
					gender = 0
				}
			} else {
				gender = 0
			}
		}

		// additional
		characterAdditional := map[string]interface{}{
			"origin_author_name": req.OriginAuthorName,
			"portrait":           portrait,
			"background":         background,
			"greeting_content":   greetingContent,
			"timbre":             timbre,
			"gender":             gender,
		}
		characterAdditionalJSON, _ := json.Marshal(characterAdditional)
		// description
		description := appearances
		// detail2/3
		detail2 := map[string]interface{}{}
		detail3 := map[string]interface{}{}
		// extra
		extra := map[string]interface{}{"task_output": character}

		// detail
		detail := map[string]interface{}{}

		// 查找角色是否存在
		var existingWorkId int64
		err := l.svcCtx.DB.NewSelect().Model((*model.Work)(nil)).
			Column("id").
			Where("parent_work_id = ? AND name = ?", parentWorkID, name).
			Scan(l.ctx, &existingWorkId)

		if err == nil && existingWorkId > 0 {
			// 角色存在，更新记录
			query := l.svcCtx.DB.NewUpdate().Model((*model.Work)(nil)).
				Set("author_id = ?", req.AuthorID).
				Set("type = ?", "character").
				Set("avatar = ?", avatar).
				Set("description = ?", description).
				Set("additional = ?", string(characterAdditionalJSON)).
				Set("detail = ?", detail).
				Set("detail2 = ?", detail2).
				Set("detail3 = ?", detail3).
				Set("extra = ?", extra).
				Set("is_deleted = ?", 0).
				Set("deleted_at = ?", nil).
				Set("updated_at = ?", time.Now())

			// prompt
			if characterPrompts != nil {
				// 获得角色所属prompt
				if promptData, ok := characterPrompts[name].(map[string]interface{}); ok {
					if promptData["wordchat_prompt"] != nil {
						query.Set("text_prompt = ?", string(promptData["wordchat_prompt"].(string)))
					}
					if promptData["voicechat_prompt"] != nil {
						query.Set("call_prompt = ?", string(promptData["voicechat_prompt"].(string)))
					}
				}
			}

			_, err := query.
				Where("id = ?", existingWorkId).
				Exec(l.ctx)

			if err != nil {
				return nil, err
			}
			characterIDs[name] = existingWorkId
		} else {
			// 角色不存在，创建新记录
			characterWork := &model.Work{
				AuthorId:     req.AuthorID,
				Name:         name,
				Type:         "character",
				Status:       3,
				Avatar:       avatar,
				Description:  description,
				ParentWorkId: parentWorkID,
				Favorites:    0,
				Visitors:     0,
				Additional:   characterAdditional,
				Detail:       detail,
				Detail2:      detail2,
				Detail3:      detail3,
				Extra:        extra,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
				IsDeleted:    0,
			}

			// prompt
			if characterPrompts != nil {
				// 获得角色所属prompt
				if promptData, ok := characterPrompts[name].(map[string]interface{}); ok {
					if promptData["wordchat_prompt"] != nil {
						characterWork.TextPrompt = sql.NullString{String: string(promptData["wordchat_prompt"].(string)), Valid: true}
					}
					if promptData["voicechat_prompt"] != nil {
						characterWork.CallPrompt = sql.NullString{String: string(promptData["voicechat_prompt"].(string)), Valid: true}
					}
				}
			}

			_, err := l.svcCtx.DB.NewInsert().Model(characterWork).Exec(l.ctx)
			if err != nil {
				return nil, err
			}
			characterIDs[name] = characterWork.Id
		}
	}
	return characterIDs, nil
}
