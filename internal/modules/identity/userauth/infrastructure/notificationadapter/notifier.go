package notificationadapter

import (
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/constants"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/telegramidentity"
)

// SiteBrandReader 读取站点网址，用于拼后台用户详情链接。
type SiteBrandReader interface {
	GetSiteBrand() (settingsapp.SiteBrand, error)
}

// Notifier 把新用户注册事件投递到通知中心。
type Notifier struct {
	enqueuer  notificationcontract.NotificationEnqueuer
	brand     SiteBrandReader
	adminPath string
}

var _ userauthapp.RegistrationNotifier = (*Notifier)(nil)

// New 创建注册通知适配器；adminPath 为空时使用默认后台路径 /admin。
func New(enqueuer notificationcontract.NotificationEnqueuer, brand SiteBrandReader, adminPath string) *Notifier {
	return &Notifier{enqueuer: enqueuer, brand: brand, adminPath: adminPath}
}

// NotifyUserRegistered 投递一条新用户注册通知。
func (n *Notifier) NotifyUserRegistered(user *userdomain.User, method string) error {
	email := strings.TrimSpace(user.Email)
	// Telegram 建号使用系统生成的占位邮箱，不是用户的真实联系方式。
	if email == "" || telegramidentity.IsPlaceholderEmail(email) {
		email = "-"
	}
	label := strings.TrimSpace(user.DisplayName)
	switch {
	case label == "" && email == "-":
		label = fmt.Sprintf("user#%d", user.ID)
	case label == "":
		label = email
	case email != "-":
		label += " <" + email + ">"
	}

	return n.enqueuer.Enqueue(notificationcontract.EnqueueInput{
		EventType: constants.NotificationEventUserRegistered,
		BizType:   constants.NotificationBizTypeUser,
		BizID:     user.ID,
		Data: jsonmap.JSON{
			"user_id":         fmt.Sprintf("%d", user.ID),
			"customer_email":  email,
			"customer_label":  label,
			"register_method": method,
			"registered_at":   user.CreatedAt.Format("2006-01-02 15:04:05 MST"),
			"admin_user_url":  n.adminURL(fmt.Sprintf("/users/%d", user.ID)),
		},
	})
}

// adminURL 站点网址未配置或读取失败时退化为相对路径，不阻断通知。
func (n *Notifier) adminURL(pagePath string) string {
	adminPath := "/admin"
	if trimmed := strings.Trim(strings.TrimSpace(n.adminPath), "/"); trimmed != "" {
		adminPath = "/" + trimmed
	}
	siteURL := ""
	if n.brand != nil {
		if brand, err := n.brand.GetSiteBrand(); err == nil {
			siteURL = strings.TrimRight(strings.TrimSpace(brand.SiteURL), "/")
		}
	}
	return siteURL + adminPath + pagePath
}
