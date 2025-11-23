package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

const (
	ActivityBaseURL = "http://localhost:8888/api"
	APIKey          = "4eac2d2a4a2b9e878b05e3e18600b3e4"
	TestActivityID  = "1"
	TestBannerID    = "1"
)

// Test explore_manage.api endpoints (admin endpoints requiring API key)
func TestCreateActivity(t *testing.T) {
	t.Run("创建活动成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/activities", ActivityBaseURL)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"name":        "Test Activity",
				"description": "Test activity description",
				"status":      1,
				"sort":        1,
				"from_time":   "2024-01-01 00:00:00",
				"to_time":     "2024-12-31 23:59:59",
				"icon":        "test_icon.png",
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.id")
	})
}

func TestUpdateActivity(t *testing.T) {
	t.Run("更新活动成功", func(t *testing.T) {
		util.NewHttpClient("PATCH", fmt.Sprintf("%s/explore/activities/%s", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"name":        "Updated Test Activity",
				"description": "Updated test activity description",
				"status":      1,
				"sort":        2,
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

func TestAddActivityWorks(t *testing.T) {
	t.Run("添加活动作品成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/activities/%s/works", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"works": []int64{6, 7, 8},
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

func TestTopActivityWork(t *testing.T) {
	t.Run("置顶活动作品成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/activities/%s/top/8", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})

	t.Run("置顶活动作品成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/activities/%s/top/7", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

func TestBottomActivityWork(t *testing.T) {
	t.Run("置底活动作品成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/activities/%s/bottom/8", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

func TestRemoveActivityWorks(t *testing.T) {
	t.Run("移除活动作品成功", func(t *testing.T) {
		util.NewHttpClient("DELETE", fmt.Sprintf("%s/explore/activities/%s/works", ActivityBaseURL, TestActivityID)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"works": []int64{1, 2},
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

func TestCreateBanner(t *testing.T) {
	t.Run("创建横幅成功", func(t *testing.T) {
		util.NewHttpClient("POST", fmt.Sprintf("%s/explore/banners", ActivityBaseURL)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"name":      "Test Banner",
				"type":      0,
				"link_url":  "https://example.com",
				"status":    "active",
				"sort":      1,
				"from_time": "2024-01-01 00:00:00",
				"to_time":   "2024-12-31 23:59:59",
				"cover":     "test_banner.jpg",
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.id")
	})
}

func TestUpdateBanner(t *testing.T) {
	t.Run("更新横幅成功", func(t *testing.T) {
		util.NewHttpClient("PATCH", fmt.Sprintf("%s/explore/banners/%s", ActivityBaseURL, TestBannerID)).
			SetHeader("X-API-Key", APIKey).
			SetHeader("Content-Type", "application/json").
			SetJSONBody(map[string]interface{}{
				"name":     "Updated Test Banner",
				"type":     0,
				"link_url": "https://updated-example.com",
				"status":   "active",
				"sort":     2,
			}).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()
	})
}

// Test explore.api endpoints (public endpoints)
func TestGetActivities(t *testing.T) {
	t.Run("获取活动列表成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/explore/activities/all", ActivityBaseURL)).
			SetQueryParam("page_no", "1").
			SetQueryParam("page_size", "10").
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.activities").
			ExpectJSONFieldExists("data.total")
	})
}

func TestGetActivityWorks(t *testing.T) {
	t.Run("获取活动作品列表成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/explore/activities/%s/works", ActivityBaseURL, TestActivityID)).
			SetQueryParam("page_no", "1").
			SetQueryParam("page_size", "10").
			SetQueryParam("type", "include").
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.works").
			ExpectJSONFieldExists("data.total")
	})

	t.Run("获取活动作品列表成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/explore/activities/%s/works", ActivityBaseURL, TestActivityID)).
			SetQueryParam("page_no", "1").
			SetQueryParam("page_size", "10").
			SetQueryParam("type", "exclude").
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.works").
			ExpectJSONFieldExists("data.total")
	})
}

func TestGetBanners(t *testing.T) {
	t.Run("获取横幅列表成功", func(t *testing.T) {
		util.NewHttpClient("GET", fmt.Sprintf("%s/explore/banners/active", ActivityBaseURL)).
			SetQueryParam("page_no", "1").
			SetQueryParam("page_size", "10").
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody().
			ExpectJSONFieldExists("data.banners").
			ExpectJSONFieldExists("data.total")
	})
}
