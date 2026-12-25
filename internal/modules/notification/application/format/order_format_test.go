package format

import (
	"testing"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestBuildOrderRemarkSummarySingleEmailField(t *testing.T) {
	items := []orderdomain.OrderItem{{
		ManualFormSchemaSnapshotJSON: jsonmap.JSON{"fields": []interface{}{
			map[string]interface{}{"key": "account_email", "type": "email", "label": map[string]interface{}{"zh-CN": "代充账号邮箱"}},
		}},
		ManualFormSubmissionJSON: jsonmap.JSON{"account_email": "buyer@example.com"},
	}}
	if got := BuildOrderRemarkSummary(items, "zh-CN"); got != "buyer@example.com" {
		t.Fatalf("want buyer@example.com got %q", got)
	}
}

func TestBuildOrderRemarkSummaryEmptyAndMulti(t *testing.T) {
	if got := BuildOrderRemarkSummary(nil, "zh-CN"); got != "-" {
		t.Fatalf("want - got %q", got)
	}
	items := []orderdomain.OrderItem{{
		ManualFormSchemaSnapshotJSON: jsonmap.JSON{"fields": []interface{}{
			map[string]interface{}{"key": "account_email", "label": map[string]interface{}{"zh-CN": "代充账号邮箱"}},
			map[string]interface{}{"key": "note", "label": map[string]interface{}{"zh-CN": "备注"}},
		}},
		ManualFormSubmissionJSON: jsonmap.JSON{"account_email": "a@example.com", "note": "尽快"},
	}}
	want := "代充账号邮箱: a@example.com\n备注: 尽快"
	if got := BuildOrderRemarkSummary(items, "zh-CN"); got != want {
		t.Fatalf("want %q got %q", want, got)
	}
}
