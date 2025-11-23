package works

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"echo_app_golang/internal/config"
	common "echo_app_golang/internal/logic/works/common"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

var startTimeStampMs int64

type RecommendWorksLogic struct {
	logx.Logger
	ctx      context.Context
	svcCtx   *svc.ServiceContext
	workType string
	UserId   string
}

func NewRecommendWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext, workType string) *RecommendWorksLogic {
	return &RecommendWorksLogic{
		Logger:   logx.WithContext(ctx),
		ctx:      ctx,
		svcCtx:   svcCtx,
		workType: workType,
	}
}

func (l *RecommendWorksLogic) RecommendWorks(req *types.RecommendWorksReq) (resp *types.RecommendWorksResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	l.UserId = userId

	startTimeStampMs = time.Now().UnixMilli()

	resp = &types.RecommendWorksResp{}

	totalCount, err := model.GetRecommendWorksCount(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := calculateTotalPages(totalCount, req.Count)

	// 获取实际应该返回的页码（实现循环）
	actualPage := getActualPage(req.Page, totalPages)

	offset := (actualPage - 1) * req.Count

	works, err, _ := l.getWorksOrderByVisitors(offset, req.Count)
	if err != nil {
		return nil, err
	}

	fmt.Println("func time (ms):", time.Now().UnixMilli()-startTimeStampMs)

	// 之前的逻辑
	// works, unTalkCharacters, err, hasPreview := l.getWorks()
	// if err != nil {
	// 	return nil, err
	// }
	// // unTalkCharacters 中的3个放在works前面，其它的打乱顺序
	// reorderWorks := make([]*model.Work, 0, len(works)+len(unTalkCharacters))
	// if len(unTalkCharacters) < 3 {
	// 	reorderWorks = append(reorderWorks, unTalkCharacters...)
	// } else {
	// 	reorderWorks = append(reorderWorks, unTalkCharacters[:3]...)
	// 	works = unTalkCharacters[3:]
	// }

	// 打乱works
	rand.Shuffle(len(works), func(i, j int) {
		works[i], works[j] = works[j], works[i]
	})

	// reorderWorks = append(reorderWorks, works...)

	// 构建响应
	workBasicInfos := make([]types.WorkBasicInfoAndMsg, 0, len(works))

	// 如果works数量不足5个，从已聊过的作品中补充
	if len(works) < 5 {
		talkedWorks, err := l.getTalkedWorksOrderByVisitors(offset, req.Count)
		if err != nil {
			return nil, err
		}

		var wg1 sync.WaitGroup

		wg1.Add(len(talkedWorks))

		for _, work := range talkedWorks {
			workBasicInfo := types.WorkBasicInfoAndMsg{
				WorkBasicInfoDetail: types.WorkBasicInfoDetail{
					Id:          work.Id,
					Name:        work.Name,
					Avatar:      work.Avatar,
					Additional:  work.Additional,
					Favorites:   work.Favorites,
					Visitors:    work.Visitors,
					CreatedAt:   work.CreatedAt.Unix(),
					UpdatedAt:   work.UpdatedAt.Unix(),
					Description: work.Description,
					Type:        work.Type,
					Detail:      work.Detail,
				},
			}

			go func() {
				defer wg1.Done()

				handleResp, err := l.HandleWorkBasicInfo(&model.Work{
					Id:         work.Id,
					Additional: work.Additional,
					Extra:      work.Extra,
					Detail:     work.Detail,
				}, 2)

				if err != nil {
					logx.Error("HandleWorkBasicInfo err:", err)
					return
				}

				if handleResp != nil {
					workBasicInfo.PersonaInfo = types.RecommendPersonaInfo{
						Persona:             handleResp.Persona,
						BuiltinPersonas:     handleResp.BuiltinPersonas,
						ReputationLevel:     handleResp.ReputationLevel,
						ReputationValue:     handleResp.ReputationValue,
						AllBondRelations:    handleResp.AllBondRelations,
						CurrentBondRelation: handleResp.CurrentBondRelation,
						LastPersona:         handleResp.LastPersona,
						GreetingContent:     handleResp.GreetingContent,
						GreetingAudios:      handleResp.GreetingAudios,
						GreetingReplies:     handleResp.GreetingReplies,
					}

					workBasicInfo.Messages = handleResp.Messages
					workBasicInfo.Rounds = handleResp.Rounds
					workBasicInfo.Unread = handleResp.Unread
					workBasicInfo.Next = handleResp.Next
				}

				workBasicInfos = append(workBasicInfos, workBasicInfo)
			}()
		}

		wg1.Wait()
	}

	var wg sync.WaitGroup

	wg.Add(len(works))

	for _, work := range works {
		workBasicInfo := types.WorkBasicInfoAndMsg{
			WorkBasicInfoDetail: types.WorkBasicInfoDetail{
				Id:          work.Id,
				Name:        work.Name,
				Avatar:      work.Avatar,
				Additional:  work.Additional,
				Favorites:   work.Favorites,
				Visitors:    work.Visitors,
				CreatedAt:   work.CreatedAt.Unix(),
				UpdatedAt:   work.UpdatedAt.Unix(),
				Description: work.Description,
				Type:        work.Type,
				Detail:      work.Detail,
			},
		}

		go func() {
			defer wg.Done()
			// temp_zhiai 临时处理，后续没聊过天的count改为0
			handleResp, err := l.HandleWorkBasicInfo(&model.Work{
				Id:         work.Id,
				Additional: work.Additional,
				Extra:      work.Extra,
				Detail:     work.Detail,
			}, 10)

			if err != nil {
				logx.Error("HandleWorkBasicInfo err:", err)
				return
			}

			if handleResp != nil {
				workBasicInfo.PersonaInfo = types.RecommendPersonaInfo{
					Persona:             handleResp.Persona,
					BuiltinPersonas:     handleResp.BuiltinPersonas,
					ReputationLevel:     handleResp.ReputationLevel,
					ReputationValue:     handleResp.ReputationValue,
					AllBondRelations:    handleResp.AllBondRelations,
					CurrentBondRelation: handleResp.CurrentBondRelation,
					LastPersona:         handleResp.LastPersona,
					GreetingContent:     handleResp.GreetingContent,
					GreetingAudios:      handleResp.GreetingAudios,
					GreetingReplies:     handleResp.GreetingReplies,
				}

				// temp_zhiai 临时处理，后续需要根据业务逻辑调整
				if len(handleResp.Messages) > 0 {
					workBasicInfo.Messages = handleResp.Messages
				}

				workBasicInfo.Rounds = handleResp.Rounds
				workBasicInfo.Unread = handleResp.Unread
				workBasicInfo.Next = handleResp.Next
			}

			workBasicInfos = append(workBasicInfos, workBasicInfo)
		}()
	}

	wg.Wait()

	resp.Works = workBasicInfos

	fmt.Println("func time (ms):", time.Now().UnixMilli()-startTimeStampMs)

	return resp, nil
}

func (l *RecommendWorksLogic) getTalkedWorksOrderByVisitors(offset, limit int) (res []*model.Work, err error) {
	works, err := model.GetTalkedWorksOrderByVisitors(l.svcCtx.DB, l.ctx, l.UserId, 0, 5)
	if err != nil {
		logx.Error("getTalkedWorksOrderByVisitors err:", err)
		return nil, err
	}
	return works, nil
}

func (l *RecommendWorksLogic) getWorksOrderByVisitors(offset, limit int) (res []*model.Work, err error, hasPreview bool) {
	hasPreview = true

	works, err := model.GetRecommendWorksOrderByVisitors(l.svcCtx.DB, l.ctx, l.UserId, offset, limit)
	if err != nil {
		logx.Error("获取推荐作品失败:", err)
		return nil, err, false
	}
	return works, nil, hasPreview

}

// unTalkCharacters 未聊过天的人物
func (l *RecommendWorksLogic) getWorks() (res []*model.Work, unTalkCharacters []*model.Work, err error, hasPreview bool) {
	IsPreview := false

	workTypeAndCount, ok := l.svcCtx.Config.RecommendWorks[l.workType]
	if !ok {
		return nil, nil, fmt.Errorf("work type not found"), false
	}

	for workType, count := range workTypeAndCount {
		if workType == "character" {
			unTalkCharacters, err = model.GetRecommendCharacters(l.svcCtx.DB, l.ctx, l.UserId, count)
			if err != nil {
				logx.Error("获取推荐人物失败:", err)
				return nil, nil, err, false
			}

			if len(unTalkCharacters) < 3 {
				works, err := model.GetRecommendCharactersNoUser(l.svcCtx.DB, l.ctx, count-len(unTalkCharacters))
				if err != nil {
					logx.Error("获取推荐人物失败:", err)
					return nil, nil, err, false
				}

				IsPreview = true
				res = append(res, works...)
			}

		} else {
			works, err := model.GetRecommendWorks(l.svcCtx.DB, l.ctx, workType, count)
			if err != nil {
				logx.Error("获取推荐作品失败:", err)
				return nil, nil, err, false
			}
			res = append(res, works...)
		}
	}
	return res, unTalkCharacters, nil, IsPreview
}

func calculateTotalPages(totalCount int, pageSize int) int {
	if pageSize <= 0 {
		return 0
	}
	if totalCount <= 0 {
		return 1 // 至少返回1页（空数据）
	}
	return (totalCount + pageSize - 1) / pageSize // 向上取整计算总页数
}

func getActualPage(page int, totalPages int) int {
	if totalPages <= 0 {
		return 1
	}

	// 使用取模运算实现循环
	actualPage := page % totalPages

	// 当余数为0时，实际是最后一页
	if actualPage == 0 {
		actualPage = totalPages
	}

	return actualPage
}

func (l *RecommendWorksLogic) HandleWorkBasicInfo(workBasicInfo *model.Work, msgCount int) (*types.GetMessagesResp, error) {
	resp, err := common.HandleWorkInfo(l.ctx, l.svcCtx, workBasicInfo, l.UserId, true, msgCount)

	if err != nil {
		return nil, err
	}

	return resp, nil
}
