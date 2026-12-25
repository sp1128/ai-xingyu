package integrationtest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/constants"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	"github.com/dujiao-next/internal/modules/identity/userauth/infrastructure/notificationadapter"
	notificationapp "github.com/dujiao-next/internal/modules/notification/application"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/queue"
)

// inlineNotificationQueue 把入队的任务原样留存，由测试交给 Dispatch 处理。
type inlineNotificationQueue struct {
	payloads []queue.NotificationDispatchPayload
	err      error
}

func (q *inlineNotificationQueue) EnqueueNotificationDispatch(payload queue.NotificationDispatchPayload, _ int) error {
	if q.err != nil {
		return q.err
	}
	q.payloads = append(q.payloads, payload)
	return nil
}

type capturingTelegramSender struct {
	chatIDs  []string
	messages []string
}

func (s *capturingTelegramSender) SendMessage(_ context.Context, chatID, message string) error {
	s.chatIDs = append(s.chatIDs, chatID)
	s.messages = append(s.messages, message)
	return nil
}

func setupRegistrationNotification(t *testing.T) (*userauthapp.Service, *settingsapp.Service, *notificationapp.Service, *inlineNotificationQueue, *capturingTelegramSender) {
	t.Helper()
	svc, settings, _ := setupTelegramOAuthTestService(t)
	if _, err := settings.Update(constants.SettingKeySiteConfig, map[string]interface{}{
		"brand": map[string]interface{}{"site_name": "Shop", "site_url": "https://shop.example.com/"},
	}); err != nil {
		t.Fatalf("update site config: %v", err)
	}
	// 模拟升级前保存的配置：没有 user_registered 场景和模板。
	if _, err := settings.Update(constants.SettingKeyNotificationCenterConfig, map[string]interface{}{
		"channels": map[string]interface{}{
			"telegram": map[string]interface{}{"enabled": true, "recipients": []interface{}{"10000001"}},
		},
		"scenes":    map[string]interface{}{"order_paid_success": true},
		"templates": map[string]interface{}{},
	}); err != nil {
		t.Fatalf("update notification config: %v", err)
	}
	jobs := &inlineNotificationQueue{}
	sender := &capturingTelegramSender{}
	notifications := notificationapp.NewService(settings, nil, jobs, nil, nil, sender, nil)
	svc.SetRegistrationNotifier(notificationadapter.New(notifications, settings, "/manage"))
	return svc, settings, notifications, jobs, sender
}

func TestNewUserRegistrationSendsTelegramNotification(t *testing.T) {
	svc, settings, notifications, jobs, sender := setupRegistrationNotification(t)

	if _, _, _, err := svc.Register("buyer@example.com", "secret123", "", "", true, false); err != nil {
		t.Fatalf("register: %v", err)
	}
	google := verifiedGoogleIdentity("buyer@gmail.com", "google-notify-1", true)
	telegram := userauthapp.TelegramChannelIdentityInput{ChannelUserID: "987654", FirstName: "Demo", LastName: "User"}
	// 第二轮是老用户再次登录，不应再次通知。
	for range 2 {
		if _, err := svc.LoginVerifiedGoogle(google); err != nil {
			t.Fatalf("google login: %v", err)
		}
		if _, _, _, err := svc.ProvisionTelegramChannelIdentity(telegram); err != nil {
			t.Fatalf("telegram provision: %v", err)
		}
	}
	if len(jobs.payloads) != 3 {
		t.Fatalf("want one notification per new user, got %d", len(jobs.payloads))
	}
	for _, payload := range jobs.payloads {
		if err := notifications.Dispatch(context.Background(), payload); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
	}
	if len(sender.messages) != 3 || sender.chatIDs[0] != "10000001" {
		t.Fatalf("unexpected telegram sends: %v %v", sender.chatIDs, sender.messages)
	}

	want := [][]string{
		{"新用户注册通知", "用户：buyer <buyer@example.com>", "邮箱：buyer@example.com", "注册方式：Email", "后台链接：https://shop.example.com/manage/users/1"},
		{"用户：Google Buyer <buyer@gmail.com>", "注册方式：Google", "/manage/users/2"},
		{"用户：Demo User\n", "邮箱：-\n", "注册方式：Telegram", "/manage/users/3"},
	}
	for i, parts := range want {
		for _, part := range parts {
			if !strings.Contains(sender.messages[i], part) {
				t.Errorf("message %d missing %q:\n%s", i, part, sender.messages[i])
			}
		}
		if strings.Contains(sender.messages[i], "注册时间：\n") {
			t.Errorf("message %d has empty registration time", i)
		}
	}

	// 关闭场景后不再发送。
	if _, err := settings.Update(constants.SettingKeyNotificationCenterConfig, map[string]interface{}{
		"channels": map[string]interface{}{
			"telegram": map[string]interface{}{"enabled": true, "recipients": []interface{}{"10000001"}},
		},
		"scenes": map[string]interface{}{"user_registered": false},
	}); err != nil {
		t.Fatalf("disable scene: %v", err)
	}
	if err := notifications.Dispatch(context.Background(), jobs.payloads[0]); err != nil {
		t.Fatalf("dispatch disabled scene: %v", err)
	}
	if len(sender.messages) != 3 {
		t.Fatalf("disabled scene must not send, got %d messages", len(sender.messages))
	}
}

func TestRegistrationSucceedsWhenNotificationEnqueueFails(t *testing.T) {
	svc, _, _, jobs, _ := setupRegistrationNotification(t)
	jobs.err = errors.New("redis unavailable")

	user, token, _, err := svc.Register("buyer@example.com", "secret123", "", "", true, false)
	if err != nil || user == nil || token == "" {
		t.Fatalf("registration must not depend on notification, user=%+v token=%q err=%v", user, token, err)
	}
}
