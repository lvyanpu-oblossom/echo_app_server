package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

const (
	// BaseURL = "https://echo-app-echo-service-cnrvmbjrke.cn-beijing.fcapp.run/api"
	BaseURL = "http://localhost:8888/api"
	// 测试用的work_id
	TestWorkID = "7"
	// 测试用的user_id (通过token获取)
	TestWorksID = "1"
	TestToken   = "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ6aGl6aGkiLCJleHAiOjM1NTczODEyNDksImlhdCI6MTc1NzM4MTI0OSwibmFtZSI6InR0dHQiLCJzdWIiOiIxOTU3MDY4NTcyNTc2NDUyNjA4In0.GqZZMZcEm__UAO0n52s3keGTmXD6ACwtYeIMC4ppYYg"
)

// TestGetWork 测试获取作品详情接口
func TestGetWork(t *testing.T) {
	t.Run("获取作品基本信息", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s?need_detail3=true", BaseURL, TestWorkID)).
			PrintCurl().
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.work").
			ExpectJSONFieldExists("data.work.id").
			ExpectJSONFieldExists("data.work.name").
			ExpectJSONFieldExists("data.work.type").
			ExpectJSONFieldExists("data.work.status").
			ExpectJSONFieldExists("data.work.avatar").
			ExpectJSONFieldExists("data.work.favorites").
			ExpectJSONFieldExists("data.work.visitors")
	})

	t.Run("获取作品详情含作者信息", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("need_author", "true").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.work").
			ExpectJSONFieldExists("data.author").
			ExpectJSONFieldExists("data.author.user_id").
			ExpectJSONFieldExists("data.author.name").
			ExpectJSONFieldExists("data.author.avatar").
			PrintBody()
	})

	t.Run("获取作品详情含收藏状态", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("need_favorited", "true").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.work").
			ExpectJSONFieldExists("data.is_favorited").
			PrintBody()
	})

	t.Run("获取作品详情含扩展字段", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("need_detail2", "true").
			SetQueryParam("need_detail3", "true").
			SetQueryParam("need_extra", "true").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.work").
			ExpectJSONFieldExists("data.work.detail2").
			ExpectJSONFieldExists("data.work.detail3").
			ExpectJSONFieldExists("data.work.extra").
			PrintBody()
	})

	t.Run("获取作品详情含阅读进度", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetQueryParam("need_author", "true").
			SetQueryParam("need_favorited", "true").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.work").
			PrintBody()
	})

	t.Run("作品不存在", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, "999999")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(404).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/%s", BaseURL, TestWorkID)).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestFavoriteWork 测试收藏作品接口
func TestFavoriteWork(t *testing.T) {
	t.Run("收藏作品成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.code").
			ExpectJSONFieldExists("data.message").
			PrintBody()
	})

	t.Run("重复收藏作品", func(t *testing.T) {
		// 先收藏一次
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(200)

		// 再次收藏，应该返回已收藏
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})

	t.Run("收藏不存在的作品", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, "999999")).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(404).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestUnfavoriteWork 测试取消收藏作品接口
func TestUnfavoriteWork(t *testing.T) {
	t.Run("取消收藏作品成功", func(t *testing.T) {
		// 先收藏作品
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{}).
			SendAndValidate(t).
			ExpectStatusCode(200)

		// 然后取消收藏
		util.NewHttpClient("DELETE", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.code").
			ExpectJSONFieldExists("data.message").
			PrintBody()
	})

	t.Run("取消收藏未收藏的作品", func(t *testing.T) {
		util.NewHttpClient("DELETE", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})

	t.Run("取消收藏不存在的作品", func(t *testing.T) {
		util.NewHttpClient("DELETE", fmt.Sprintf("%s/works/%s/favorite", BaseURL, "999999")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(404).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("DELETE", fmt.Sprintf("%s/works/%s/favorite", BaseURL, TestWorkID)).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestGetFavoriteWorks 测试获取收藏列表接口
func TestGetFavoriteWorks(t *testing.T) {
	// 先收藏一些作品以便测试
	setupFavorites := func() {
		for _, workID := range []string{"1", "2", "3"} {
			util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/favorite", BaseURL, workID)).
				SetHeader("Authorization", TestToken).
				SetHeader("Content-Type", "application/json").
				SetJSONBody(map[string]interface{}{}).
				SendAndValidate(t).
				ExpectStatusCode(200)
		}
	}
	setupFavorites()

	t.Run("获取所有类型收藏列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取小说收藏列表", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "novel")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取收藏列表带总数", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			SetQueryParam("need_total", "true").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			ExpectJSONFieldExists("data.total").
			PrintBody()
	})

	t.Run("获取收藏列表带分页", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			SetQueryParam("count", "2").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取收藏列表带游标分页", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			SetQueryParam("count", "2").
			SetQueryParam("from", "1").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("不支持的收藏类型", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "invalid_type")).
			SetHeader("Authorization", TestToken).
			SendAndValidate(t).
			ExpectStatusCode(400).
			PrintBody()
	})

	t.Run("未提供认证token", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/favorites/%s", BaseURL, "all")).
			SendAndValidate(t).
			ExpectStatusCode(401).
			PrintBody()
	})
}

// TestSearchWorks 测试搜索作品接口
func TestSearchWorks(t *testing.T) {
	t.Run("搜索作品成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/search/%s", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			SetQueryParam("count", "2").
			// SetQueryParam("from", "1").
			SetQueryParam("need_total", "true").
			// SetQueryParam("keyword", "test").
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			ExpectJSONFieldExists("data.next").
			ExpectJSONFieldExists("data.total").
			PrintBody()
	})
}

// TestRecommendWorks 测试推荐作品接口
func TestRecommendWorks(t *testing.T) {
	t.Run("获取推荐作品成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/recommend/%s?count=1&page=1", BaseURL, "u1")).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取推荐作品成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/recommend/%s?count=3", BaseURL, "all")).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取推荐作品成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/recommend/%s?count=3", BaseURL, "story")).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})

	t.Run("获取推荐作品成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/works/recommend/%s?count=1", BaseURL, "story")).
			SetHeader("Authorization", TestToken).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.works").
			PrintBody()
	})
}

// TestSetReputationLevel 测试设置好感度等级接口
func TestSetReputationLevel(t *testing.T) {
	t.Run("设置好感度等级成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/reputation_level", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"level": 5,
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// TestSetReputationValue 测试设置好感度值接口
func TestSetReputationValue(t *testing.T) {
	t.Run("设置好感度值成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/reputation_value", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"value": 100,
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// TestSetRelation 测试设置关系状态接口
func TestSetRelation(t *testing.T) {
	t.Run("设置关系状态成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/works/%s/relation", BaseURL, TestWorkID)).
			SetHeader("Authorization", TestToken).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"relation": "朋友",
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}
