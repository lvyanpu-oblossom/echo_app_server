package stories

import (
	"context"
	"errors"
	"net/http"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	"echo_app_golang/lib/ai"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateOutlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

func NewGenerateOutlineLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *GenerateOutlineLogic {
	return &GenerateOutlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

func (l *GenerateOutlineLogic) GenerateOutline(req *types.GenerateOutlineReq) (resp *types.GenerateOutlineResp, err error) {
	if req.Stream {
		streamingGenerator := ai.NewStreamingGenerator(l.svcCtx.Config.ModelConf.ModelUrl, l.w, ai.Outline)
		err = streamingGenerator.HandleStreamingRequest(l.svcCtx, l.ctx, "outline", &ai.GenerateOutlineReq{
			Perspective:  req.Perspective,
			Tags:         req.Tags,
			CustomDemand: req.CustomDemand,
			Stream:       "true",
		})
		if err != nil {
			return nil, err
		}
		return nil, nil
	} else {
		return nil, errors.New("请使用流式请求")
	}
}
