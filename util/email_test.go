package util

import (
	"fmt"
	"math/rand"
	"strconv"
	"testing"
)

func TestSendEmail(t *testing.T) {
	emailSender := NewEmailSender(EmailConfig{
		SMTPAddr: "smtp.163.com",
		Sender:   "dr_o_passport@163.com",
		Password: "VYsUmnLtevm4PXRt",
	})

	code := strconv.Itoa(rand.Intn(900000) + 100000)
	//err := emailSender.SendEmail("287603490@qq.com", "test", "test")
	// 设置 HTML 内容
	htmlBody := fmt.Sprintf(`
		<html>
		<body>
			<h2 style="margin-top:30px;text-align:center">Verify your email</h2>
			<p style="text-align:center">Enter the verification code <strong>%s</strong></p>
			<p style="text-align:center">This will confirm your email and complete your registration.</p>
			<p style="margin-top:60px">The code is valid for 20 minutes</p>
		</body>
		</html>
	`, code)

	err := emailSender.SendEmail("zxd8@qq.com", code+" is your Triple V verification", htmlBody)
	if err != nil {
		t.Errorf("SendEmail failed: %v", err)
	}
}

func TestUUID(t *testing.T) {
	uuid := CreateUUID()
	fmt.Println(uuid)
}
