import type React from 'react';
import { useState } from 'react';
import { authApi, type RegisterPayload } from '../../api/services';
import type { AuthSession } from '../../types/api';

interface AuthScreenProps {
  onAuthenticated: (session: AuthSession) => void;
  onMessage: (message: string, tone: 'ok' | 'err') => void;
}

type AuthTab = 'login' | 'register';

export function AuthScreen({ onAuthenticated, onMessage }: AuthScreenProps) {
  const [tab, setTab] = useState<AuthTab>('login');
  const [pending, setPending] = useState(false);

  const handleLogin = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    setPending(true);
    try {
      const session = await authApi.login(String(form.get('email')).trim(), String(form.get('password')));
      onAuthenticated(session);
    } catch (error) {
      onMessage(error instanceof Error ? error.message : 'Не удалось войти', 'err');
    } finally {
      setPending(false);
    }
  };

  const handleRegister = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const payload: RegisterPayload = {
      firstName: String(form.get('firstName')).trim(),
      secondName: String(form.get('secondName')).trim(),
      email: String(form.get('email')).trim(),
      password: String(form.get('password')),
    };
    setPending(true);
    try {
      await authApi.register(payload);
      onMessage('Аккаунт создан. Теперь войдите.', 'ok');
      setTab('login');
    } catch (error) {
      onMessage(error instanceof Error ? error.message : 'Не удалось зарегистрироваться', 'err');
    } finally {
      setPending(false);
    }
  };

  return (
      <main className="auth-screen">
        <div className="auth-logo">Могу<br /><span>Позволить</span></div>
        <p className="auth-subtitle">Сравните мечту с ежедневными расходами</p>

        <div className="auth-tabs" role="tablist" aria-label="Авторизация">
          <button className={`auth-tab ${tab === 'login' ? 'active' : ''}`} type="button" onClick={() => setTab('login')}>Вход</button>
          <button className={`auth-tab ${tab === 'register' ? 'active' : ''}`} type="button" onClick={() => setTab('register')}>Регистрация</button>
        </div>

        {tab === 'login' ? (
            <form className="auth-form" onSubmit={handleLogin}>
              <Field label="Email" name="email" type="email" autoComplete="email" required />
              <Field label="Пароль" name="password" type="password" autoComplete="current-password" minLength={8} required />
              <button className="btn-main" disabled={pending}>{pending ? <span className="spin" /> : 'Войти'}</button>
            </form>
        ) : (
            <form className="auth-form" onSubmit={handleRegister}>
              <div className="f-row">
                <Field label="Имя" name="firstName" autoComplete="given-name" required />
                <Field label="Фамилия" name="secondName" autoComplete="family-name" required />
              </div>
              <Field label="Email" name="email" type="email" autoComplete="email" required />
              <Field label="Пароль" name="password" type="password" autoComplete="new-password" minLength={8} required />
              <button className="btn-main" disabled={pending}>{pending ? <span className="spin" /> : 'Создать аккаунт'}</button>
            </form>
        )}
      </main>
  );
}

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
