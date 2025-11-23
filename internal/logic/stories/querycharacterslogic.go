package stories

import (
	"context"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCharactersLogic struct {
	logx.Logger
	ctx     context.Context
	svcCtx  *svc.ServiceContext
	worksId int64
}

func NewQueryCharactersLogic(ctx context.Context, svcCtx *svc.ServiceContext, worksId int64) *QueryCharactersLogic {
	return &QueryCharactersLogic{
		Logger:  logx.WithContext(ctx),
		ctx:     ctx,
		svcCtx:  svcCtx,
		worksId: worksId,
	}
}

func (l *QueryCharactersLogic) QueryCharacters() (resp *types.QueryCharactersResp, err error) {
	// 从work表查询角色记录
	var characters []model.Work
	err = l.svcCtx.DB.NewSelect().
		Model(&characters).
		Where("type = ? AND parent_work_id = ? AND is_deleted = 0", "character", l.worksId).
		Scan(l.ctx)

	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	characterList := make([]types.QueryCharacter, 0, len(characters))
	for _, character := range characters {
		var additional = character.Additional
		if additional == nil {
			additional = make(map[string]interface{})
		}

		characterInfo := types.QueryCharacter{
			Id:          int(character.Id),
			Name:        character.Name,
			Type:        character.Type,
			Avatar:      character.Avatar,
			Description: character.Description,
			Additional:  additional,
		}
		characterList = append(characterList, characterInfo)
	}

	return &types.QueryCharactersResp{
		Characters: characterList,
	}, nil
}
