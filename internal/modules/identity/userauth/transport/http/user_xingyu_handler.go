package userauthhttp

import (
	"context"
	"errors"

	"github.com/dujiao-next/internal/constants"
	userpresenter "github.com/dujiao-next/internal/modules/identity/userauth/transport/presenter"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

var (
	ErrXingyuAuthDisabled  = errors.New("xingyu auth disabled")
	ErrXingyuTicketInvalid = errors.New("xingyu ticket invalid")
	ErrXingyuTicketReplay  = errors.New("xingyu ticket replayed")
)

// UserXingyuService 星屿主商城账号互通 transport 端口。
type UserXingyuService interface {
	LoginWithXingyuTicket(ctx context.Context, ticket string) (*AuthLoginResult, error)
	IssueXingyuTicket(userID uint) (string, error)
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
	if err != nil {
		recordLoginEvent(h.recorder, c, "", 0, constants.LoginLogStatusFailed, constants.LoginLogFailReasonBadRequest, constants.LoginLogSourceXingyu)
		switch {
		case errors.Is(err, ErrXingyuAuthDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_auth_disabled", nil)
		case errors.Is(err, ErrXingyuTicketInvalid), errors.Is(err, ErrXingyuTicketReplay):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.xingyu_ticket_invalid", nil)
		case errors.Is(err, ErrUserDisabled):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.user_disabled", nil)
		case errors.Is(err, ErrUserOAuthAlreadyBound):
			ginutil.RespondError(c, response.CodeBadRequest, "error.xingyu_already_bound", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.login_failed", err)
		}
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
		case errors.Is(err, ErrUserDisabled):
			ginutil.RespondError(c, response.CodeUnauthorized, "error.user_disabled", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.login_failed", err)
		}
		return
	}
	response.Success(c, gin.H{"redirect_url": redirectURL})
}
