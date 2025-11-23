package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

// TestRagQuery 测试RAG查询接口
func TestRagQuery(t *testing.T) {
	t.Run("查询待处理RAG任务", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/rag/query?count=10", BaseURL)).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("taskid").
			ExpectJSONFieldExists("data")
	})

	t.Run("查询RAG任务", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/conversations/rag/query", BaseURL)).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// TestRagResult 测试RAG结果处理接口
func TestRagResult(t *testing.T) {
	t.Run("成功处理RAG任务", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/rag/result", BaseURL)).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"taskid":  "1949056774690574336",
				"message": "success",
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})

	t.Run("失败处理RAG任务", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/conversations/rag/result", BaseURL)).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"taskid":  "1949056839295438848",
				"message": "failure",
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}
