package format

import (
	"fmt"
	"sort"
	"strings"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type OrderItemCounts struct {
	Total    int
	Auto     int
	Manual   int
	Upstream int
}

func BuildOrderItemSummaries(items []orderdomain.OrderItem, locale string) (string, string, OrderItemCounts) {
	counts := OrderItemCounts{Total: len(items)}
	if len(items) == 0 {
		empty := localizedNotificationText(locale, "暂无商品明细", "暫無商品明細", "No item details")
		return empty, empty, counts
	}

	allLines := make([]string, 0, len(items))
	fulfillmentLines := make([]string, 0, len(items))
	for idx, item := range items {
		line := buildNotificationOrderItemLine(idx, item, locale)
		allLines = append(allLines, line)

		switch NormalizeFulfillmentType(item.FulfillmentType) {
		case constants.FulfillmentTypeAuto:
			counts.Auto++
		case constants.FulfillmentTypeUpstream:
			counts.Upstream++
			fulfillmentLines = append(fulfillmentLines, line)
		default:
			counts.Manual++
			fulfillmentLines = append(fulfillmentLines, line)
		}
	}

	if len(fulfillmentLines) == 0 {
		fulfillmentLines = append(fulfillmentLines, localizedNotificationText(locale, "无需人工跟进", "無需人工跟進", "No manual follow-up required"))
	}
	return strings.Join(allLines, "\n"), strings.Join(fulfillmentLines, "\n"), counts
}

func buildNotificationOrderItemLine(index int, item orderdomain.OrderItem, locale string) string {
	title := resolveNotificationLocalizedJSON(item.TitleJSON, locale, constants.LocaleZhCN)
	if title == "" {
		title = localizedNotificationText(locale, "未命名商品", "未命名商品", "Unnamed item")
	}

	skuText := buildNotificationSKUSummary(item.SKUSnapshotJSON, locale)
	fulfillmentLabel := notificationFulfillmentLabel(locale, item.FulfillmentType)
	line := fmt.Sprintf("%d. %s", index+1, title)
	if skuText != "" {
		line += " / " + skuText
	}
	line += fmt.Sprintf(" x%d", item.Quantity)
	if fulfillmentLabel != "" {
		line += " [" + fulfillmentLabel + "]"
	}
	return line
}

func buildNotificationSKUSummary(snapshot jsonmap.JSON, locale string) string {
	if len(snapshot) == 0 {
		return ""
	}
	specText := notificationInterfaceText(snapshot["spec_values"], locale, constants.LocaleZhCN)
	if specText != "" {
		return specText
	}
	code := strings.TrimSpace(fmt.Sprintf("%v", snapshot["sku_code"]))
	if code == "" || code == "<nil>" {
		return ""
	}
	return code
}

func BuildDeliverySummary(locale string, counts OrderItemCounts) string {
	return localizedNotificationText(
		locale,
		fmt.Sprintf("共%d项，自动交付%d项，人工交付%d项，上游交付%d项", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
		fmt.Sprintf("共%d項，自動交付%d項，人工交付%d項，上游交付%d項", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
		fmt.Sprintf("Total %d items, auto %d, manual %d, upstream %d", counts.Total, counts.Auto, counts.Manual, counts.Upstream),
	)
}

func notificationFulfillmentLabel(locale, fulfillmentType string) string {
	switch NormalizeFulfillmentType(fulfillmentType) {
	case constants.FulfillmentTypeAuto:
		return localizedNotificationText(locale, "自动交付", "自動交付", "Auto")
	case constants.FulfillmentTypeUpstream:
		return localizedNotificationText(locale, "上游交付", "上游交付", "Upstream")
	default:
		return localizedNotificationText(locale, "人工交付", "人工交付", "Manual")
	}
}

func NormalizeFulfillmentType(fulfillmentType string) string {
	switch strings.ToLower(strings.TrimSpace(fulfillmentType)) {
	case constants.FulfillmentTypeAuto:
		return constants.FulfillmentTypeAuto
	case constants.FulfillmentTypeUpstream:
		return constants.FulfillmentTypeUpstream
	default:
		return constants.FulfillmentTypeManual
	}
}

func notificationInterfaceText(value interface{}, locale, defaultLocale string) string {
	switch typed := value.(type) {
	case jsonmap.JSON:
		return resolveNotificationLocalizedJSON(typed, locale, defaultLocale)
	case map[string]interface{}:
		return resolveNotificationLocalizedJSON(jsonmap.JSON(typed), locale, defaultLocale)
	case nil:
		return ""
	default:
		text := strings.TrimSpace(fmt.Sprintf("%v", typed))
		if text == "<nil>" {
			return ""
		}
		return text
	}
}

func resolveNotificationLocalizedJSON(value jsonmap.JSON, locale, defaultLocale string) string {
	if len(value) == 0 {
		return ""
	}
	if text := strings.TrimSpace(fmt.Sprintf("%v", value[locale])); text != "" && text != "<nil>" {
		return text
	}
	if text := strings.TrimSpace(fmt.Sprintf("%v", value[defaultLocale])); text != "" && text != "<nil>" {
		return text
	}
	for _, item := range value {
		if text := strings.TrimSpace(fmt.Sprintf("%v", item)); text != "" && text != "<nil>" {
			return text
		}
	}
	return ""
}

func localizedNotificationText(locale, zhCN, zhTW, enUS string) string {
	switch normalizeNotificationLocale(locale) {
	case constants.LocaleZhTW:
		return zhTW
	case constants.LocaleEnUS:
		return enUS
	default:
		return zhCN
	}
}

// BuildOrderRemarkSummary 汇总订单项人工交付表单提交值（如客户另填的收货邮箱），
// 供通知模板 {{order_remark}} 使用。无提交值时返回 "-"。
// 单个字段只返回值本身（模板已有「收货邮箱：」标签）；多个字段逐行「标签: 值」。
func BuildOrderRemarkSummary(items []orderdomain.OrderItem, locale string) string {
	type entry struct{ label, value string }
	entries := make([]entry, 0)
	seen := make(map[string]struct{})
	add := func(label, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		key := label + "\x00" + value
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		entries = append(entries, entry{label: label, value: value})
	}
	for _, item := range items {
		if len(item.ManualFormSubmissionJSON) == 0 {
			continue
		}
		fields := manualFormSchemaFields(item.ManualFormSchemaSnapshotJSON)
		if len(fields) == 0 {
			// 无 schema 快照时按 key 排序兜底，避免漏掉提交值。
			keys := make([]string, 0, len(item.ManualFormSubmissionJSON))
			for k := range item.ManualFormSubmissionJSON {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				add(k, formatManualFormValue(item.ManualFormSubmissionJSON[k], locale))
			}
			continue
		}
		for _, field := range fields {
			label := resolveNotificationLocalizedJSON(field.label, locale, constants.LocaleZhCN)
			if label == "" {
				label = field.key
			}
			add(label, formatManualFormValue(item.ManualFormSubmissionJSON[field.key], locale))
		}
	}
	if len(entries) == 0 {
		return "-"
	}
	if len(entries) == 1 {
		return entries[0].value
	}
	lines := make([]string, 0, len(entries))
	for _, e := range entries {
		lines = append(lines, e.label+": "+e.value)
	}
	return strings.Join(lines, "\n")
}

type manualFormFieldSnapshot struct {
	key   string
	label jsonmap.JSON
}

func manualFormSchemaFields(schema jsonmap.JSON) []manualFormFieldSnapshot {
	raw, ok := schema["fields"].([]interface{})
	if !ok {
		return nil
	}
	fields := make([]manualFormFieldSnapshot, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key := strings.TrimSpace(fmt.Sprintf("%v", m["key"]))
		if key == "" || key == "<nil>" {
			continue
		}
		var label jsonmap.JSON
		switch typed := m["label"].(type) {
		case map[string]interface{}:
			label = jsonmap.JSON(typed)
		case jsonmap.JSON:
			label = typed
		}
		fields = append(fields, manualFormFieldSnapshot{key: key, label: label})
	}
	return fields
}

func formatManualFormValue(value interface{}, locale string) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case bool:
		if typed {
			return localizedNotificationText(locale, "是", "是", "Yes")
		}
		return localizedNotificationText(locale, "否", "否", "No")
	case []interface{}:
		parts := make([]string, 0, len(typed))
		for _, v := range typed {
			if s := formatManualFormValue(v, locale); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	case []string:
		return strings.Join(typed, ", ")
	default:
		text := strings.TrimSpace(fmt.Sprintf("%v", typed))
		if text == "<nil>" {
			return ""
		}
		return text
	}
}
