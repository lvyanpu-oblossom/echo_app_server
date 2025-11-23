package ai

import (
	"echo_app_golang/internal/types"
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

// TestPublishStory 测试发布故事接口
func TestPublishStory(t *testing.T) {
	t.Run("发布故事成功", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"name":               "测试科幻故事",
			"author_id":          "1942609357082464256",
			"origin_author_name": "AI助手",
			"chapters":           `[{"title":"第一章：开始","content":"这是一个科幻故事的开始..."},{"title":"第二章：发展","content":"故事继续发展..."}]`,
			"tags":               `["科幻","冒险","爱情"]`,
			"cover":              "https://example.com/cover.jpg",
			"task_output": `{
				"story_extraction": {
					"novel_type": "科幻",
					"world_settings": {"setting": "未来世界"},
					"character_settings": [
						{
							"name": "汪夕",
							"role": "主角",
							"stages": [
								{
									"section": "黑市少年",
									"name": "汪夕",
									"gender": "男",
									"age": "儿童",
									"species": "人类",
									"occupation_identity": "黑市非法脑机产品贩卖者",
									"appearances": "12岁少年模样，手臂以一种非人类的角度反折在身后",
									"attire": "藏蓝色衬衣，棕色长裤，衣服上面有黑色的液体痕迹",
									"vocal_timbre": "叛逆少年音",
									"personality_tags": "渴望家庭和正常生活，依赖脑机LSD",
									"backgrounds": "自幼被范任伦控制，在黑市贩卖非法脑机产品，没有父母和亲戚，唯一的精神寄托是脑机LSD和洛城中学门口的女孩。",
									"language_style": "语气冲动，叛逆，对成人世界充满不信任，用词直接。",
									"greeting_content": "哟，找我有什么事？别跟我扯什么大道理，我听不懂。有货要吗？没钱就滚蛋。"
								}
							]
						}
					]
				},
				"story_foreword": {
					"foreword": {
						"cn": "这是一个关于未来世界的故事",
						"en": "This is a story about the future world"
					}
				},
				"story_cover": {
					"portrait": "https://example.com/story_portrait.jpg"
				},
				"character_avatar": {
					"characters": {
						"汪夕": {
							"avatar": "https://example.com/character_avatar.jpg",
							"portrait": "https://example.com/character_portrait.jpg",
							"background": "https://example.com/character_background.jpg"
						}
					}
				},
				"multi_voices": {
					"chapters": [
						{
							"paragraphs": [{
								"duration_ms": 12,
								"content": "这是一个科幻故事的开始..."
							}],
							"audio_url": "https://example.com/voice.mp3"
						}
					]
				}
			}`,
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/publish/story", BaseURL)).
			SetJSONBody(requestBody).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data").
			ExpectJSONFieldExists("data.work_id").
			PrintBody()
	})

	t.Run("发布故事缺少必要参数", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"author_id":          1942609357082464256,
			"origin_author_name": "AI助手",
			"chapters":           `[{"title":"第一章","content":"内容"}]`,
			"tags":               `["科幻"]`,
			"cover":              "https://example.com/cover.jpg",
			"task_output":        `{"story_extraction":{"novel_type":"科幻","character_settings":[]}}`,
			// 缺少name字段
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/publish/story", BaseURL)).
			SetJSONBody(requestBody).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})

	t.Run("发布故事参数类型错误", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"name":               "测试故事",
			"author_id":          "invalid_author_id", // 应该是int64
			"origin_author_name": "AI助手",
			"chapters":           `[{"title":"第一章","content":"内容"}]`,
			"tags":               `["科幻"]`,
			"cover":              "https://example.com/cover.jpg",
			"task_output":        `{"story_extraction":{"novel_type":"科幻","character_settings":[]}}`,
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/publish/story", BaseURL)).
			SetJSONBody(requestBody).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})
}

func TestPublishStory2(t *testing.T) {
	reqBody, _ := os.ReadFile("publish_sample.json")

	util.NewHttpClient("POST", fmt.Sprintf("%s/publish/story", BaseURL)).
		SetBody(reqBody).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		ExpectJSONFieldExists("data").
		ExpectJSONFieldExists("data.work_id").
		PrintBody()
}

func TestPublishCharacter(t *testing.T) {
	request := `
{
    "name": "测试科幻故事",
    "author_id": "1942609357082464256",
    "origin_author_name": "AI助手",
    "tags": ["科幻"],
    "recommend_status": 1,
    "avatar": "https://example.com/avatar.jpg",
	"portrait": "https://example.com/portrait.jpg",
    "background": "https://example.com/background.jpg",
    "gender": 1,
    "timbre": "test_timbre",
    "description": "测试描述",
    "recommend_video": "https://example.com/recommend_video.mp4",
    "greeting_content": "测试打招呼内容",
    "greeting_replies": ["测试开场白回复"],
    "extra":{
        "memory_fragments": [{
            "name": "测试记忆片段",
            "content": "测试记忆片段内容",
            "round": 1
        }]
    }
}
`
	var req *types.PublishCharacterReq
	err := json.Unmarshal([]byte(request), &req)
	if err != nil {
		t.Fatalf("Failed to unmarshal request: %v", err)
	}

	resp := map[string]types.PublishCharacterResp{}
	util.NewHttpClient("POST", fmt.Sprintf("%s/publish/character", BaseURL)).
		SetJSONBody(req).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		ExpectJSONFieldExists("data").
		ExpectJSONFieldExists("data.work_id").
		UnmarshalResponseBody(&resp).
		PrintBody()

	req.WorkID = resp["data"].WorkID
	req.Description = "测试描述2"
	req.RecommendStatus = 0
	// req.GreetingContent = "测试打招呼内容2"
	// req.GreetingReplies = []string{"测试开场白回复2"}
	// req.Extra.MemoryFragments = []types.MemoryFragment{
	// 	{Name: "测试记忆片段2", Content: "测试记忆片段内容2", Round: 2},
	// }

	util.NewHttpClient("POST", fmt.Sprintf("%s/publish/character", BaseURL)).
		SetJSONBody(req).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		ExpectJSONFieldExists("data").
		ExpectJSONFieldExists("data.work_id").
		PrintBody()
}
