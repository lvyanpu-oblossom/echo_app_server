package manage_explore

import (
	"net/http"

	"echo_app_golang/internal/logic/manage_explore"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"

	"echo_app_golang/internal/config"
)

func CreateActivityHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateActivityReq
		if err := httpx.Parse(r, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		l := manage_explore.NewCreateActivityLogic(r.Context(), svcCtx)
		resp, err := l.CreateActivity(&req)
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
