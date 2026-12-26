package userauthhttp

import (
	"context"
	"errors"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/i18n"
	userpresenter "github.com/dujiao-next/internal/modules/identity/userauth/transport/presenter"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

var (
	ErrXingyuAuthDisabled  = errors.New("xingyu auth disabled")
	ErrXingyuTicketInvalid = errors.New("xingyu ticket invalid")
	ErrXingyuTicketReplay  = errors.New("xingyu ticket replayed")

	ErrXingyuLinkTicketInvalid = errors.New("xingyu link ticket invalid")
)

// UserXingyuService 星屿主商城账号互通 transport 端口。
type UserXingyuService interface {
	LoginWithXingyuTicket(ctx context.Context, ticket string) (*AuthLoginResult, error)
	IssueXingyuTicket(userID uint) (string, error)
	SendXingyuLinkCode(ctx context.Context, linkTicket, locale string) error
	ConfirmXingyuLink(ctx context.Context, linkTicket, code string) (*AuthLoginResult, error)
}

type UserXingyuHandler struct {
	service  UserXingyuService
	recorder LoginRecorder
}

func NewUserXingyuHandler(service UserXingyuService, recorder LoginRecorder) *UserXingyuHandler {
	if service == nil {
		panic("user xingyu handler: service is nil")
	}
	return &UserXingyuHandler{service: service, recorder: recorder}
}

type UserXingyuTicketRequest struct {
	Ticket string `json:"ticket" binding:"required"`
}

// XingyuLoginCallback 验主商城一次性票据并登录。
func (h *UserXingyuHandler) XingyuLoginCallback(c *gin.Context) {
	var req UserXingyuTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.LoginWithXingyuTicket(c.Request.Context(), req.Ticket)
	h.respondLogin(c, result, err)
}

func (h *UserXingyuHandler) respondLogin(c *gin.Context, result *AuthLoginResult, err error) {
	if err != nil {
		recordLoginEvent(h.recorder, c, "", 0, constants.LoginLogStatusFailed, constants.LoginLogFailReasonBadRequest, constants.LoginLogSourceXingyu)
		switch {
		case errors.Is(err, ErrXingyuAuthDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_auth_disabled", nil)
		case errors.Is(err, ErrXingyuTicketInvalid), errors.Is(err, ErrXingyuTicketReplay):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.xingyu_ticket_invalid", nil)
		case errors.Is(err, ErrXingyuLinkTicketInvalid):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.xingyu_link_ticket_invalid", nil)
		case errors.Is(err, ErrVerifyCodeInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.verify_code_invalid", nil)
		case errors.Is(err, ErrVerifyCodeExpired):
			ginutil.RespondError(c, response.CodeBadRequest, "error.verify_code_expired", nil)
		case errors.Is(err, ErrVerifyCodeAttemptsExceeded):
			ginutil.RespondError(c, response.CodeBadRequest, "error.verify_code_attempts_exceeded", nil)
		case errors.Is(err, ErrUserDisabled):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.user_disabled", nil)
		case errors.Is(err, ErrUserOAuthAlreadyBound):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_already_bound", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.login_failed", err)
		}
		return
	}
	if result != nil && result.XingyuLinkRequired {
		response.Success(c, gin.H{
			"requires_totp": false,
			"link_required": true,
			"link_ticket":   result.XingyuLinkTicket,
			"link_email":    result.XingyuLinkEmail,
		})
		return
	}
	if result == nil || result.User == nil {
		ginutil.RespondError(c, response.CodeInternal, "error.login_failed", errors.New("xingyu login returned an empty result"))
		return
	}
	if result.RequiresTOTP {
		recordLoginEvent(h.recorder, c, result.User.Email, result.User.ID, constants.LoginLogStatusSuccess, constants.LoginLogPasswordOK2FAPending, constants.LoginLogSourceXingyu)
		response.Success(c, gin.H{
			"requires_totp":        true,
			"challenge_token":      result.ChallengeToken,
			"challenge_expires_at": result.ChallengeExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		})
		return
	}
	recordLoginEvent(h.recorder, c, result.User.Email, result.User.ID, constants.LoginLogStatusSuccess, "", constants.LoginLogSourceXingyu)
	response.Success(c, gin.H{
		"requires_totp": false,
		"user":          userpresenter.NewUserAuthBriefResp(result.User),
		"token":         result.Token,
		"expires_at":    result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// UserXingyuLinkCodeRequest 请求关联确认验证码。
type UserXingyuLinkCodeRequest struct {
	LinkTicket string `json:"link_ticket" binding:"required"`
}

// SendXingyuLinkCode 向待关联账号的邮箱发送确认验证码。
func (h *UserXingyuHandler) SendXingyuLinkCode(c *gin.Context) {
	var req UserXingyuLinkCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if err := h.service.SendXingyuLinkCode(c.Request.Context(), req.LinkTicket, i18n.ResolveLocale(c)); err != nil {
		switch {
		case errors.Is(err, ErrXingyuAuthDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_auth_disabled", nil)
		case errors.Is(err, ErrXingyuLinkTicketInvalid):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.xingyu_link_ticket_invalid", nil)
		case errors.Is(err, ErrVerifyCodeTooFrequent):
			ginutil.RespondError(c, response.CodeTooManyRequests, "error.verify_code_too_frequent", nil)
		case errors.Is(err, ErrEmailServiceDisabled), errors.Is(err, ErrEmailServiceNotConfigured):
			ginutil.RespondError(c, response.CodeInternal, "error.email_service_not_configured", err)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.send_verify_code_failed", err)
		}
		return
	}
	response.Success(c, gin.H{"sent": true})
}

// UserXingyuLinkConfirmRequest 用邮箱验证码确认关联。
type UserXingyuLinkConfirmRequest struct {
	LinkTicket string `json:"link_ticket" binding:"required"`
	Code       string `json:"code" binding:"required"`
}

// ConfirmXingyuLink 确认关联已有账号并登录。
func (h *UserXingyuHandler) ConfirmXingyuLink(c *gin.Context) {
	var req UserXingyuLinkConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.ConfirmXingyuLink(c.Request.Context(), req.LinkTicket, req.Code)
	h.respondLogin(c, result, err)
}

// IssueXingyuTicket 已登录用户签票跳主商城。
func (h *UserXingyuHandler) IssueXingyuTicket(c *gin.Context) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	redirectURL, err := h.service.IssueXingyuTicket(userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrXingyuAuthDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_auth_disabled", nil)
		case errors.Is(err, ErrEmailNotVerified):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_not_verified", nil)
		case errors.Is(err, ErrUserDisabled):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.user_disabled", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.login_failed", err)
		}
		return
	}
	response.Success(c, gin.H{"redirect_url": redirectURL})
}
