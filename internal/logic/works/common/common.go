package works

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

func HandleWorkInfo(ctx context.Context, svcCtx *svc.ServiceContext, work *model.Work, userId string, getLastPersona bool, msgCount int) (*types.GetMessagesResp, error) {
	startTimeStampMs := time.Now().UnixMilli()

	resp := &types.GetMessagesResp{}

	conversation, err := model.GetConversationByWorkId(svcCtx.DB, ctx, userId, work.Id)
	if err != nil {
		logx.Error("获取会话失败:", err)
		return nil, err
	}

	personaID := int64(0)

	if conversation != nil && conversation.PersonaId > 0 {
		personaID = conversation.PersonaId
	}

	personaList, err := model.GetPersonasByOwner(svcCtx.DB, ctx, strconv.FormatInt(work.Id, 10), "work")
	if err != nil {
		logx.Error("获取 persona 列表失败:", err)
		return nil, err
	}

	if personaList != nil {
		builtinPersonas := make([]types.ConversationPersona, 0, len(personaList))
		for _, p := range personaList {
			persona := types.ConversationPersona{
				Id:        p.Id,
				Name:      p.Name,
				Desc:      p.Desc,
				Img:       p.Img,
				Sex:       p.Sex,
				CreatedAt: p.CreatedAt.Unix(),
				UpdatedAt: p.UpdatedAt.Unix(),
			}
			builtinPersonas = append(builtinPersonas, persona)
		}
		resp.BuiltinPersonas = &builtinPersonas
	}

	unread, err := model.GetUnreadCountByWorkId(svcCtx.DB, ctx, userId, work.Id)
	if err != nil {
		logx.Error("获取未读消息总数失败:", err)
		return nil, err
	}
	resp.Unread = int64(unread)

	roundsInfo, err := model.GetUserWorkPersonaRound(svcCtx.DB, ctx, userId, work.Id, personaID)
	if err != nil {
		logx.Error("获取聊天轮次失败:", err)
	}

	if roundsInfo != nil {
		resp.Rounds = roundsInfo.Rounds

		if personaID > 0 {
			personaItem, err := model.GetPersona(svcCtx.DB, ctx, personaID)
			if err != nil || personaItem == nil {
				logx.Error("获取 persona 失败:", err)
				return nil, config.NewCodeError(http.StatusInternalServerError, "get_persona_failed")
			}

			respPersona := &types.ConversationPersona{
				Id:        personaItem.Id,
				Name:      personaItem.Name,
				Desc:      personaItem.Desc,
				Img:       personaItem.Img,
				Sex:       personaItem.Sex,
				CreatedAt: personaItem.CreatedAt.Unix(),
				UpdatedAt: personaItem.UpdatedAt.Unix(),
			}

			if personaItem.Extra != nil {
				if personaItem.Extra["greeting_content"] != nil {
					resp.GreetingContent = personaItem.Extra["greeting_content"].(string)
				}

				if personaItem.Extra["greeting_audios"] != nil {
					tempAudios := personaItem.Extra["greeting_audios"].([]interface{})
					resp.GreetingAudios = make([]string, 0, len(tempAudios))
					for _, item := range tempAudios {
						resp.GreetingAudios = append(resp.GreetingAudios, item.(string))
					}
				}

				if personaItem.Extra["greeting_replies"] != nil {
					tempReplies := personaItem.Extra["greeting_replies"].([]interface{})
					resp.GreetingReplies = make([]string, 0, len(tempReplies))
					for _, item := range tempReplies {
						resp.GreetingReplies = append(resp.GreetingReplies, item.(string))
					}
				}
			}

			resp.Persona = respPersona

			var currentReputation map[string]interface{}

			// 通用设置
			if personaItem != nil && personaItem.Extra != nil && personaItem.Extra["is_general"] != nil && !personaItem.Extra["is_general"].(bool) && personaItem.Extra["reputation"] != nil {
				currentReputationTemp, ok := personaItem.Extra["reputation"].(map[string]interface{})
				if ok {
					currentReputation = currentReputationTemp
				}
			} else {
				// 如果使用通用设置，从work.Extra["reputation"]中获取
				if work.Extra != nil && work.Extra["reputation"] != nil {
					tempReputations := work.Extra["reputation"].([]interface{})
					if len(tempReputations) > 0 {
						currentReputation = tempReputations[0].(map[string]interface{})
					}
				}
			}

			if currentReputation != nil && len(currentReputation) > 0 {
				var personalBoodRelation []string

				bondRelationList := currentReputation["bond_relation"].([]interface{})

				if bondRelationList != nil && len(bondRelationList) > 0 {
					for _, bond := range bondRelationList {
						bondMap, ok := bond.(map[string]interface{})
						if ok && bondMap["relation"] != nil {
							personalBoodRelation = append(personalBoodRelation, bondMap["relation"].(string))
						} else {
							logx.Error("获取 bond_relation 失败:", err)
						}
					}

					resp.AllBondRelations = personalBoodRelation
				}
			}
		} else if personaID == 0 {
			resp.Persona = &types.ConversationPersona{}

			if work.Detail["greeting_content"] != nil {
				resp.GreetingContent = work.Detail["greeting_content"].(string)
			}

			if work.Detail["greeting_audios"] != nil {
				tempAudios := work.Detail["greeting_audios"].([]interface{})
				resp.GreetingAudios = make([]string, 0, len(tempAudios))
				for _, item := range tempAudios {
					resp.GreetingAudios = append(resp.GreetingAudios, item.(string))
				}
			}

			if work.Detail["greeting_replies"] != nil {
				tempReplies := work.Detail["greeting_replies"].([]interface{})
				resp.GreetingReplies = make([]string, 0, len(tempReplies))
				for _, item := range tempReplies {
					resp.GreetingReplies = append(resp.GreetingReplies, item.(string))
				}
			}
		}

		resp.ReputationLevel = roundsInfo.ReputationLevel
		resp.ReputationValue = roundsInfo.ReputationValue
		resp.CurrentBondRelation = roundsInfo.CurrentBondRelation
	} else {
		// 取默认的用户面具
		if work.Extra != nil && work.Extra["user_agents"] != nil && len(work.Extra["user_agents"].([]interface{})) > 0 && work.Extra["first_dialog_mask"] != nil && work.Extra["first_dialog_mask"].(float64) >= 0 && personaList != nil && len(personaList) > 0 {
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
						resp.Persona = &types.ConversationPersona{
							Id:        p.Id,
							Name:      p.Name,
							Desc:      p.Desc,
							Img:       p.Img,
							Sex:       p.Sex,
							CreatedAt: p.CreatedAt.Unix(),
							UpdatedAt: p.UpdatedAt.Unix(),
						}

						if p.Extra != nil {
							if p.Extra["greeting_content"] != nil {
								resp.GreetingContent = p.Extra["greeting_content"].(string)
							}

							if p.Extra["greeting_audios"] != nil {
								tempAudios := p.Extra["greeting_audios"].([]interface{})
								resp.GreetingAudios = make([]string, 0, len(tempAudios))
								for _, item := range tempAudios {
									resp.GreetingAudios = append(resp.GreetingAudios, item.(string))
								}
							}

							if p.Extra["greeting_replies"] != nil {
								tempReplies := p.Extra["greeting_replies"].([]interface{})
								resp.GreetingReplies = make([]string, 0, len(tempReplies))
								for _, item := range tempReplies {
									resp.GreetingReplies = append(resp.GreetingReplies, item.(string))
								}
							}

							// 暂时兼容处理：如果人设面具的开场白信息没有同步，先取detail里的数据
							if p.Extra["greeting_content"] == nil && p.Extra["greeting_audios"] == nil && p.Extra["greeting_replies"] == nil && work.Detail != nil {
								if work.Detail["greeting_content"] != nil {
									resp.GreetingContent = work.Detail["greeting_content"].(string)
								}

								if work.Detail["greeting_audios"] != nil {
									tempAudios := work.Detail["greeting_audios"].([]interface{})
									resp.GreetingAudios = make([]string, 0, len(tempAudios))
									for _, item := range tempAudios {
										resp.GreetingAudios = append(resp.GreetingAudios, item.(string))
									}
								}

								if work.Detail["greeting_replies"] != nil {
									tempReplies := work.Detail["greeting_replies"].([]interface{})
									resp.GreetingReplies = make([]string, 0, len(tempReplies))
									for _, item := range tempReplies {
										resp.GreetingReplies = append(resp.GreetingReplies, item.(string))
									}
								}
							}
						}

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

						if currentReputation != nil && len(currentReputation) > 0 {
							if currentReputation["init_likability"] != nil {
								tempLike := currentReputation["init_likability"].(float64)
								reputationLevel = int(tempLike)
							}

							if currentReputation["bond_relation"] != nil {
								var personalBoodRelation []string

								bondRelationList := currentReputation["bond_relation"].([]interface{})

								if bondRelationList != nil && len(bondRelationList) > 0 {
									for _, bond := range bondRelationList {
										bondMap, ok := bond.(map[string]interface{})
										if ok && bondMap["relation"] != nil {
											personalBoodRelation = append(personalBoodRelation, bondMap["relation"].(string))
										} else {
											logx.Error("获取 bond_relation 失败:", err)
										}
									}

									resp.AllBondRelations = personalBoodRelation
								}
							}

						}

						resp.ReputationLevel = reputationLevel

						break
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

				if currentReputation["bond_relation"] != nil {
					var personalBoodRelation []string

					bondRelationList := currentReputation["bond_relation"].([]interface{})

					if bondRelationList != nil && len(bondRelationList) > 0 {
						for _, bond := range bondRelationList {
							bondMap, ok := bond.(map[string]interface{})
							if ok && bondMap["relation"] != nil {
								personalBoodRelation = append(personalBoodRelation, bondMap["relation"].(string))
							} else {
								logx.Error("获取 bond_relation 失败:", err)
							}
						}

						resp.AllBondRelations = personalBoodRelation
					}
				}

			}

			if work.Detail["greeting_content"] != nil {
				resp.GreetingContent = work.Detail["greeting_content"].(string)
			}

			if work.Detail["greeting_audios"] != nil {
				tempAudios := work.Detail["greeting_audios"].([]interface{})
				resp.GreetingAudios = make([]string, 0, len(tempAudios))
				for _, item := range tempAudios {
					resp.GreetingAudios = append(resp.GreetingAudios, item.(string))
				}
			}

			if work.Detail["greeting_replies"] != nil {
				tempReplies := work.Detail["greeting_replies"].([]interface{})
				resp.GreetingReplies = make([]string, 0, len(tempReplies))
				for _, item := range tempReplies {
					resp.GreetingReplies = append(resp.GreetingReplies, item.(string))
				}
			}

			resp.ReputationLevel = reputationLevel
		}

		resp.Rounds = -1
		resp.ReputationValue = 0
		resp.CurrentBondRelation = ""
	}

	if getLastPersona {
		lastPersonaRound, err := model.GetLastWorkPersonaRound(svcCtx.DB, ctx, userId, work.Id, personaID)
		if err != nil {
			logx.Error("获取上一个角色失败:", err)
			return nil, err
		}

		fmt.Println("GetLastWorkPersonaRound time (ms):", time.Now().UnixMilli()-startTimeStampMs)

		if lastPersonaRound != nil {
			lastPersona := &types.ConversationPersona{}
			lastPersona.Id = lastPersonaRound.PersonaId
			persona, err := model.GetPersonaOnlyByID(svcCtx.DB, ctx, lastPersona.Id)
			if err != nil {
				logx.Error("获取上一个角色失败:", err)
				return nil, err
			}
			if persona != nil {
				lastPersona.Name = persona.Name
				lastPersona.Desc = persona.Desc
				lastPersona.Img = persona.Img
				lastPersona.Sex = persona.Sex
				lastPersona.CreatedAt = persona.CreatedAt.Unix()
				lastPersona.UpdatedAt = persona.UpdatedAt.Unix()
				resp.LastPersona = lastPersona
			}
		}
	}

	if msgCount > 0 {
		messages, err := model.GetMessagesExceptCall(svcCtx.DB, ctx, userId, work.Id, msgCount, "", personaID)
		if err != nil {
			logx.Error("获取消息列表失败:", err)
			return nil, err
		}

		if messages != nil && len(messages) > 0 {
			// 构建响应
			messageInfos := make([]types.MessageInfo, 0, len(messages))
			for _, msg := range messages {
				messageInfo := types.MessageInfo{
					Id:        msg.Id,
					Role:      msg.Role,
					Content:   msg.Content,
					CreatedAt: msg.CreatedAt.Unix(),
					Type:      msg.Type,
					Extra:     msg.Extra,
					Like:      msg.Like,
				}
				messageInfos = append(messageInfos, messageInfo)
			}

			if len(messageInfos) > 0 {
				resp.Messages = messageInfos
			}
		}

		// 设置下一页标识
		if len(messages) == msgCount {
			lastMessage := messages[len(messages)-1]
			// next := lastMessage.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
			next := strconv.FormatInt(lastMessage.Id, 10)
			resp.Next = &next
		}
	}

	return resp, nil
}
