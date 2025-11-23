package ai

import (
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"echo_app_golang/util"
)

const (
	// BaseURL = "https://echo-app-echo-service-cnrvmbjrke.cn-beijing.fcapp.run/api"
	InviteBaseURL = "http://localhost:8888/api"
)

var logger *log.Logger

// 初始化日志文件
func initInviteTest() {
	// 创建日志文件在当前目录
	logFile, err := os.OpenFile("invite_api_test.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(fmt.Sprintf("无法创建日志文件: %v", err))
	}

	// 创建日志记录器
	logger = log.New(logFile, "", log.LstdFlags)

	// 记录测试开始时间
	logger.Printf("=== 邀请系统API测试开始 - %s ===\n", time.Now().Format("2006-01-02 15:04:05"))
}

// logTestStart 记录测试开始
func logTestStart(testName string) {
	logger.Printf("\n=== %s ===", testName)
}

// logTestEnd 记录测试结束
func logTestEnd(testName string) {
	logger.Printf("=== %s 结束 ===\n", testName)
}

// TestInviteApplication 测试申请邀请码接口
func TestInviteApplication(t *testing.T) {
	initInviteTest()

	t.Run("申请邀请码-正常情况", func(t *testing.T) {
		logTestStart("申请邀请码-正常情况")

		reqBody := map[string]interface{}{
			"email":   "287603490@qq.com",
			"purpose": "想要体验AI功能",
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/invite/apply", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()

		logTestEnd("申请邀请码-正常情况")
	})

	t.Run("申请邀请码-无效邮箱", func(t *testing.T) {
		logTestStart("申请邀请码-无效邮箱")

		reqBody := map[string]interface{}{
			"email":   "invalid-email",
			"purpose": "测试无效邮箱",
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/invite/apply", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			PrintBody()

		logTestEnd("申请邀请码-无效邮箱")
	})
}

// TestGetMyApplications 测试获取我的申请记录接口
func TestGetMyApplications(t *testing.T) {
	initInviteTest()

	t.Run("获取我的申请记录", func(t *testing.T) {
		logTestStart("获取我的申请记录")

		util.NewHttpClient("GET", fmt.Sprintf("%s/invite", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.invites").
			PrintBody()

		logTestEnd("获取我的申请记录")
	})
}

// TestUseInviteCode 测试使用邀请码接口
func TestUseInviteCode(t *testing.T) {
	initInviteTest()

	t.Run("使用邀请码-正常情况", func(t *testing.T) {
		logTestStart("使用邀请码-正常情况")

		reqBody := map[string]interface{}{
			"invite_code": "2DsE3C",
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/invite/use", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.reward").
			PrintBody()

		logTestEnd("使用邀请码-正常情况")
	})
}

// TestGetUserAssets 测试获取用户资产接口
func TestGetUserAssets(t *testing.T) {
	initInviteTest()

	t.Run("获取用户资产", func(t *testing.T) {
		logTestStart("获取用户资产")

		util.NewHttpClient("GET", fmt.Sprintf("%s/user/assets", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.assets").
			PrintBody()

		logTestEnd("获取用户资产")
	})
}

// 消费资产
func TestConsumeUserAssets(t *testing.T) {
	initInviteTest()

	t.Run("消费资产", func(t *testing.T) {
		logTestStart("消费资产")

		reqBody := map[string]interface{}{
			"asset_type":     "video_call_duration",
			"consume_amount": 10,
			"detail":         map[string]interface{}{"test": "test"},
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/user/assets/consume", InviteBaseURL)).
			SetHeader("Authorization", TestToken).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			ExpectJSONFieldExists("data.success").
			PrintBody()

		logTestEnd("消费资产")
	})
}

// TestManageApproveApplications 测试管理端批准申请接口
func TestManageApproveApplications(t *testing.T) {
	initInviteTest()

	t.Run("批准申请-正常情况", func(t *testing.T) {
		logTestStart("批准申请-正常情况")

		reqBody := map[string]interface{}{
			"ids": []int64{1, 2, 3},
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/manage/invite/approve", InviteBaseURL)).
			SetHeader("Authorization", APIKey).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()

		logTestEnd("批准申请-正常情况")
	})
}

// TestManageDeclineApplications 测试管理端拒绝申请接口
func TestManageDeclineApplications(t *testing.T) {
	initInviteTest()

	t.Run("拒绝申请-正常情况", func(t *testing.T) {
		logTestStart("拒绝申请-正常情况")

		reqBody := map[string]interface{}{
			"ids":    []int64{4, 5},
			"reason": "暂时不符合条件",
		}

		util.NewHttpClient("POST", fmt.Sprintf("%s/manage/invite/decline", InviteBaseURL)).
			SetHeader("Authorization", APIKey).
			SetJSONBody(reqBody).
			SetLogger(logger).
			PrintCurl().
			SendAndValidate(t).
			ExpectStatusCode(200).
			ExpectNoError().
			PrintBody()

		logTestEnd("拒绝申请-正常情况")
	})
}
