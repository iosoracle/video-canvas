package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"

	"lemon/internal/model"
	"lemon/internal/pkg/errcode"
	"lemon/internal/pkg/logger"
	"lemon/internal/repository"
)

// 邮箱验证码登录的参数与找回密码同口径：验证码 10 分钟、最多错 5 次；同邮箱 60 秒冷却、同 IP 每小时 20 次；
// 同邮箱累计猜错 10 次锁定 1 小时（换码不清零，挡「不停换码继续猜」）。
const (
	loginCodeTTL       = 10 * time.Minute
	loginCodeAttempts  = 5
	loginEmailCooldown = 60 * time.Second
	loginIPLimit       = 20
	loginIPWindow      = time.Hour
	loginFailLimit     = 10
	loginFailWindow    = time.Hour
	loginMailTimeout   = 30 * time.Second
)

// errLoginLocked 是邮箱累计猜错过多被锁定时的错误；文案不带精确时长，窗口从第一次猜错起算。
var errLoginLocked = errcode.ErrTooManyReqs.WithText("errors.auth.codeLocked", "验证码错误次数过多，请稍后再试", nil)

func loginFailKey(email string) string { return "fail:" + email }

// loginLocked 邮箱当前窗口内累计猜错是否已达上限。按邮箱计数、不看账号是否存在，锁定状态不能用来判断邮箱是否注册。
func (s *UserService) loginLocked(ctx context.Context, email string) error {
	n, err := s.LoginCodes.Count(ctx, loginFailKey(email))
	if err != nil {
		return err
	}
	if n >= loginFailLimit {
		return errLoginLocked
	}
	return nil
}

// recordLoginFail 记一次验证码猜错。计数失败只记日志：不能因此让「验证码错误」变成别的错误。
func (s *UserService) recordLoginFail(ctx context.Context, email string) {
	if _, err := s.LoginCodes.Allow(ctx, loginFailKey(email), loginFailLimit, loginFailWindow); err != nil {
		logger.Warn("邮箱登录：记录验证码错误次数失败", zap.Error(err))
	}
}

// SendLoginCode 给邮箱发登录验证码（POST /auth/login/code）。
// 响应不能用来枚举账号：邮箱存不存在都同样快速返回成功，查账号和发信都放在后台做（与找回密码一致）。
func (s *UserService) SendLoginCode(ctx context.Context, email string, meta ClientMeta) error {
	enabled, err := s.Mail.Enabled(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return errcode.ErrSMTPNotConfigured
	}
	email = normalizeEmail(email)
	if !strings.Contains(email, "@") {
		return errcode.ErrInvalidParams.WithText("errors.auth.badEmail", "邮箱格式不正确", nil)
	}
	if err := s.loginLocked(ctx, email); err != nil {
		return err
	}
	allowed, err := s.LoginCodes.Allow(ctx, "ip:"+meta.IP, loginIPLimit, loginIPWindow)
	if err != nil {
		return err
	}
	if !allowed {
		return errcode.ErrTooManyReqs
	}
	locked, err := s.LoginCodes.TryLock(ctx, "email:"+email, loginEmailCooldown)
	if err != nil {
		return err
	}
	if !locked {
		return errcode.ErrTooManyReqs.WithText("errors.auth.codeTooFrequent", "验证码发送过于频繁，请 60 秒后再试", nil)
	}
	code, err := newRegisterCode()
	if err != nil {
		return err
	}
	// 邮箱不存在也照常保存验证码，让这一步的耗时与存在时一致
	if err := s.LoginCodes.Save(ctx, email, code, loginCodeTTL); err != nil {
		return err
	}
	// 请求返回后 ctx 会被取消，后台任务要脱离它，并自己限时
	go s.sendLoginCodeMail(context.WithoutCancel(ctx), email, code)
	return nil
}

// sendLoginCodeMail 在后台查账号并发登录验证码邮件：邮箱不存在就不发；任何失败只记日志，不回传给调用方。
func (s *UserService) sendLoginCodeMail(ctx context.Context, email, code string) {
	ctx, cancel := context.WithTimeout(ctx, loginMailTimeout)
	defer cancel()
	// 日志不记邮箱明文和验证码
	if _, err := s.Repo.GetByEmail(ctx, email); err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			logger.Warn("邮箱登录：查询账号失败", zap.Error(err))
		}
		return
	}
	if err := s.Mail.SendLoginCode(ctx, email, code); err != nil {
		logger.Warn("邮箱登录：验证码邮件发送失败", zap.Error(err))
	}
}

// LoginByEmailCode 用邮箱验证码登录（POST /auth/login/email-code），成功返回与密码登录同构的 token。
// 验证码一次性；邮箱不存在与码错统一返回 ErrCodeInvalid 并同样计错，避免枚举账号。
func (s *UserService) LoginByEmailCode(ctx context.Context, email, code string, meta ClientMeta) (*model.LoginView, error) {
	email = normalizeEmail(email)
	if err := s.loginLocked(ctx, email); err != nil {
		return nil, err
	}
	u, err := s.Repo.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		// 账号不存在也照常比对并计一次错，让这条路径与「码错」的耗时、锁定行为一致
		_, _ = s.LoginCodes.Check(ctx, email, code, loginCodeAttempts)
		s.recordLoginFail(ctx, email)
		s.logLogin(ctx, 0, model.LoginKindEmailCode, model.LoginResultBadCode, meta)
		return nil, errcode.ErrCodeInvalid
	}
	if err != nil {
		return nil, err
	}
	ok, err := s.LoginCodes.Check(ctx, email, code, loginCodeAttempts)
	if err != nil {
		return nil, err
	}
	if !ok {
		s.recordLoginFail(ctx, email)
		s.logLogin(ctx, u.ID, model.LoginKindEmailCode, model.LoginResultBadCode, meta)
		return nil, errcode.ErrCodeInvalid
	}
	// 账号已停用：码对了也拦下，记 blocked（与密码登录一致）
	if u.Status == model.UserStatusDisabled {
		s.logLogin(ctx, u.ID, model.LoginKindEmailCode, model.LoginResultBlocked, meta)
		return nil, errcode.ErrAccountDisabled
	}
	view, err := s.issueToken(u)
	if err != nil {
		return nil, err
	}
	if err := s.Repo.Update(ctx, u.ID, map[string]any{"last_login_at": time.Now()}); err != nil {
		logger.Warn("更新最近登录时间失败", zap.Error(err), zap.Uint64("user_id", u.ID))
	}
	s.logLogin(ctx, u.ID, model.LoginKindEmailCode, model.LoginResultOK, meta)
	return view, nil
}
