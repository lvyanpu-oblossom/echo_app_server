package conversations

import (
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/logic/conversations"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func LikeMessageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LikeMessageReq
		if err := httpx.Parse(r, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		// 获取路径参数 id
		messageIdStr := pathvar.Vars(r)["id"]
		messageId, err := strconv.ParseInt(messageIdStr, 10, 64)
		if err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  "invalid message id",
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		l := conversations.NewLikeMessageLogic(r.Context(), svcCtx, messageId)
		resp, err := l.LikeMessage(&req)
		if err != nil {
			if codeErr, ok := err.(*config.CodeError); ok {
				errResp := map[string]interface{}{
					"type": codeErr.Error(),
				}
				w.WriteHeader(codeErr.Code)
				httpx.OkJsonCtx(r.Context(), w, errResp)
			} else {
				errResp := map[string]interface{}{
					"type": "internal_error",
					"msg":  err.Error(),
				}
				w.WriteHeader(http.StatusInternalServerError)
				httpx.OkJsonCtx(r.Context(), w, errResp)
			}
		} else {
			if resp != nil {
				resp := map[string]interface{}{
					"data": resp,
				}
				httpx.OkJsonCtx(r.Context(), w, resp)
			} else {
				httpx.Ok(w)
			}
		}
	}
}
