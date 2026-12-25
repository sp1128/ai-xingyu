package smtp

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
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

func TestCustomEmailDefaultBodyUsesBrand(t *testing.T) {
	subject, body, htmlBody := buildCustomEmailContent("", "")
	if subject != "SMTP 配置测试邮件" {
		t.Fatalf("unexpected subject: %q", subject)
	}
	for _, want := range []string{"星屿AI", "https://ai.xingyu350.com"} {
		if !strings.Contains(body, want) || !strings.Contains(htmlBody, want) {
			t.Fatalf("custom email missing brand %q: body=%q", want, body)
		}
	}
	if strings.Contains(body, "Dujiao-Next") || strings.Contains(htmlBody, "Dujiao-Next") {
		t.Fatalf("custom email leaked upstream brand: %q", body)
	}
}

func TestOrderEmailCustomTemplateRenderedInHTML(t *testing.T) {
	input := notificationcontract.OrderStatusEmailInput{
		OrderNo:         "DJ456",
		Status:          "delivered",
		Amount:          money.FromDecimal(decimal.NewFromFloat(146)),
		Currency:        "CNY",
		IsGuest:         true,
		FulfillmentInfo: "交付密钥XYZ",
		Instructions:    "使用说明ABC",
	}

	// 默认模板：不算自定义，HTML 保持固定版式
	_, _, custom := buildOrderStatusContentFromTemplateCustom(input, "zh-CN", settingsmessaging.DefaultOrderEmailTemplateSetting())
	if custom {
		t.Fatalf("default template should not be flagged custom")
	}

	// 自定义模板：HTML 渲染同一份正文（转义+换行），订单表/按钮保留，交付内容不重复
	tmpl := settingsmessaging.DefaultOrderEmailTemplateSetting()
	tmpl.Templates.DeliveredWithContent.ZHCN.Body = "自定义正文 {{order_no}}\n<script>alert(1)</script>\n交付：{{fulfillment_info}}"
	subject, body, custom := buildOrderStatusContentFromTemplateCustom(input, "zh-CN", tmpl)
	if !custom {
		t.Fatalf("customized template should be flagged custom")
	}
	htmlBody := buildOrderStatusHTMLWithCustomBody(input, "zh-CN", subject, body)
	for _, want := range []string{"自定义正文 DJ456", "&lt;script&gt;", "查看订单", "https://ai.xingyu350.com/guest/orders", "订单号"} {
		if !strings.Contains(htmlBody, want) {
			t.Fatalf("custom html missing %q", want)
		}
	}
	if strings.Contains(htmlBody, "<script>alert") {
		t.Fatalf("custom body not escaped in html")
	}
	if strings.Count(htmlBody, "交付密钥XYZ") != 1 {
		t.Fatalf("fulfillment should appear once, html=%q", htmlBody)
	}
	if strings.Contains(htmlBody, "使用说明ABC") && !strings.Contains(body, "使用说明ABC") {
		t.Fatalf("instructions duplicated outside custom body")
	}
}
