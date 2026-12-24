package service_test

import (
	"context"
	"testing"
	"time"

	"lemon/internal/cache"
	"lemon/internal/model"
	"lemon/internal/pkg/errcode"
	. "lemon/internal/service"
)

// newLoginCodeSvc 打开 SMTP，并给邮箱验证码登录单独一套验证码存储。
func newLoginCodeSvc(repo *fakeUserRepo) (*UserService, *fakeMail) {
	mail := &fakeMail{enabled: true}
	svc, _, _, _ := newUserSvc(repo, func(d *UserDeps) {
		d.Mail = mail
		d.LoginCodes = cache.NewMemoryRegisterCodeStore(time.Now)
	})
	return svc, mail
}

func TestUserService_SendLoginCode(t *testing.T) {
	ctx := context.Background()
	meta := ClientMeta{IP: "9.9.9.9", UserAgent: "ua"}

	t.Run("邮箱存在：发 6 位验证码到规范化后的邮箱", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.seed(model.User{Username: "alice", Email: "Alice@Example.com", Password: hashPw(t, "oldpw1")})
		svc, mail := newLoginCodeSvc(repo)
		if err := svc.SendLoginCode(ctx, "  ALICE@example.com ", meta); err != nil {
			t.Fatal(err)
		}
		sent := mail.waitSent(t, 1)
		if len(sent) != 1 || sent[0].to != "alice@example.com" {
			t.Fatalf("收件人不对：%+v", sent)
		}
		if code := mail.lastCode(); len(code) != 6 {
			t.Fatalf("验证码不是 6 位：%q", code)
		}
	})

	t.Run("邮箱不存在：同样成功且不发信，避免枚举账号", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.seed(model.User{Username: "alice", Email: "a@x.com", Password: hashPw(t, "oldpw1")})
		svc, mail := newLoginCodeSvc(repo)
		if err := svc.SendLoginCode(ctx, "nobody@x.com", meta); err != nil {
			t.Fatal(err)
		}
		if err := svc.SendLoginCode(ctx, "a@x.com", meta); err != nil {
			t.Fatal(err)
		}
		mail.waitSent(t, 1)
		time.Sleep(50 * time.Millisecond)
		sent := mail.waitSent(t, 1)
		if len(sent) != 1 || sent[0].to != "a@x.com" {
			t.Fatalf("不存在的邮箱不应发信：%+v", sent)
		}
	})

	t.Run("SMTP 未配置：报错", func(t *testing.T) {
		repo := newFakeUserRepo()
		svc, _ := newLoginCodeSvc(repo)
		svc.Mail = &fakeMail{enabled: false}
		wantErrCode(t, svc.SendLoginCode(ctx, "a@x.com", meta), errcode.ErrSMTPNotConfigured.Code)
	})

	t.Run("同邮箱 60 秒冷却", func(t *testing.T) {
		repo := newFakeUserRepo()
		repo.seed(model.User{Username: "alice", Email: "a@x.com", Password: hashPw(t, "oldpw1")})
		svc, _ := newLoginCodeSvc(repo)
		if err := svc.SendLoginCode(ctx, "a@x.com", meta); err != nil {
			t.Fatal(err)
		}
		wantErrCode(t, svc.SendLoginCode(ctx, "a@x.com", meta), errcode.ErrTooManyReqs.Code)
	})
}

func TestUserService_LoginByEmailCode(t *testing.T) {
	ctx := context.Background()
	meta := ClientMeta{IP: "9.9.9.9", UserAgent: "ua"}

	seedAndCode := func(t *testing.T, status string) (*UserService, *fakeUserRepo, string) {
		t.Helper()
		repo := newFakeUserRepo()
		repo.seed(model.User{Username: "alice", Email: "a@x.com", Password: hashPw(t, "oldpw1"), Role: model.RoleAdmin, Status: status})
		svc, mail := newLoginCodeSvc(repo)
		if err := svc.SendLoginCode(ctx, "a@x.com", meta); err != nil {
			t.Fatal(err)
		}
		mail.waitSent(t, 1)
		return svc, repo, mail.lastCode()
	}

	t.Run("验证码正确：返回 token 与角色，写 email_code/ok 记录", func(t *testing.T) {
		svc, repo, code := seedAndCode(t, model.UserStatusActive)
		view, err := svc.LoginByEmailCode(ctx, "a@x.com", code, meta)
		if err != nil {
			t.Fatal(err)
		}
		if view.Token == "" || view.Role != model.RoleAdmin || view.ExpireAt == 0 {
			t.Fatalf("返回体不对：%+v", view)
		}
		last := repo.logs[len(repo.logs)-1]
		if last.Kind != model.LoginKindEmailCode || last.Result != model.LoginResultOK {
			t.Fatalf("登录记录不对：%+v", last)
		}
	})

	t.Run("验证码错误：ErrCodeInvalid 并记 badcode", func(t *testing.T) {
		svc, repo, _ := seedAndCode(t, model.UserStatusActive)
		_, err := svc.LoginByEmailCode(ctx, "a@x.com", "000000", meta)
		wantErrCode(t, err, errcode.ErrCodeInvalid.Code)
		last := repo.logs[len(repo.logs)-1]
		if last.Kind != model.LoginKindEmailCode || last.Result != model.LoginResultBadCode {
			t.Fatalf("登录记录不对：%+v", last)
		}
	})

	t.Run("验证码一次性：用过即作废", func(t *testing.T) {
		svc, _, code := seedAndCode(t, model.UserStatusActive)
		if _, err := svc.LoginByEmailCode(ctx, "a@x.com", code, meta); err != nil {
			t.Fatal(err)
		}
		_, err := svc.LoginByEmailCode(ctx, "a@x.com", code, meta)
		wantErrCode(t, err, errcode.ErrCodeInvalid.Code)
	})

	t.Run("邮箱未注册：与码错同样返回 ErrCodeInvalid", func(t *testing.T) {
		repo := newFakeUserRepo()
		svc, _ := newLoginCodeSvc(repo)
		_, err := svc.LoginByEmailCode(ctx, "nobody@x.com", "123456", meta)
		wantErrCode(t, err, errcode.ErrCodeInvalid.Code)
	})

	t.Run("账号停用：码对了也拦下", func(t *testing.T) {
		svc, repo, code := seedAndCode(t, model.UserStatusDisabled)
		_, err := svc.LoginByEmailCode(ctx, "a@x.com", code, meta)
		wantErrCode(t, err, errcode.ErrAccountDisabled.Code)
		last := repo.logs[len(repo.logs)-1]
		if last.Result != model.LoginResultBlocked {
			t.Fatalf("应记 blocked：%+v", last)
		}
	})
}
