import type React from 'react';
import { useCallback, useState } from 'react';
import { authApi, passwordApi, telegramApi, type RegisterPayload } from '../../api/services';
import { TelegramLoginButton, type TelegramLoginData } from '../../components/TelegramLoginButton';
import { useTelegramConfig } from '../../hooks/useTelegramConfig';
import type { AuthSession } from '../../types/api';

interface AuthScreenProps {
  onAuthenticated: (session: AuthSession) => void;
  onMessage: (message: string, tone: 'ok' | 'err') => void;
}

type AuthTab = 'login' | 'register';
/** 'tabs' shows login/register tab UI; 'forgot' shows the reset-password form. */
type AuthView = 'tabs' | 'forgot';

export function AuthScreen({ onAuthenticated, onMessage }: AuthScreenProps) {
  const [tab, setTab] = useState<AuthTab>('login');
  const [view, setView] = useState<AuthView>('tabs');
  const [pending, setPending] = useState(false);
  const [forgotSubmitted, setForgotSubmitted] = useState(false);

  const { botUsername } = useTelegramConfig();

  // ── Login ─────────────────────────────────────────────────────────────────
  const handleLogin = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setPending(true);
    try {
      const session = await authApi.login(
          String(form.get('email')).trim(),
          String(form.get('password')),
      );
      onAuthenticated(session);
    } catch (error) {
      onMessage(error instanceof Error ? error.message : 'Не удалось войти', 'err');
    } finally {
      setPending(false);
    }
  };

  // ── Register ──────────────────────────────────────────────────────────────
  const handleRegister = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const payload: RegisterPayload = {
      nickname: String(form.get('nickname')).trim(),
      email: String(form.get('email')).trim(),
      password: String(form.get('password')),
    };
    setPending(true);
    try {
      await authApi.register(payload);
      onMessage('Аккаунт создан. Теперь войдите.', 'ok');
      setTab('login');
    } catch (error) {
      onMessage(
          error instanceof Error ? error.message : 'Не удалось зарегистрироваться',
          'err',
      );
    } finally {
      setPending(false);
    }
  };

  // ── Forgot password ───────────────────────────────────────────────────────
  const handleForgotPassword = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const email = String(form.get('email')).trim();
    setPending(true);
    try {
      await passwordApi.reset(email);
    } catch {
      // Server always returns 200 — errors here are network issues.
    } finally {
      setPending(false);
      setForgotSubmitted(true);
    }
  };

  // ── Telegram ──────────────────────────────────────────────────────────────
  const handleTelegramAuth = useCallback(async (data: TelegramLoginData) => {
    try {
      const session = await telegramApi.login(data);
      onAuthenticated(session);
    } catch (error) {
      onMessage(
          error instanceof Error ? error.message : 'Не удалось войти через Telegram',
          'err',
      );
    }
  }, [onAuthenticated, onMessage]);

  const goBackToLogin = () => {
    setView('tabs');
    setForgotSubmitted(false);
  };

  // ═════════════════════════════════════════════════════════════════════════
  // FORGOT PASSWORD VIEW
  // ═════════════════════════════════════════════════════════════════════════
  if (view === 'forgot') {
    return (
        <main className="auth-screen">
          <div className="auth-logo">Могу<br /><span>Позволить</span></div>
          <p className="auth-subtitle">Восстановление доступа</p>

          {forgotSubmitted ? (
              // Success state — always shown after submit regardless of email existence
              <div className="auth-form">
                <div style={{
                  padding: '20px',
                  background: 'var(--paper)',
                  borderRadius: '12px',
                  border: '1.5px solid var(--divider)',
                  color: 'var(--ink)',
                  fontSize: '14px',
                  fontWeight: 700,
                  lineHeight: 1.65,
                }}>
                  📬 Если аккаунт с таким email существует, мы отправили письмо с временным паролем. Проверьте папку «Спам», если письмо не пришло.
                </div>
                <p style={{
                  margin: '4px 0 0',
                  color: 'var(--muted)',
                  fontSize: '12px',
                  fontWeight: 700,
                }}>
                  После входа смените пароль в настройках.
                </p>
                <button className="btn-main" type="button" onClick={goBackToLogin}>
                  Войти
                </button>
              </div>
          ) : (
              // Email input form
              <form className="auth-form" onSubmit={handleForgotPassword}>
                <p style={{
                  margin: '0 0 4px',
                  color: 'var(--muted)',
                  fontSize: '14px',
                  fontWeight: 700,
                  lineHeight: 1.6,
                }}>
                  Введите email, указанный при регистрации. Мы отправим письмо с временным паролем.
                </p>
                <Field
                    label="Email"
                    name="email"
                    type="email"
                    autoComplete="email"
                    required
                />
                <button className="btn-main" type="submit" disabled={pending}>
                  {pending ? <span className="spin" /> : 'Отправить письмо'}
                </button>
                <button
                    className="btn-main secondary"
                    type="button"
                    style={{ marginTop: 0 }}
                    onClick={goBackToLogin}
                >
                  ← Назад к входу
                </button>
              </form>
          )}
        </main>
    );
  }

  // ═════════════════════════════════════════════════════════════════════════
  // TABS VIEW (login / register)
  // ═════════════════════════════════════════════════════════════════════════
  return (
      <main className="auth-screen">
        <div className="auth-logo">Могу<br /><span>Позволить</span></div>
        <p className="auth-subtitle">Сравните мечту с ежедневными расходами</p>

        <div className="auth-tabs" role="tablist" aria-label="Авторизация">
          <button
              className={`auth-tab ${tab === 'login' ? 'active' : ''}`}
              type="button"
              role="tab"
              aria-selected={tab === 'login'}
              onClick={() => setTab('login')}
          >
            Вход
          </button>
          <button
              className={`auth-tab ${tab === 'register' ? 'active' : ''}`}
              type="button"
              role="tab"
              aria-selected={tab === 'register'}
              onClick={() => setTab('register')}
          >
            Регистрация
          </button>
        </div>

        {tab === 'login' ? (
            <form className="auth-form" onSubmit={handleLogin}>
              <Field
                  label="Email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  required
              />
              <Field
                  label="Пароль"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  minLength={8}
                  required
              />
              <button className="btn-main" type="submit" disabled={pending}>
                {pending ? <span className="spin" /> : 'Войти'}
              </button>
              {/* Forgot password link */}
              <button
                  type="button"
                  onClick={() => setView('forgot')}
                  style={{
                    background: 'none',
                    border: 'none',
                    padding: '6px 0 0',
                    color: 'var(--muted)',
                    fontSize: '13px',
                    fontWeight: 700,
                    cursor: 'pointer',
                    textAlign: 'center',
                    width: '100%',
                    transition: 'color .15s',
                  }}
                  onMouseEnter={(e) => { (e.currentTarget as HTMLButtonElement).style.color = 'var(--ink)'; }}
                  onMouseLeave={(e) => { (e.currentTarget as HTMLButtonElement).style.color = 'var(--muted)'; }}
              >
                Забыли пароль?
              </button>
            </form>
        ) : (
            <form className="auth-form" onSubmit={handleRegister}>
              <div className="f-row">
                <Field
                    label="Никнейм"
                    name="nickname"
                    autoComplete="given-name"
                    required
                />
              </div>
              <Field
                  label="Email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  required
              />
              <Field
                  label="Пароль"
                  name="password"
                  type="password"
                  autoComplete="new-password"
                  minLength={8}
                  required
              />
              <button className="btn-main" type="submit" disabled={pending}>
                {pending ? <span className="spin" /> : 'Создать аккаунт'}
              </button>
            </form>
        )}

        {/* Telegram Login Widget — shown in both tabs.
            Same endpoint handles both login and auto-registration. */}
        {botUsername && (
            <div style={{ marginTop: 16 }}>
              <AuthDivider />
              <div style={{ display: 'flex', justifyContent: 'center', marginTop: 12 }}>
                <TelegramLoginButton
                    botUsername={botUsername}
                    onAuth={handleTelegramAuth}
                    size="large"
                />
              </div>
            </div>
        )}
      </main>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

interface FieldProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string;
  name: string;
}

function Field({ label, name, ...props }: FieldProps) {
  return (
      <label>
        <span className="f-label">{label}</span>
        <input className="f-input" name={name} {...props} />
      </label>
  );
}

/** Visual "или" divider between email/password and Telegram sections. */
function AuthDivider() {
  return (
      <div style={{
        display: 'flex',
        alignItems: 'center',
        gap: 10,
        color: 'var(--muted)',
        fontSize: 11,
        fontWeight: 800,
        letterSpacing: '.08em',
        textTransform: 'uppercase',
      }}>
        <div style={{ flex: 1, height: 1, background: 'var(--divider)' }} />
        или
        <div style={{ flex: 1, height: 1, background: 'var(--divider)' }} />
      </div>
  );
}