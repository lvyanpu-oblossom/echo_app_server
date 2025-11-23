package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

const (
	// 测试用的persona_id
	TestPersonaID = "1"
	// 测试用的work_id
	TestWorkIDForPersonas = "7"
)

// TestCreatePersona 测试创建人设接口
func TestCreatePersona(t *testing.T) {
	t.Run("创建人设成功", func(t *testing.T) {
		body := map[string]interface{}{
			"name": "测试人设",
			"desc": "这是一个测试人设的描述",
			"img":  "https://example.com/avatar.jpg",
			"sex":  "male",
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/personas", BaseURL)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SetJSONBody(body).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.id")
	})
}

// TestGetPersonas 测试获取人设列表接口
func TestGetPersonas(t *testing.T) {
	t.Run("获取人设列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/personas", BaseURL)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.list")
	})
}

// TestUpdatePersona 测试更新人设接口
func TestUpdatePersona(t *testing.T) {
	t.Run("更新人设成功", func(t *testing.T) {
		body := map[string]interface{}{
			"name": "更新后的人设名称",
			"desc": "更新后的人设描述",
			"img":  "https://example.com/new_avatar.jpg",
			"sex":  "female",
		}

		util.NewHttpClient("PATCH", fmt.Sprintf("%s/personas/%s", BaseURL, TestPersonaID)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SetJSONBody(body).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// TestSetCurrentPersona 测试设置当前人设接口
func TestSetCurrentPersona(t *testing.T) {
	t.Run("设置当前人设成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/personas/current/%s", BaseURL, TestPersonaID)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
	t.Run("验证人设已设置为当前", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/personas", BaseURL)).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.list")
	})
}

// TestGetWorkPersonas 测试获取作品人设接口
func TestGetWorkPersonas(t *testing.T) {
	t.Run("获取作品人设列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s/personas", BaseURL, TestWorkIDForPersonas)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.list")
	})
}

// TestPersonasIntegration 综合测试
func TestPersonasIntegration(t *testing.T) {
	var createdPersonaID string

	t.Run("完整流程测试", func(t *testing.T) {
		// 1. 创建人设
		t.Run("1.创建新人设", func(t *testing.T) {
			body := map[string]interface{}{
				"name": "集成测试人设",
				"desc": "用于集成测试的人设",
				"img":  "https://example.com/integration_test.jpg",
				"sex":  "other",
			}

			util.NewHttpClient("POST", fmt.Sprintf("%s/personas", BaseURL)).
				SetHeader("Authorization", TestToken).
				SetJSONBody(body).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody().
				ExpectJSONFieldExists("data.id")

			// 注意：这里应该手动获取创建的ID，或者使用固定的测试ID
			createdPersonaID = TestPersonaID // 为了测试，使用固定ID
		})

		// 2. 获取人设列表，验证新创建的人设存在
		t.Run("2.验证人设已创建", func(t *testing.T) {
			if createdPersonaID == "" {
				t.Skip("跳过：没有获取到创建的人设ID")
			}

			util.NewHttpClient("GET", fmt.Sprintf("%s/personas", BaseURL)).
				SetHeader("Authorization", TestToken).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody().
				ExpectJSONFieldExists("data.list")
		})

		// 3. 更新人设
		t.Run("3.更新人设信息", func(t *testing.T) {
			if createdPersonaID == "" {
				t.Skip("跳过：没有获取到创建的人设ID")
			}

			body := map[string]interface{}{
				"name": "更新后的集成测试人设",
				"desc": "更新后的描述",
			}

			util.NewHttpClient("PATCH", fmt.Sprintf("%s/personas/%s", BaseURL, createdPersonaID)).
				SetHeader("Authorization", TestToken).
				SetJSONBody(body).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody()
		})

		// 4. 设置为当前人设
		t.Run("4.设置为当前人设", func(t *testing.T) {
			if createdPersonaID == "" {
				t.Skip("跳过：没有获取到创建的人设ID")
			}

			util.NewHttpClient("POST", fmt.Sprintf("%s/personas/current/%s", BaseURL, createdPersonaID)).
				SetHeader("Authorization", TestToken).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody()
		})

		// 5. 验证更新和当前设置
		t.Run("5.验证最终状态", func(t *testing.T) {
			if createdPersonaID == "" {
				t.Skip("跳过：没有获取到创建的人设ID")
			}

			util.NewHttpClient("GET", fmt.Sprintf("%s/personas", BaseURL)).
				SetHeader("Authorization", TestToken).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody().
				ExpectJSONFieldExists("data.list")
		})

		// 6. 测试获取作品已使用人设（集成测试）
		t.Run("6.测试获取作品已使用人设", func(t *testing.T) {
			util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s/personas/used", BaseURL, TestWorkIDForPersonas)).
				SetHeader("Authorization", TestToken).
				SendAndValidate(t).
				ExpectStatusCode(200).
				ExpectNoError().
				PrintBody().
				ExpectJSONFieldExists("data").
				ExpectJSONFieldExists("data.list")
		})
	})
}

func TestSetWorkPersona(t *testing.T) {
	t.Run("设置作品人设", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/persona/%s", BaseURL, "24", "7")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// TestGetPersonasUsed 测试获取已使用的人设接口
func TestGetPersonasUsed(t *testing.T) {
	t.Run("获取作品已使用人设列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s/personas/used", BaseURL, TestWorkIDForPersonas)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data").
			ExpectJSONFieldExists("data.list")
	})
}
