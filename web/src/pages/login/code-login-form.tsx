import { useEffect, useState, type FormEvent } from "react";
import { ArrowRight, LoaderCircle, Mail, ShieldCheck } from "lucide-react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";

import { loginByEmailCode, sendLoginCode, type LoginResponse } from "@/api/auth";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  CODE_COOLDOWN_SECONDS,
  codeButtonState,
  mapAuthError,
  nextCountdown,
  validateEmail,
} from "@/utils/auth/register-rules";
import { ApiError } from "@/utils/requests/request";

import { AUTH_ICON, AUTH_INPUT, AUTH_SUBMIT } from "./auth-panel";

/**
 * 邮箱验证码登录（免密码）：邮箱收验证码 → 输码登录，成功返回与密码登录同构的 token。
 * 邮箱是否存在不体现在响应里（后端防枚举）。结构对齐 ForgotForm 的发码倒计时。
 */
export function CodeLoginForm({ onSuccess }: { onSuccess: (view: LoginResponse) => void }) {
  const { t } = useTranslation("auth");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sending, setSending] = useState(false);
  const [loading, setLoading] = useState(false);
  const [remaining, setRemaining] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    if (remaining <= 0) return;
    const timer = window.setTimeout(() => setRemaining((value) => nextCountdown(value)), 1000);
    return () => window.clearTimeout(timer);
  }, [remaining]);

  const applyError = (caught: unknown, fallback: string) => {
    if (!(caught instanceof ApiError)) {
      setError(fallback);
      return;
    }
    const hint = mapAuthError(caught.code, caught.message);
    setError(hint?.message || caught.message || fallback);
  };

  const sendCode = async () => {
    const bad = validateEmail(email);
    if (bad) {
      setError(bad);
      return;
    }
    setSending(true);
    setError("");
    try {
      await sendLoginCode({ email: email.trim() });
      setRemaining(CODE_COOLDOWN_SECONDS);
      toast.success(t("register.codeSent"));
    } catch (caught) {
      applyError(caught, t("codeLogin.sendFailed"));
    } finally {
      setSending(false);
    }
  };

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (loading) return;
    setLoading(true);
    setError("");
    try {
      const view = await loginByEmailCode({ email: email.trim(), code: code.trim() });
      onSuccess(view);
    } catch (caught) {
      applyError(caught, t("codeLogin.loginFailed"));
    } finally {
      setLoading(false);
    }
  };

  const codeButton = codeButtonState({
    remaining,
    sending,
    emailValid: validateEmail(email) === null,
  });

  return (
    <form className="mt-4 space-y-3" onSubmit={submit}>
      <div className="relative">
        <Label htmlFor="code-login-email" className="sr-only">
          {t("codeLogin.email")}
        </Label>
        <Mail className={AUTH_ICON} />
        <Input
          id="code-login-email"
          name="email"
          type="email"
          autoComplete="email"
          required
          maxLength={128}
          placeholder={t("codeLogin.emailPlaceholder")}
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          disabled={loading}
          className={AUTH_INPUT}
        />
      </div>

      <div className="relative">
        <Label htmlFor="code-login-code" className="sr-only">
          {t("codeLogin.code")}
        </Label>
        <ShieldCheck className={AUTH_ICON} />
        <Input
          id="code-login-code"
          name="code"
          inputMode="numeric"
          pattern="[0-9]{6}"
          required
          minLength={6}
          maxLength={6}
          placeholder={t("codeLogin.codePlaceholder")}
          value={code}
          onChange={(event) => setCode(event.target.value)}
          disabled={loading}
          className={AUTH_INPUT}
        />
        <button
          type="button"
          onClick={() => void sendCode()}
          disabled={codeButton.disabled || loading}
          className="text-on-stage-muted hover:text-on-stage absolute top-1/2 right-3 -translate-y-1/2 text-xs disabled:opacity-60"
        >
          {codeButton.label}
        </button>
      </div>

      {error && (
        <p role="alert" className="text-destructive text-center text-sm">
          {error}
        </p>
      )}

      <Button type="submit" size="lg" disabled={loading} className={AUTH_SUBMIT}>
        {loading ? (
          <>
            <LoaderCircle className="size-4 animate-spin" /> {t("login.submitting")}
          </>
        ) : (
          <>
            {t("login.submit")} <ArrowRight className="size-4" />
          </>
        )}
      </Button>
    </form>
  );
}
