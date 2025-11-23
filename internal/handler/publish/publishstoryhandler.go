package publish

import (
	"encoding/json"
	"io"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/logic/publish"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func PublishStoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 手动读取和解析JSON数据
		body, err := io.ReadAll(r.Body)
		if err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  "Failed to read request body: " + err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		var req types.PublishStoryReq
		if err := json.Unmarshal(body, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  "Invalid JSON format: " + err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		l := publish.NewPublishStoryLogic(r.Context(), svcCtx)
		resp, err := l.PublishStory(&req)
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
