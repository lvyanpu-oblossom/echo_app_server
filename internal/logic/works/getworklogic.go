package works

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId int64
}

func NewGetWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId int64) *GetWorkLogic {
	return &GetWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *GetWorkLogic) GetWork(req *types.GetWorkReq) (resp *types.GetWorkResp, err error) {

	// 获取作品信息
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, l.workId)
	if err != nil {
		logx.Error("获取作品信息失败:", err)
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusNotFound, "work_not_found")
	}

	// 构建作品信息响应
	workInfo := types.WorkInfo{
		Id:          work.Id,
		Name:        work.Name,
		Type:        work.Type,
		Status:      work.Status,
		Avatar:      work.Avatar,
		Favorites:   work.Favorites,
		Visitors:    work.Visitors,
		CreatedAt:   work.CreatedAt.Unix(),
		UpdatedAt:   work.UpdatedAt.Unix(),
		IsDeleted:   work.IsDeleted,
		Description: work.Description,
		Additional:  work.Additional,
		Detail:      work.Detail,
	}

	// 可选字段处理
	if req.NeedDetail2 {
		workInfo.Detail2 = work.Detail2
	}
	if req.NeedDetail3 {
		workInfo.Detail3 = work.Detail3
	}
	if req.NeedExtra {
		workInfo.Extra = work.Extra
	}

	resp = &types.GetWorkResp{
		Work: workInfo,
	}

	// 获取作者信息
	if req.NeedAuthor {
		author, err := model.GetUserByID(l.ctx, l.svcCtx.AppBaseDB, l.svcCtx.Config.AppID, work.AuthorId)
		if err == nil && author != nil {
			authorInfo := &types.AuthorInfo{
				AuthorId: author.ID,
				Name:     author.Name,
				Avatar:   author.Avatar,
			}
			resp.Author = authorInfo
		}
	}

	// 检查是否收藏
	if req.NeedFavorited {
		userId := middleware.GetUserID(l.ctx)
		if userId != "" {
			isFavorited, err := model.CheckFavorite(l.svcCtx.DB, l.ctx, userId, l.workId)
			if err == nil {
				resp.IsFavorited = &isFavorited
			}
		}
	}

	if req.NeedDetail3 && work.Type == "story" {
		userId := middleware.GetUserID(l.ctx)
		progress, err := model.GetWorkUserReadingProgress(l.svcCtx.DB, l.ctx, l.workId, userId)
		if err == nil && progress != nil {
			resp.Story = &types.StoryInfo{
				ReadingProgress: types.ReadingProgress{
					Chapter: progress.Chapter,
					Offset:  progress.Offset,
				},
			}
		}
	}

	if req.NeedDetail3 && work.Type == "character" {
		userId := middleware.GetUserID(l.ctx)
		maxRounds, err := model.GetUserPersonaMaxRounds(l.svcCtx.DB, l.ctx, userId, l.workId)
		if err != nil {
			logx.Error("获取人设使用次数失败:", err)
		}

		// var parentBasicInfo *types.WorkBasicInfo
		// parentWork, err := model.GetWork(l.svcCtx.DB, l.ctx, work.ParentWorkId)
		// if err == nil && parentWork != nil {
		// 	parentBasicInfo, err = parentWork.ExtractBasicInfo()
		// 	if err != nil {
		// 		logx.Error("解析parent_id不为空的work作品基本信息失败:", err)
		// 	}
		// }

		// stories := []types.WorkBasicInfo{}
		// if parentBasicInfo != nil {
		// 	stories = []types.WorkBasicInfo{*parentBasicInfo}
		// }

		chapterMap := map[string]interface{}{
			// "stories":               stories,
			"chat_rounds":           maxRounds,
			"reputation_level":      1,
			"reputation_value":      0,
			"current_bond_relation": "",
		}

		conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, l.workId)
		if err != nil {
			logx.Error("获取会话失败:", err)
			return nil, err
		}

		if conversation != nil {
			currentPersonasId := conversation.PersonaId

			personaRounds, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, l.workId, currentPersonasId)
			if err != nil {
				logx.Error("获取人设使用次数失败:", err)
				return nil, err
			}

			if personaRounds != nil {
				chapterMap = map[string]interface{}{
					"chat_rounds":           maxRounds,
					"reputation_level":      personaRounds.ReputationLevel,
					"reputation_value":      personaRounds.ReputationValue,
					"current_bond_relation": personaRounds.CurrentBondRelation,
				}
			}
		} else {
			personaList, err := model.GetPersonasByOwner(l.svcCtx.DB, l.ctx, strconv.FormatInt(work.Id, 10), "work")
			if err != nil {
				logx.Error("获取 persona 列表失败:", err)
				return nil, err
			}
			
			// 取默认的用户面具
			if work.Extra != nil && work.Extra["user_agents"] != nil && len(work.Extra["user_agents"].([]interface{})) > 0 && work.Extra["first_dialog_mask"] != nil && work.Extra["first_dialog_mask"].(float64) >= 0 && personaList != nil && len(personaList) > 0 {
				if len(personaList) > 0 {
					userAgentMapList := work.Extra["user_agents"].([]interface{})
					idx := work.Extra["first_dialog_mask"].(float64)

					fmt.Println("idx:", idx)
					if int(idx) < len(userAgentMapList) && int(idx) >= 0 {
						userAgentIdxMap := userAgentMapList[int(idx)].(map[string]interface{})
						mask_id := "-1"
						if userAgentIdxMap["mask_id"] != nil {
							mask_id = userAgentIdxMap["mask_id"].(string)
						}
						name := userAgentIdxMap["name"].(string)
						for _, p := range personaList {
							if p.MaskId == mask_id || p.Name == name {
								reputationLevel := 1
								var currentReputation map[string]interface{}

								// 通用设置
								if p != nil && p.Extra != nil && p.Extra["is_general"] != nil && !p.Extra["is_general"].(bool) && p.Extra["reputation"] != nil {
									currentReputationTemp, ok := p.Extra["reputation"].(map[string]interface{})
									if ok {
										currentReputation = currentReputationTemp
									}
								} else {
									if work.Extra != nil && work.Extra["reputation"] != nil {
										tempReputations := work.Extra["reputation"].([]interface{})
										if len(tempReputations) > 0 {
											currentReputation = tempReputations[0].(map[string]interface{})
										}
									}
								}

								if len(currentReputation) > 0 {
									if currentReputation["init_likability"] != nil {
										tempLike := currentReputation["init_likability"].(float64)
										reputationLevel = int(tempLike)
									}
								}

								chapterMap["reputation_level"] = reputationLevel

								break
							}
						}
					}
				}
			} else {
				// 无面具取通用
				reputationLevel := 1

				var currentReputation map[string]interface{}

				if work.Extra != nil && work.Extra["reputation"] != nil {
					tempReputations := work.Extra["reputation"].([]interface{})
					if len(tempReputations) > 0 {
						currentReputation = tempReputations[0].(map[string]interface{})
					}
				}

				if len(currentReputation) > 0 {
					if currentReputation["init_likability"] != nil {
						tempLike := currentReputation["init_likability"].(float64)
						reputationLevel = int(tempLike)
					}
				}

				chapterMap["reputation_level"] = reputationLevel
			}
		}

		resp.Character = chapterMap
	}
	return resp, nil
}
