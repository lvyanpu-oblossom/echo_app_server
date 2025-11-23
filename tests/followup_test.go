package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

// TestFollowup 测试追问接口
func TestFollowup(t *testing.T) {
	t.Run("正常追问请求", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/followup", BaseURL)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.assistant_message").
			ExpectJSONFieldExists("data.conversation").
			ExpectJSONFieldExists("data.total_unread")
	})
}
