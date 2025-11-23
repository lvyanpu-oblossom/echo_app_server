package explore

import (
	"context"
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBannersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetBannersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBannersLogic {
	return &GetBannersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetBannersLogic) GetBanners(req *types.GetBannersReq) (resp *types.GetBannersResp, err error) {
	// 参数验证
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 查询数据库
	banners, total, err := model.GetBanners(l.svcCtx.DB, l.ctx, req.Type, req.PageNo, req.PageSize, req.FromTime, req.ToTime, req.IdOrName)
	if err != nil {
		logx.Errorf("获取横幅列表失败: %v", err)
		return nil, err
	}

	// 构建响应
	resp = &types.GetBannersResp{
		Total:   int64(total),
		Banners: make([]types.Banner, 0, len(banners)),
	}

	for _, banner := range banners {

		bannerItem := types.Banner{
			Id:       banner.Id,
			Name:     banner.Name,
			Type:     banner.Type,
			CoverUrl: banner.CoverUrl.String,
			LinkUrl:  banner.LinkUrl.String,
			Status:   banner.Status,
			Sort:     banner.Sort,
			FromTime: config.FormatTime(banner.FromTime),
			ToTime:   config.FormatTime(banner.ToTime),
		}
		if banner.ActivityID != 0 {
			bannerItem.ActivityID = banner.ActivityID
		}
		resp.Banners = append(resp.Banners, bannerItem)
	}

	return resp, nil
}
