package settingsmessaging

import (
	"testing"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestNotificationCenterUserRegisteredSceneRoundTrip(t *testing.T) {
	disabled := false
	title := "注册啦"
	next, err := ApplyNotificationCenterSettingPatch(NotificationCenterDefaultSetting(), NotificationCenterSettingPatch{
		Scenes: &NotificationScenePatch{UserRegistered: &disabled},
		Templates: &NotificationTemplatesPatch{UserRegistered: &NotificationSceneTemplatePatch{
			ZHCN: &NotificationLocalizedTemplatePatch{Title: &title},
		}},
	})
	if err != nil {
		t.Fatalf("apply patch: %v", err)
	}
	stored := DecodeNotificationCenterSetting(jsonmap.JSON(NotificationCenterSettingToMap(next)), NotificationCenterDefaultSetting())
	if stored.Scenes.UserRegistered {
		t.Fatal("user_registered switch was not persisted")
	}
	if !stored.Scenes.ManualFulfillmentPending {
		t.Fatal("other scenes must stay unchanged")
	}
	if got := stored.Templates.UserRegistered.ZHCN; got.Title != title || got.Body == "" {
		t.Fatalf("unexpected template: %+v", got)
	}
}
