package llm_service_test

import (
	"fmt"
	"log"
	"rustpbx-backend/internal/service/llm_service"
	"testing"
)

func TestImageToText(t *testing.T) {
	rs, err := llm_service.ImageToText("https://pic35.photophoto.cn/20150511/0034034892281415_b.jpg")
	if err != nil {
		log.Println(err)
	}
	fmt.Println(rs)
}

func TestToBase64(t *testing.T) {
	rs := llm_service.ToBase64("./test.png")
	fmt.Println(rs)
}

func TestMain(m *testing.M) {
	rs, err := llm_service.ImageToText(llm_service.ToBase64("./test.png"))
	if err != nil {
		log.Println(err)
	}
	fmt.Println(rs)
}
