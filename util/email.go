package util

import (
	"fmt"
	"regexp"

	"gopkg.in/gomail.v2"
)

// smtp和发件人
// "smtp_addr": "smpt.163.com"
// "sender": "dr_o_passport@163.com"

type EmailConfig struct {
	SMTPAddr string
	Sender   string
	Password string
}

type EmailSender struct {
	EmailConfig
}

func NewEmailSender(config EmailConfig) *EmailSender {
	return &EmailSender{
		EmailConfig: config,
	}
}

func (s *EmailSender) SendEmail(to string, subject string, body string) error {
	// create a new email
	email := gomail.NewMessage()
	email.SetHeader("From", email.FormatAddress(s.Sender, ""))
	email.SetHeader("To", to)
	email.SetHeader("Subject", subject)
	email.SetBody("text/html", body)
	// email.Attach(attachment)

	// create a new smtp client
	smtpClient := gomail.NewDialer(s.SMTPAddr, 465, s.Sender, s.Password)
	// smtpClient.TLSConfig = &tls.Config{
	// 	InsecureSkipVerify: true,
	// }
	smtpClient.SSL = true
	// send the email
	if err := smtpClient.DialAndSend(email); err != nil {
		fmt.Println("send email error:", err)
		return err
	}

	return nil
}

func CheckEmailFormat(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
