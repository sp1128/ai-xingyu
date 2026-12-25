package smtp

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/shared/mailbrand"
	"github.com/dujiao-next/internal/shared/money"
)

func TestOrderEmailHTMLFallbackBrand(t *testing.T) {
	input := notificationcontract.OrderStatusEmailInput{
		OrderNo:  "DJ123",
		Status:   "paid",
		Amount:   money.FromDecimal(decimal.NewFromFloat(10)),
		Currency: "CNY",
		IsGuest:  true,
	}
	subject, body := buildOrderStatusContent(input, "zh-CN")
	if !strings.Contains(body, "星屿AI 的网址：https://ai.xingyu350.com") {
		t.Fatalf("text body missing fallback brand: %q", body)
	}
	htmlBody := buildOrderStatusHTML(input, "zh-CN", subject)
	for _, want := range []string{"星屿AI", "DJ123", "查看订单", "https://ai.xingyu350.com/guest/orders", "https://t.me/staryu2817", "请勿直接回复"} {
		if !strings.Contains(htmlBody, want) {
			t.Fatalf("html missing %q", want)
		}
	}
	msg := buildAlternativeEmailMessage("a@example.com", "b@example.com", subject, body, htmlBody, "")
	if !strings.Contains(msg, "multipart/alternative") || !strings.Contains(msg, "text/html") || !strings.Contains(msg, "text/plain") {
		t.Fatalf("alternative message malformed: %q", msg[:200])
	}
}

func TestVerifyCodeHTML(t *testing.T) {
	htmlBody := buildVerifyCodeHTML("123456", "register", "zh-CN", mailbrand.Brand{})
	if !strings.Contains(htmlBody, "123456") || !strings.Contains(htmlBody, "星屿AI") {
		t.Fatalf("verify html missing code/brand")
	}
	_, body := buildVerifyCodeContent("123456", "register", "zh-CN", mailbrand.Brand{})
	if !strings.Contains(body, "https://ai.xingyu350.com") {
		t.Fatalf("verify text missing site url: %q", body)
	}
}
