package integrationtest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	emailverificationstore "github.com/dujiao-next/internal/modules/identity/emailverification/infrastructure/gormstore"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	externalidentitystore "github.com/dujiao-next/internal/modules/identity/externalidentity/infrastructure/gormstore"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	userauthgormstore "github.com/dujiao-next/internal/modules/identity/userauth/infrastructure/gormstore"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/shared/mailbrand"

	"gorm.io/gorm"
)

type capturedCodeSender struct{ to, code, purpose string }

func (s *capturedCodeSender) SendVerifyCode(to, code, purpose, _ string, _ mailbrand.Brand) error {
	s.to, s.code, s.purpose = to, code, purpose
	return nil
}

func setupXingyuService(t *testing.T) (*userauthapp.Service, *settingsapp.Service, *gorm.DB, *capturedCodeSender) {
	t.Helper()
	_, settings, db := setupTelegramOAuthTestService(t)
	sender := &capturedCodeSender{}
	svc := userauthapp.NewService(&config.Config{
		UserJWT: config.JWTConfig{SecretKey: "user-jwt-test-secret", ExpireHours: 24},
		XingyuAuth: config.XingyuAuthConfig{
			Enabled: true, Secret: "shared-test-secret", PeerCallbackURL: "https://xingyu350.com/callback",
		},
	}, userstore.New(db), externalidentitystore.New(db), emailverificationstore.New(db), settings, sender, nil)
	svc.SetAuthUnitOfWork(userauthgormstore.New(db))
	return svc, settings, db, sender
}

func createXingyuTestUser(t *testing.T, db *gorm.DB, email string, verified bool) *userdomain.User {
	t.Helper()
	now := time.Now()
	user := &userdomain.User{Email: email, PasswordHash: "x", Status: constants.UserStatusActive, CreatedAt: now, UpdatedAt: now}
	if verified {
		user.EmailVerifiedAt = &now
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func issuedClaims(t *testing.T, svc *userauthapp.Service, userID uint) map[string]interface{} {
	t.Helper()
	raw, err := svc.IssueXingyuTicket(userID)
	if err != nil {
		t.Fatalf("issue ticket: %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.Split(u.Query().Get("ticket"), ".")[1])
	if err != nil {
		t.Fatal(err)
	}
	claims := map[string]interface{}{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	return claims
}

func TestXingyuNewAccountIsLinkedAndCarriesMainUID(t *testing.T) {
	svc, _, db, _ := setupXingyuService(t)
	res, err := svc.LoginVerifiedXingyu(context.Background(), 77, "new@example.com")
	if err != nil || res.Token == "" {
		t.Fatalf("login = %+v, %v", res, err)
	}
	claims := issuedClaims(t, svc, res.User.ID)
	if claims["email_verified"] != true || claims["main_uid"] != float64(77) {
		t.Fatalf("claims = %v", claims)
	}
	// 主商城改了邮箱后仍按 uid 登录同一个账号。
	again, err := svc.LoginVerifiedXingyu(context.Background(), 77, "changed@example.com")
	if err != nil || again.User.ID != res.User.ID {
		t.Fatalf("relogin = %+v, %v", again, err)
	}
	var users int64
	db.Model(&userdomain.User{}).Count(&users)
	if users != 1 {
		t.Fatalf("users = %d", users)
	}
}

func TestXingyuExistingAccountRequiresEmailConfirmation(t *testing.T) {
	svc, _, db, sender := setupXingyuService(t)
	owner := createXingyuTestUser(t, db, "owner@example.com", true)
	ctx := context.Background()

	res, err := svc.LoginVerifiedXingyu(ctx, 5, owner.Email)
	if err != nil {
		t.Fatal(err)
	}
	if !res.XingyuLinkRequired || res.Token != "" || res.User != nil {
		t.Fatalf("existing account logged in without confirmation: %+v", res)
	}
	var identities int64
	db.Model(&externalidentitydomain.Identity{}).Count(&identities)
	if identities != 0 {
		t.Fatal("identity created before confirmation")
	}
	if _, ok := issuedClaims(t, svc, owner.ID)["main_uid"]; ok {
		t.Fatal("unlinked account must not carry main_uid")
	}

	if err := svc.SendXingyuLinkCode(ctx, res.XingyuLinkTicket, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	if sender.to != owner.Email || sender.purpose != constants.VerifyPurposeXingyuLink {
		t.Fatalf("code sent to %q for %q", sender.to, sender.purpose)
	}
	if _, err := svc.ConfirmXingyuLink(ctx, res.XingyuLinkTicket, "wrong"); !errors.Is(err, userauthapp.ErrVerifyCodeInvalid) {
		t.Fatalf("wrong code error = %v", err)
	}
	done, err := svc.ConfirmXingyuLink(ctx, res.XingyuLinkTicket, sender.code)
	if err != nil || done.User.ID != owner.ID || done.Token == "" {
		t.Fatalf("confirm = %+v, %v", done, err)
	}
	if _, err := svc.ConfirmXingyuLink(ctx, res.XingyuLinkTicket, sender.code); err == nil {
		t.Fatal("code accepted twice")
	}
	direct, err := svc.LoginVerifiedXingyu(ctx, 5, owner.Email)
	if err != nil || direct.Token == "" {
		t.Fatalf("linked login = %+v, %v", direct, err)
	}
	if _, err := svc.LoginVerifiedXingyu(ctx, 6, owner.Email); !errors.Is(err, userauthapp.ErrUserOAuthAlreadyBound) {
		t.Fatalf("second peer error = %v", err)
	}
}

func TestXingyuLinkRejectsForgedTicketAndChangedEmail(t *testing.T) {
	svc, _, db, _ := setupXingyuService(t)
	owner := createXingyuTestUser(t, db, "owner@example.com", true)
	ctx := context.Background()
	res, err := svc.LoginVerifiedXingyu(ctx, 5, owner.Email)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SendXingyuLinkCode(ctx, res.XingyuLinkTicket+"x", ""); !errors.Is(err, userauthapp.ErrXingyuLinkTicketInvalid) {
		t.Fatalf("forged ticket error = %v", err)
	}
	now := time.Now()
	if err := db.Create(&emailverificationdomain.Code{
		Email: owner.Email, Purpose: constants.VerifyPurposeXingyuLink, Code: "123456",
		ExpiresAt: now.Add(time.Minute), SentAt: now, CreatedAt: now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	db.Model(owner).Update("email", "moved@example.com")
	if _, err := svc.ConfirmXingyuLink(ctx, res.XingyuLinkTicket, "123456"); !errors.Is(err, userauthapp.ErrXingyuLinkTicketInvalid) {
		t.Fatalf("changed email error = %v", err)
	}
}

func TestXingyuTicketRequiresTrustedVerifiedEmail(t *testing.T) {
	svc, settings, db, _ := setupXingyuService(t)
	unverified := createXingyuTestUser(t, db, "raw@example.com", false)
	if _, err := svc.IssueXingyuTicket(unverified.ID); !errors.Is(err, userauthapp.ErrEmailNotVerified) {
		t.Fatalf("unverified error = %v", err)
	}
	verified := createXingyuTestUser(t, db, "ok@example.com", true)
	issuedClaims(t, svc, verified.ID)
	if _, err := settings.Update(constants.SettingKeyRegistrationConfig, map[string]interface{}{
		constants.SettingFieldRegistrationEnabled:      true,
		constants.SettingFieldEmailVerificationEnabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.IssueXingyuTicket(verified.ID); !errors.Is(err, userauthapp.ErrEmailNotVerified) {
		t.Fatalf("verification disabled error = %v", err)
	}
}
