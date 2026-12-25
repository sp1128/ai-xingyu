package smtp

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"strings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/i18n"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	"github.com/dujiao-next/internal/shared/mailbrand"
)

// 星屿AI主站品牌兜底：site_config.brand 未配置时邮件也不能出现空站点名/空网址。
const (
	defaultSiteName = "星屿AI"
	defaultSiteURL  = "https://ai.xingyu350.com"
	contactTelegram = "https://t.me/staryu2817"
	contactWhatsApp = "https://wa.me/16036084046?s=p"
)

func resolveBrand(brand mailbrand.Brand, siteName, siteURL string) (string, string) {
	name := strings.TrimSpace(siteName)
	if name == "" {
		name = strings.TrimSpace(brand.SiteName)
	}
	url := strings.TrimRight(strings.TrimSpace(siteURL), "/")
	if url == "" {
		url = strings.TrimRight(strings.TrimSpace(brand.SiteURL), "/")
	}
	if name == "" && url == "" {
		return defaultSiteName, defaultSiteURL
	}
	if name == "" {
		name = defaultSiteName
	}
	if url == "" {
		url = defaultSiteURL
	}
	return name, url
}

// renderBrandedHTML 主商城同款版式：灰底、白卡片、品牌头、页脚联系方式。
func renderBrandedHTML(siteName, siteURL, title, inner string) string {
	esc := html.EscapeString
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0"><title>%s</title></head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',Arial,sans-serif;">
<table width="100%%" cellpadding="0" cellspacing="0" style="background-color:#f4f4f5;padding:40px 20px;"><tr><td align="center">
<table width="560" cellpadding="0" cellspacing="0" style="max-width:560px;width:100%%;">
<tr><td style="padding-bottom:24px;text-align:center;"><span style="display:inline-block;background:#0f3d3e;color:#f5c451;border-radius:8px;padding:6px 10px;font-size:18px;font-weight:700;">✦</span> <span style="font-size:20px;font-weight:700;color:#18181b;">%s</span></td></tr>
<tr><td style="background:#ffffff;border-radius:12px;border:1px solid #e4e4e7;padding:40px;">
<table width="100%%" cellpadding="0" cellspacing="0">
<tr><td style="font-size:22px;font-weight:700;color:#18181b;padding-bottom:16px;">%s</td></tr>
%s
</table></td></tr>
<tr><td style="padding-top:24px;text-align:center;font-size:13px;color:#71717a;line-height:1.8;">
<a href="%s" style="color:#71717a;text-decoration:none;">%s</a><br>
客服：<a href="%s" style="color:#0f766e;text-decoration:none;">Telegram</a> · <a href="%s" style="color:#0f766e;text-decoration:none;">WhatsApp</a>
<p style="font-size:12px;color:#a1a1aa;margin:8px 0 0;">此邮件由系统自动发送，请勿直接回复。</p>
</td></tr>
</table></td></tr></table></body></html>`,
		esc(title), esc(siteName), esc(title), inner, esc(siteURL), esc(siteURL), contactTelegram, contactWhatsApp)
}

func buildVerifyCodeHTML(code, purpose, locale string, brand mailbrand.Brand) string {
	normalized := normalizeLocale(locale)
	siteName, siteURL := resolveBrand(brand, "", "")
	subject, _ := buildVerifyCodeContent(code, purpose, locale, brand)
	// 去掉主题里的品牌前缀，卡片标题只留用途
	title := strings.TrimPrefix(subject, siteName+" - ")
	intro := "请使用以下验证码完成验证。如非本人操作，请忽略此邮件，切勿将验证码告知他人。"
	if normalized == i18n.LocaleEN {
		intro = "Use the code below to complete verification. If you did not request it, ignore this email and never share the code."
	}
	inner := fmt.Sprintf(`<tr><td style="font-size:15px;color:#52525b;line-height:1.6;padding-bottom:28px;">%s</td></tr>
<tr><td align="center" style="padding-bottom:8px;"><div style="display:inline-block;background:#f4f4f5;border:1px solid #e4e4e7;border-radius:8px;padding:16px 40px;font-size:32px;font-weight:700;letter-spacing:6px;color:#18181b;font-family:'Courier New',Courier,monospace;">%s</div></td></tr>`,
		html.EscapeString(intro), html.EscapeString(code))
	return renderBrandedHTML(siteName, siteURL, title, inner)
}

func buildOrderStatusHTML(input notificationcontract.OrderStatusEmailInput, locale, subject string) string {
	return buildOrderStatusHTMLWithCustomBody(input, locale, subject, "")
}

// buildOrderStatusHTMLWithCustomBody 渲染订单邮件 HTML。customBody 非空时（后台自定义模板
// 渲染出的正文）正文区展示该内容（转义 + pre-wrap 保留换行），与纯文本版一致，
// 交付内容/使用说明/游客提示已包含在正文中故不重复渲染；订单信息表与查看订单按钮保留。
func buildOrderStatusHTMLWithCustomBody(input notificationcontract.OrderStatusEmailInput, locale, subject, customBody string) string {
	normalized := normalizeLocale(locale)
	siteName, siteURL := resolveBrand(input.MailBrand, input.SiteName, input.SiteURL)
	status := strings.ToLower(strings.TrimSpace(input.Status))
	statusKey := "order.status." + status
	statusLabel := i18n.T(normalized, statusKey)
	if statusLabel == statusKey {
		statusLabel = input.Status
	}
	esc := html.EscapeString
	row := func(label, value string) string {
		return fmt.Sprintf(`<tr><td style="padding:8px 0;font-size:14px;color:#71717a;width:96px;">%s</td><td style="padding:8px 0;font-size:15px;color:#18181b;font-weight:600;">%s</td></tr>`, esc(label), esc(value))
	}
	rows := row("订单号", input.OrderNo) + row("状态", statusLabel)
	if status == constants.OrderStatusRefunded || status == constants.OrderStatusPartiallyRefunded {
		rows += row("退款金额", input.RefundAmount.String()+" "+strings.TrimSpace(input.Currency))
		if strings.TrimSpace(input.RefundReason) != "" {
			rows += row("退款原因", strings.TrimSpace(input.RefundReason))
		}
	} else {
		rows += row("金额", input.Amount.String()+" "+strings.TrimSpace(input.Currency))
	}
	message := "感谢您的购买。"
	switch status {
	case constants.OrderStatusPaid:
		message = "我们已收到您的付款，客服将人工处理，通常 24 小时内把卡密和自助充值地址通过邮件发到您的收货邮箱，请按邮件说明自助完成充值。无需提供账号密码。"
	case constants.OrderStatusDelivered, constants.OrderStatusCompleted:
		message = "卡密已发送，请按交付内容中的自助充值地址完成充值。感谢您的购买，如有问题请联系客服。"
	case constants.OrderStatusRefunded:
		message = "订单已退款，如有疑问请联系客服。"
	case constants.OrderStatusPartiallyRefunded:
		message = "订单已部分退款，如有疑问请联系客服。"
	}
	customBody = strings.TrimSpace(customBody)
	if customBody != "" {
		message = customBody
	}
	inner := fmt.Sprintf(`<tr><td style="padding-bottom:20px;"><table width="100%%" cellpadding="0" cellspacing="0" style="background:#fafafa;border:1px solid #e4e4e7;border-radius:8px;padding:8px 16px;">%s</table></td></tr>
<tr><td style="font-size:15px;color:#52525b;line-height:1.7;padding-bottom:24px;white-space:pre-wrap;word-break:break-word;">%s</td></tr>`, rows, esc(message))
	if customBody == "" && strings.TrimSpace(input.FulfillmentInfo) != "" {
		inner += fmt.Sprintf(`<tr><td style="padding-bottom:24px;"><div style="font-size:14px;color:#71717a;padding-bottom:8px;">交付内容</div><div style="background:#f4f4f5;border:1px solid #e4e4e7;border-radius:8px;padding:16px;font-size:14px;color:#18181b;line-height:1.7;white-space:pre-wrap;word-break:break-all;">%s</div></td></tr>`, esc(strings.TrimSpace(input.FulfillmentInfo)))
	}
	if customBody == "" && strings.TrimSpace(input.Instructions) != "" {
		inner += fmt.Sprintf(`<tr><td style="font-size:14px;color:#52525b;line-height:1.7;padding-bottom:24px;white-space:pre-wrap;">%s</td></tr>`, esc(strings.TrimSpace(input.Instructions)))
	}
	orderURL := siteURL + "/me/orders"
	if input.IsGuest {
		orderURL = siteURL + "/guest/orders"
	}
	inner += fmt.Sprintf(`<tr><td align="center" style="padding-bottom:16px;"><a href="%s" style="display:inline-block;background:#0f3d3e;color:#ffffff;text-decoration:none;font-size:15px;font-weight:600;border-radius:8px;padding:12px 36px;">查看订单</a></td></tr>`, esc(orderURL))
	if customBody == "" && input.IsGuest {
		inner += `<tr><td style="font-size:13px;color:#a1a1aa;line-height:1.6;text-align:center;">游客订单可使用下单邮箱与订单密码在网站查询订单详情。</td></tr>`
	}
	return renderBrandedHTML(siteName, siteURL, subject, inner)
}

func htmlEscape(s string) string { return html.EscapeString(s) }

// writeAlternativePart 写入 multipart/alternative 正文（纯文本 fallback + HTML）。
func writeAlternativePart(buf *bytes.Buffer, textBody, htmlBody string) {
	if strings.TrimSpace(htmlBody) == "" {
		buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		buf.WriteString(base64.StdEncoding.EncodeToString([]byte(textBody)))
		buf.WriteString("\r\n")
		return
	}
	boundary := "----=_DujiaoNextAlt_" + fmt.Sprintf("%d", len(textBody)+len(htmlBody))
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary))
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	buf.WriteString(base64.StdEncoding.EncodeToString([]byte(textBody)))
	buf.WriteString("\r\n")
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	buf.WriteString(base64.StdEncoding.EncodeToString([]byte(htmlBody)))
	buf.WriteString("\r\n")
	buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
}

func buildAlternativeEmailMessage(from, to, subject, textBody, htmlBody, replyTo string) string {
	var buf bytes.Buffer
	writeStandardHeaders(&buf, from, to, subject, replyTo)
	writeAlternativePart(&buf, textBody, htmlBody)
	return buf.String()
}
