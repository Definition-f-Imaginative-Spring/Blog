package captcha

import (
	"image/color"
	"log"

	"github.com/mojocn/base64Captcha"
)

// 使用默认的内存存储
var store = base64Captcha.DefaultMemStore

// Generate 生成图形验证码
func Generate() (string, string, error) {
	// 配置验证码参数: 高度40, 宽度120, 长度6, 干扰强度0, 噪点0
	driver := &base64Captcha.DriverString{
		Height:          40,
		Width:           120,
		NoiseCount:      0,
		ShowLineOptions: 0,
		Length:          4,
		Source:          "1234567890",
		BgColor: &color.RGBA{
			R: 255, G: 255, B: 255, A: 255,
		},
		Fonts: nil,
	}

	c := base64Captcha.NewCaptcha(driver.ConvertFonts(), store)

	id, b64s, err := c.Generate()
	return id, b64s, err
}

// Verify 验证验证码
func Verify(id, value string) bool {
	log.Printf("【验证码验证】接收到参数：id=[%s](长度%d), value=[%s](长度%d)",
		id, len(id), value, len(value))

	if id == "" || value == "" {
		log.Println("验证码无效")
		return false
	}

	ok := store.Verify(id, value, true)
	if !ok {
		log.Println("【验证码无效】原因：store验证失败（ID不存在/值不匹配/已过期/已被删除）")
	} else {
		log.Println("【验证码验证】成功！！！")
	}
	return ok
}
