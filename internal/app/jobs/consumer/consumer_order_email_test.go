package consumer

import (
	"reflect"
	"testing"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
)

func orderWithDeliveryEmail(email string) *orderdomain.Order {
	return &orderdomain.Order{Items: []orderdomain.OrderItem{
		{ManualFormSubmissionJSON: jsonmap.JSON{"delivery_email": email}},
	}}
}

func TestOrderStatusEmailReceiversDeliveredDualEmail(t *testing.T) {
	got := orderStatusEmailReceivers(orderWithDeliveryEmail("recv@example.com"), constants.OrderStatusDelivered, "buyer@example.com")
	want := []string{"buyer@example.com", "recv@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderStatusEmailReceiversSameEmailDedup(t *testing.T) {
	got := orderStatusEmailReceivers(orderWithDeliveryEmail("Buyer@Example.com"), constants.OrderStatusCompleted, "buyer@example.com")
	want := []string{"buyer@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrderStatusEmailReceiversFallbackNoDeliveryEmail(t *testing.T) {
	got := orderStatusEmailReceivers(&orderdomain.Order{}, constants.OrderStatusDelivered, "buyer@example.com")
	want := []string{"buyer@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// 非法收货邮箱忽略，回退下单邮箱
	got = orderStatusEmailReceivers(orderWithDeliveryEmail("not-an-email"), constants.OrderStatusDelivered, "buyer@example.com")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("invalid delivery email: got %v want %v", got, want)
	}
}

func TestOrderStatusEmailReceiversNonDeliveryStatusSingle(t *testing.T) {
	got := orderStatusEmailReceivers(orderWithDeliveryEmail("recv@example.com"), constants.OrderStatusPaid, "buyer@example.com")
	want := []string{"buyer@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
