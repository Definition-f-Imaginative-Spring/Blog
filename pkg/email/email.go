package email

import (
	"Blog/pkg/config"
	appErr "Blog/pkg/errors"
	"log"

	"gopkg.in/gomail.v2"
)

// SendEmail 发送邮件
func SendEmail(to string, subject string, body string) error {
	cfg := config.Get().Email
	m := gomail.NewMessage()
	m.SetHeader("From", cfg.Username)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(cfg.Host, cfg.Port, cfg.Username, cfg.Password)

	err := d.DialAndSend(m)
	if err != nil {
		log.Println("发送验证码错误:", err)
		return appErr.NewWithErr(appErr.CodeServiceUnavailable, "发送邮件失败", err)
	}
	return nil
}
