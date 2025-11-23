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

type GenerateChapterOutlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
}

func NewGenerateChapterOutlineLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter) *GenerateChapterOutlineLogic {
	return &GenerateChapterOutlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
	}
}

func (l *GenerateChapterOutlineLogic) GenerateChapterOutline(req *types.GenerateChapterOutlineReq) (resp *types.GenerateChapterOutlineResp, err error) {
	if req.Stream {
		streamingGenerator := ai.NewStreamingGenerator(l.svcCtx.Config.ModelConf.ModelUrl, l.w, ai.ChapterOutline)

		//req.Stream = "true"
		err = streamingGenerator.HandleStreamingRequest(l.svcCtx, l.ctx, "chapter_outline", &ai.GenerateChapterOutlineReq{
			Outline:  req.Outline,
			Outlines: req.Outline,
			Stream:   "true",
		})
		if err != nil {
			return nil, err
		}
		return nil, nil
	} else {
		return nil, errors.New("请使用流式请求")
	}
}
