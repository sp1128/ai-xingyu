package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	"github.com/dujiao-next/internal/telegramidentity"

	"github.com/golang-jwt/jwt/v5"
)

// 星屿主商城账号互通：一次性跳转票据（JWT HS256 共享密钥）。
// 主商城已登录用户点「星屿AI」→ 主商城签 60 秒票据跳本站
// /auth/xingyu/callback?ticket=... → 前端 POST 到后端验票 →
// 按 provider=xingyu 绑定 / 邮箱关联 / 自动建号 → completeExternalLogin。
// 反向：本站已登录用户调签票接口，拿 redirect_url 跳主商城回调。
// 共享密钥只存服务器 config.yml（xingyu_auth.secret），不进仓库。

var (
	ErrXingyuAuthDisabled  = errors.New("xingyu auth disabled")
	ErrXingyuTicketInvalid = errors.New("xingyu ticket invalid")
	ErrXingyuTicketReplay  = errors.New("xingyu ticket replayed")
	// ErrXingyuLinkTicketInvalid 关联确认票据无效、过期，或账号状态已变化。
	ErrXingyuLinkTicketInvalid = errors.New("xingyu link ticket invalid")
)

const (
	xingyuTicketTTL = 60 * time.Second
	// xingyuTicketLeeway 是接受对方票据剩余有效期时允许的时钟偏差。
	xingyuTicketLeeway = 30 * time.Second
	// XingyuLinkTicketTTL 首次关联已有账号时，等待用户填写邮箱验证码的有效期。
	XingyuLinkTicketTTL      = 10 * time.Minute
	xingyuLinkTicketAudience = "xingyu_link"
)

type xingyuTicketClaims struct {
	Email string `json:"email"`
	UID   uint   `json:"uid"`
	Nonce string `json:"nonce"`
	jwt.RegisteredClaims
}

func xingyuConfig(cfg *config.Config) config.XingyuAuthConfig {
	if cfg == nil {
		return config.XingyuAuthConfig{}
	}
	c := cfg.XingyuAuth
	if strings.TrimSpace(c.Issuer) == "" {
		c.Issuer = "ai.xingyu350.com"
	}
	if strings.TrimSpace(c.PeerIssuer) == "" {
		c.PeerIssuer = "xingyu350.com"
	}
	if strings.TrimSpace(c.Audience) == "" {
		c.Audience = "ai.xingyu350.com"
	}
	if strings.TrimSpace(c.PeerAudience) == "" {
		c.PeerAudience = "xingyu350.com"
	}
	return c
}

func (s *Service) xingyuEnabled() (config.XingyuAuthConfig, bool) {
	if s == nil {
		return config.XingyuAuthConfig{}, false
	}
	c := xingyuConfig(s.cfg)
	return c, c.Enabled && strings.TrimSpace(c.Secret) != ""
}

// XingyuPublicConfig 供公开配置透传登录页按钮（不含密钥）。
func (s *Service) XingyuPublicConfig() map[string]interface{} {
	c, ok := s.xingyuEnabled()
	loginURL := strings.TrimSpace(c.PeerLoginURL)
	return map[string]interface{}{
		"enabled":      ok && loginURL != "",
		"login_url":    loginURL,
		"peer_enabled": ok && strings.TrimSpace(c.PeerCallbackURL) != "",
	}
}

// signXingyuTicket 只能为邮箱已验证的用户签票：主商城凭 email_verified 按邮箱匹配账号，
// 已绑定时凭 main_uid 直接定位，不再看邮箱。
func signXingyuTicket(c config.XingyuAuthConfig, email string, uid, mainUID uint, now time.Time) (string, error) {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", err
	}
	nonce := hex.EncodeToString(nonceBytes)
	// aud 用字符串（与主商城票据口径一致），不用 jwt 库默认的数组格式。
	claims := jwt.MapClaims{
		"email": email,
		"uid":   uid,
		"nonce": nonce,
		"iss":   c.Issuer,
		"aud":   c.PeerAudience,
		"sub":   strconv.FormatUint(uint64(uid), 10),
		"jti":   nonce,
		"iat":   now.Unix(),
		"exp":   now.Add(xingyuTicketTTL).Unix(),

		"email_verified": true,
	}
	if mainUID > 0 {
		claims["main_uid"] = mainUID
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(c.Secret))
}

func parseXingyuTicket(c config.XingyuAuthConfig, ticket string) (*xingyuTicketClaims, error) {
	claims := &xingyuTicketClaims{}
	token, err := jwt.ParseWithClaims(strings.TrimSpace(ticket), claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrXingyuTicketInvalid
		}
		return []byte(c.Secret), nil
	},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(c.PeerIssuer),
		jwt.WithAudience(c.Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrXingyuTicketInvalid, err)
	}
	if !token.Valid {
		return nil, ErrXingyuTicketInvalid
	}
	// nonce 只占用 2 倍票据时长，剩余有效期更长的票据会在占用过期后变得可重放。
	if time.Until(claims.ExpiresAt.Time) > xingyuTicketTTL+xingyuTicketLeeway {
		return nil, fmt.Errorf("%w: remaining lifetime too long", ErrXingyuTicketInvalid)
	}
	if strings.TrimSpace(claims.Nonce) == "" {
		claims.Nonce = strings.TrimSpace(claims.ID)
	}
	if claims.UID == 0 {
		if subUID, parseErr := strconv.ParseUint(strings.TrimSpace(claims.Subject), 10, 64); parseErr == nil {
			claims.UID = uint(subUID)
		}
	}
	email, err := normalizeEmail(claims.Email)
	if err != nil || claims.UID == 0 || strings.TrimSpace(claims.Nonce) == "" {
		return nil, fmt.Errorf("%w: email, uid or nonce missing", ErrXingyuTicketInvalid)
	}
	claims.Email = email
	return claims, nil
}

// LoginWithXingyuTicket 验主商城票据并完成登录（2FA 挑战由 completeExternalLogin 保留）。
func (s *Service) LoginWithXingyuTicket(ctx context.Context, ticket string) (*UserLoginResult, error) {
	c, ok := s.xingyuEnabled()
	if !ok || s.userOAuthIdentityRepo == nil || s.authUnitOfWork == nil {
		return nil, ErrXingyuAuthDisabled
	}
	if ctx == nil {
		ctx = context.Background()
	}
	claims, err := parseXingyuTicket(c, ticket)
	if err != nil {
		// 前端只显示统一提示，具体原因留在日志里排查（不含票据内容）。
		logger.Warnw("xingyu_ticket_rejected", "reason", err)
		return nil, err
	}
	// 防重放：nonce 单次使用。Redis 不可用时拒绝（fail closed），
	// 不能退化成可重放票据。
	if !cache.Enabled() {
		logger.Warnw("xingyu_ticket_rejected", "reason", "redis unavailable")
		return nil, ErrXingyuTicketInvalid
	}
	fresh, err := cache.SetNX(ctx, "xingyu_ticket_nonce:"+claims.Nonce, "1", 2*xingyuTicketTTL)
	if err != nil {
		return nil, err
	}
	if !fresh {
		logger.Warnw("xingyu_ticket_rejected", "reason", ErrXingyuTicketReplay)
		return nil, ErrXingyuTicketReplay
	}

	return s.LoginVerifiedXingyu(ctx, claims.UID, claims.Email)
}

// LoginVerifiedXingyu 用已验票的主商城身份登录：已绑定直接登录；邮箱未占用则建号；
// 邮箱已有账号时不自动关联，返回关联票据等用户用邮箱验证码确认。
func (s *Service) LoginVerifiedXingyu(ctx context.Context, peerUID uint, email string) (*UserLoginResult, error) {
	providerUserID := strconv.FormatUint(uint64(peerUID), 10)
	var resolved, pending *userdomain.User
	created := false
	err := s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
		identity, err := tx.GetIdentityByProviderUserID(constants.UserOAuthProviderXingyu, providerUserID)
		if err != nil {
			return err
		}
		if identity != nil {
			resolved, err = activeTransactionUser(tx, identity.UserID)
			return err
		}
		user, err := tx.GetUserByEmail(email)
		if err != nil {
			return err
		}
		if user != nil {
			if err := ensureXingyuLinkable(tx, user, providerUserID); err != nil {
				return err
			}
			pending = user
			return nil
		}
		// 自动建号（无密码，需走找回/设置密码）。
		passwordHash, err := generateGooglePlaceholderPassword()
		if err != nil {
			return err
		}
		now := time.Now()
		user = &userdomain.User{
			Email:                 email,
			PasswordHash:          passwordHash,
			PasswordSetupRequired: true,
			DisplayName:           resolveNicknameFromEmail(email),
			Status:                constants.UserStatusActive,
			EmailVerifiedAt:       &now,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err = tx.CreateUser(user); err != nil {
			return err
		}
		created = true
		resolved = user
		return createXingyuIdentity(tx, user, providerUserID, now)
	})
	if err != nil {
		return nil, err
	}
	if pending != nil {
		// 主商城不记录邮箱是否验证过，同邮箱不代表同一个人，必须由邮箱主人确认。
		return s.xingyuLinkRequiredResult(pending, peerUID)
	}
	if created {
		s.notifyUserRegistered(resolved, "Xingyu")
		if s.memberLevelSvc != nil {
			_ = s.memberLevelSvc.AssignDefaultLevel(resolved.ID)
			if refreshed, refreshErr := s.userRepo.GetByID(resolved.ID); refreshErr == nil && refreshed != nil {
				resolved = refreshed
			}
		}
	}
	return s.completeExternalLogin(resolved, constants.LoginLogSourceXingyu)
}

func ensureXingyuLinkable(tx AuthTransaction, user *userdomain.User, providerUserID string) error {
	if strings.ToLower(strings.TrimSpace(user.Status)) != constants.UserStatusActive {
		return ErrUserDisabled
	}
	current, err := tx.GetIdentityByUserProvider(user.ID, constants.UserOAuthProviderXingyu)
	if err != nil {
		return err
	}
	if current != nil && current.ProviderUserID != providerUserID {
		return ErrUserOAuthAlreadyBound
	}
	return nil
}

func createXingyuIdentity(tx AuthTransaction, user *userdomain.User, providerUserID string, now time.Time) error {
	return tx.CreateIdentity(&externalidentitydomain.Identity{
		UserID:         user.ID,
		Provider:       constants.UserOAuthProviderXingyu,
		ProviderUserID: providerUserID,
		Username:       user.Email,
		AuthAt:         &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
}

type xingyuLinkClaims struct {
	UserID  uint   `json:"user_id"`
	PeerUID uint   `json:"peer_uid"`
	Email   string `json:"email"`
	jwt.RegisteredClaims
}

// xingyuLinkKey 由 JWT 密钥派生独立密钥，关联票据不可能被当作访问令牌使用。
func (s *Service) xingyuLinkKey() []byte {
	sum := sha256.Sum256([]byte("dujiao-xingyu-link:" + s.cfg.UserJWT.SecretKey))
	return sum[:]
}

func (s *Service) xingyuLinkRequiredResult(user *userdomain.User, peerUID uint) (*UserLoginResult, error) {
	now := time.Now()
	ticket, err := jwt.NewWithClaims(jwt.SigningMethodHS256, xingyuLinkClaims{
		UserID: user.ID, PeerUID: peerUID, Email: user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{xingyuLinkTicketAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(XingyuLinkTicketTTL)),
		},
	}).SignedString(s.xingyuLinkKey())
	if err != nil {
		return nil, err
	}
	return &UserLoginResult{XingyuLinkRequired: true, XingyuLinkTicket: ticket, XingyuLinkEmail: user.Email}, nil
}

func (s *Service) parseXingyuLinkTicket(ticket string) (*xingyuLinkClaims, error) {
	if _, ok := s.xingyuEnabled(); !ok {
		return nil, ErrXingyuAuthDisabled
	}
	claims := &xingyuLinkClaims{}
	token, err := jwt.ParseWithClaims(strings.TrimSpace(ticket), claims, func(*jwt.Token) (interface{}, error) {
		return s.xingyuLinkKey(), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(xingyuLinkTicketAudience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid || claims.UserID == 0 || claims.PeerUID == 0 {
		return nil, ErrXingyuLinkTicketInvalid
	}
	return claims, nil
}

// SendXingyuLinkCode 向待关联账号的邮箱发确认验证码；收件人只取自票据，不接受外部传入。
func (s *Service) SendXingyuLinkCode(ctx context.Context, linkTicket, locale string) error {
	claims, err := s.parseXingyuLinkTicket(linkTicket)
	if err != nil {
		return err
	}
	if s.emailService == nil {
		return ErrEmailServiceNotConfigured
	}
	return s.sendVerifyCode(ctx, claims.Email, constants.VerifyPurposeXingyuLink, locale)
}

// ConfirmXingyuLink 校验邮箱验证码后把主商城账号关联到已有账号，并完成登录（2FA 仍保留）。
func (s *Service) ConfirmXingyuLink(ctx context.Context, linkTicket, code string) (*UserLoginResult, error) {
	claims, err := s.parseXingyuLinkTicket(linkTicket)
	if err != nil {
		return nil, err
	}
	if _, err := s.verifyCode(claims.Email, constants.VerifyPurposeXingyuLink, code); err != nil {
		return nil, err
	}
	providerUserID := strconv.FormatUint(uint64(claims.PeerUID), 10)
	var resolved *userdomain.User
	err = s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
		user, err := activeTransactionUser(tx, claims.UserID)
		if err != nil {
			return err
		}
		// 等待确认期间换过邮箱，验证码就不再能证明账号归属。
		if !strings.EqualFold(user.Email, claims.Email) {
			return ErrXingyuLinkTicketInvalid
		}
		bound, err := tx.GetIdentityByProviderUserID(constants.UserOAuthProviderXingyu, providerUserID)
		if err != nil {
			return err
		}
		if bound != nil && bound.UserID != user.ID {
			return ErrUserOAuthAlreadyBound
		}
		if err := ensureXingyuLinkable(tx, user, providerUserID); err != nil {
			return err
		}
		now := time.Now()
		if user.EmailVerifiedAt == nil {
			user.EmailVerifiedAt = &now
			user.UpdatedAt = now
			if err := tx.UpdateUser(user); err != nil {
				return err
			}
		}
		if bound == nil {
			if err := createXingyuIdentity(tx, user, providerUserID, now); err != nil {
				return err
			}
		}
		resolved = user
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.completeExternalLogin(resolved, constants.LoginLogSourceXingyu)
}

// IssueXingyuTicket 为本站已登录用户签票，返回跳主商城回调的完整 URL。
func (s *Service) IssueXingyuTicket(userID uint) (string, error) {
	c, ok := s.xingyuEnabled()
	if !ok || strings.TrimSpace(c.PeerCallbackURL) == "" {
		return "", ErrXingyuAuthDisabled
	}
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrNotFound
	}
	if strings.ToLower(strings.TrimSpace(user.Status)) != constants.UserStatusActive {
		return "", ErrUserDisabled
	}
	if user.EmailVerifiedAt == nil || telegramidentity.IsPlaceholderEmail(user.Email) {
		return "", ErrEmailNotVerified
	}
	// 关闭邮箱验证后注册的账号也会带 EmailVerifiedAt，此时该字段不可信，一律不签票。
	verificationEnabled, err := s.settingService.GetEmailVerificationEnabled(true)
	if err != nil {
		return "", err
	}
	if !verificationEnabled {
		return "", ErrEmailNotVerified
	}
	var mainUID uint
	identity, err := s.userOAuthIdentityRepo.GetByUserProvider(user.ID, constants.UserOAuthProviderXingyu)
	if err != nil {
		return "", err
	}
	if identity != nil {
		parsed, parseErr := strconv.ParseUint(identity.ProviderUserID, 10, 64)
		if parseErr != nil {
			return "", parseErr
		}
		mainUID = uint(parsed)
	}
	ticket, err := signXingyuTicket(c, user.Email, user.ID, mainUID, time.Now())
	if err != nil {
		return "", err
	}
	sep := "?"
	if strings.Contains(c.PeerCallbackURL, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%sticket=%s", strings.TrimSpace(c.PeerCallbackURL), sep, url.QueryEscape(ticket)), nil
}
