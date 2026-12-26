package application

import (
	"context"
	"crypto/rand"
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
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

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
)

const xingyuTicketTTL = 60 * time.Second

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

func signXingyuTicket(c config.XingyuAuthConfig, email string, uid uint, now time.Time) (string, error) {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", err
	}
	nonce := hex.EncodeToString(nonceBytes)
	claims := xingyuTicketClaims{
		Email: email,
		UID:   uid,
		Nonce: nonce,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    c.Issuer,
			Audience:  jwt.ClaimStrings{c.PeerAudience},
			Subject:   strconv.FormatUint(uint64(uid), 10),
			ID:        nonce,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(xingyuTicketTTL)),
		},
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
	if err != nil || !token.Valid {
		return nil, ErrXingyuTicketInvalid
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
		return nil, ErrXingyuTicketInvalid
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
		return nil, err
	}
	// 防重放：nonce 单次使用。Redis 不可用时拒绝（fail closed），
	// 不能退化成可重放票据。
	if !cache.Enabled() {
		return nil, ErrXingyuTicketInvalid
	}
	fresh, err := cache.SetNX(ctx, "xingyu_ticket_nonce:"+claims.Nonce, "1", 2*xingyuTicketTTL)
	if err != nil {
		return nil, err
	}
	if !fresh {
		return nil, ErrXingyuTicketReplay
	}

	providerUserID := strconv.FormatUint(uint64(claims.UID), 10)
	var resolved *userdomain.User
	created := false
	err = s.authUnitOfWork.WithinTransaction(ctx, func(tx AuthTransaction) error {
		identity, err := tx.GetIdentityByProviderUserID(constants.UserOAuthProviderXingyu, providerUserID)
		if err != nil {
			return err
		}
		if identity != nil {
			user, err := activeTransactionUser(tx, identity.UserID)
			if err != nil {
				return err
			}
			resolved = user
			return nil
		}
		user, err := tx.GetUserByEmail(claims.Email)
		if err != nil {
			return err
		}
		if user != nil {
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
			if user.EmailVerifiedAt == nil {
				now := time.Now()
				user.EmailVerifiedAt = &now
				user.UpdatedAt = now
				if err = tx.UpdateUser(user); err != nil {
					return err
				}
			}
		} else {
			// 主商城账号邮箱已经过验证，自动建号（无密码，需走找回/设置密码）。
			passwordHash, err := generateGooglePlaceholderPassword()
			if err != nil {
				return err
			}
			now := time.Now()
			user = &userdomain.User{
				Email:                 claims.Email,
				PasswordHash:          passwordHash,
				PasswordSetupRequired: true,
				DisplayName:           resolveNicknameFromEmail(claims.Email),
				Status:                constants.UserStatusActive,
				EmailVerifiedAt:       &now,
				CreatedAt:             now,
				UpdatedAt:             now,
			}
			if err = tx.CreateUser(user); err != nil {
				return err
			}
			created = true
		}
		now := time.Now()
		if err = tx.CreateIdentity(&externalidentitydomain.Identity{
			UserID:         user.ID,
			Provider:       constants.UserOAuthProviderXingyu,
			ProviderUserID: providerUserID,
			Username:       claims.Email,
			AuthAt:         &now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return err
		}
		resolved = user
		return nil
	})
	if err != nil {
		return nil, err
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
	ticket, err := signXingyuTicket(c, user.Email, user.ID, time.Now())
	if err != nil {
		return "", err
	}
	sep := "?"
	if strings.Contains(c.PeerCallbackURL, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%sticket=%s", strings.TrimSpace(c.PeerCallbackURL), sep, url.QueryEscape(ticket)), nil
}
