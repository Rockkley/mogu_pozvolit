import { useCallback, useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import type React from 'react';
import { passwordApi, telegramApi, userApi, type UnlinkTelegramCredentials, type UpdateUserPayload } from '../../api/services';
import { TelegramLoginButton, type TelegramLoginData } from '../../components/TelegramLoginButton';
import { TopBar } from '../../components/TopBar';
import { IS_OFFLINE } from '../../offline/mode';
import { useTelegramConfig } from '../../hooks/useTelegramConfig';
import type { AuthSession, UserProfile } from '../../types/api';
import { formatPriceInput, parsePriceInput } from '../../utils/price';
import { storage } from '../../utils/storage';

interface SettingsScreenProps {
    session: AuthSession;
    currencies: string[];
    defaultCurrency: string;
    onBack: () => void;
    onLogout: () => void;
    onDefaultCurrencyChange: (currency: string) => void;
    onNicknameChange: (nickname: string) => void;
    onMessage: (message: string, tone: 'ok' | 'err') => void;
}

// ── Validation constants ──────────────────────────────────────────────────────
const NICKNAME_MAX_LENGTH = 50;
const AMOUNT_MAX_LENGTH   = 12;
const AMOUNT_MAX_VALUE    = 1_000_000_000_000;
const AMOUNT_MIN_VALUE    = 0;

type Tab = 'profile' | 'finance' | 'security';

export function SettingsScreen({
                                   session,
                                   currencies,
                                   defaultCurrency,
                                   onBack,
                                   onLogout,
                                   onDefaultCurrencyChange,
                                   onNicknameChange,
                                   onMessage,
                               }: SettingsScreenProps) {
    // ── Profile form state ────────────────────────────────────────────────────
    const [pending, setPending]               = useState(false);
    const [profile, setProfile]               = useState<UserProfile | null>(null);
    const [salaryText, setSalaryText]         = useState('');
    const [cushionText, setCushionText]       = useState('');
    const [loadingProfile, setLoadingProfile] = useState(true);
    const [telegramPending, setTelegramPending] = useState(false);

    // ── Controlled fields for profile tab ─────────────────────────────────────
    const [nicknameValue, setNicknameValue]                 = useState('');
    const [currencyValue, setCurrencyValue]                 = useState(defaultCurrency);
    const [displayCurrencyValue, setDisplayCurrencyValue]   = useState('RUB');

    // ── Controlled fields for finance tab ─────────────────────────────────────
    const [salaryCurrency, setSalaryCurrency]   = useState('RUB');
    const [cushionCurrency, setCushionCurrency] = useState('RUB');

    // ── Password change state ─────────────────────────────────────────────────
    const [oldPassword, setOldPassword]         = useState('');
    const [newPassword, setNewPassword]         = useState('');
    const [confirmPassword, setConfirmPassword] = useState('');
    const [passwordPending, setPasswordPending] = useState(false);
    const [showPasswords, setShowPasswords]     = useState(false);

    // ── Tabs ──────────────────────────────────────────────────────────────────
    const [activeTab, setActiveTab] = useState<Tab>('profile');

    // ── Telegram config ───────────────────────────────────────────────────────
    const { botId } = useTelegramConfig();

    // ── Load profile ──────────────────────────────────────────────────────────
    useEffect(() => {
        let cancelled = false;

        userApi
            .profile(session.userId)
            .then((p) => {
                if (cancelled) return;
                setProfile(p);
                const salaryFormatted = formatPriceInput(p.salary > 0 ? p.salary : '');
                const cushionFormatted = formatPriceInput((p.cushion ?? 0) > 0 ? p.cushion! : '');
                setSalaryText(salaryFormatted);
                setCushionText(cushionFormatted);
                setNicknameValue(p.nickname ?? session.nickname);
                setCurrencyValue(defaultCurrency);
                setDisplayCurrencyValue(p.display_currency ?? 'RUB');
                setSalaryCurrency(p.salary_currency ?? 'RUB');
                setCushionCurrency(p.cushion_currency ?? 'RUB');
            })
            .catch(() => {})
            .finally(() => { if (!cancelled) setLoadingProfile(false); });

        return () => { cancelled = true; };
    }, [session.userId, session.nickname, defaultCurrency]);

    // Sync currency value if defaultCurrency prop changes after initial load
    useEffect(() => {
        setCurrencyValue(defaultCurrency);
    }, [defaultCurrency]);

    // ── Amount validation helper ──────────────────────────────────────────────
    const validateAmount = (text: string) => {
        const tooLong    = text.length > AMOUNT_MAX_LENGTH;
        const value      = parsePriceInput(text);
        const outOfRange = value < AMOUNT_MIN_VALUE || value > AMOUNT_MAX_VALUE;
        return { tooLong, outOfRange, valid: !tooLong && !outOfRange };
    };

    const salary  = validateAmount(salaryText);
    const cushion = validateAmount(cushionText);

    const handleAmountChange = (
        value: string,
        setter: React.Dispatch<React.SetStateAction<string>>,
    ) => {
        const formatted = formatPriceInput(value);
        if (formatted.length <= AMOUNT_MAX_LENGTH) setter(formatted);
    };

    // ── Password validation ───────────────────────────────────────────────────
    const passwordsMatch        = newPassword === confirmPassword;
    const newPasswordLongEnough = newPassword.length >= 8;
    const passwordFormValid     =
        oldPassword.length > 0 && newPasswordLongEnough && passwordsMatch;

    // ── Dirty checks ──────────────────────────────────────────────────────────
    const initialNickname = profile?.nickname ?? session.nickname;
    const emailValue = profile?.email ?? session.email;
    const initialDisplayCurrency = profile?.display_currency ?? 'RUB';
    const isProfileDirty =
        nicknameValue !== initialNickname ||
        currencyValue !== defaultCurrency ||
        displayCurrencyValue !== initialDisplayCurrency;

    const salaryOrig = profile?.salary ?? 0;
    const cushionOrig = profile?.cushion ?? 0;
    const salaryCurrencyOrig = profile?.salary_currency ?? 'RUB';
    const cushionCurrencyOrig = profile?.cushion_currency ?? 'RUB';
    const salaryCur = parsePriceInput(salaryText);
    const cushionCur = parsePriceInput(cushionText);
    const isFinanceDirty =
        salaryCur !== salaryOrig ||
        salaryCurrency !== salaryCurrencyOrig ||
        cushionCur !== cushionOrig ||
        cushionCurrency !== cushionCurrencyOrig;

    // ── Telegram link ─────────────────────────────────────────────────────────
    const handleLinkTelegram = useCallback(async (data: TelegramLoginData) => {
        setTelegramPending(true);
        try {
            await telegramApi.link(session.userId, data);
            // Re-fetch profile to get the updated has_telegram / telegram_username.
            const updated = await userApi.profile(session.userId);
            setProfile(updated);
            onMessage('Telegram подключён', 'ok');
        } catch (error) {
            onMessage(
                error instanceof Error ? error.message : 'Не удалось подключить Telegram',
                'err',
            );
        } finally {
            setTelegramPending(false);
        }
    }, [session.userId, onMessage]);

    // ── Telegram unlink ───────────────────────────────────────────────────────
    // Теперь принимает опциональные credentials (для аккаунтов без пароля)
    const handleUnlinkTelegram = useCallback(async (credentials?: UnlinkTelegramCredentials) => {
        setTelegramPending(true);
        try {
            await telegramApi.unlink(session.userId, credentials);
            // Обновляем профиль: сбрасываем has_telegram и telegram_username,
            // а также обновляем email и has_password, если они были переданы.
            setProfile((prev) =>
                prev
                    ? {
                        ...prev,
                        has_telegram: false,
                        telegram_username: undefined,
                        has_password: true, // после успешного отключения у аккаунта теперь есть пароль
                        email: credentials?.email ?? prev.email,
                    }
                    : prev,
            );
            onMessage('Telegram отключён', 'ok');
        } catch (error) {
            onMessage(
                error instanceof Error ? error.message : 'Не удалось отключить Telegram',
                'err',
            );
        } finally {
            setTelegramPending(false);
        }
    }, [session.userId, onMessage]);

    // ── Profile submit ────────────────────────────────────────────────────────
    const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const nickname             = String(form.get('nickname')).trim();
        const currency             = String(form.get('currency'));
        const displayCurrencyValueLocal = String(form.get('displayCurrency'));

        if (nickname.length > NICKNAME_MAX_LENGTH) {
            onMessage(`Имя не должно превышать ${NICKNAME_MAX_LENGTH} символов`, 'err');
            return;
        }

        const patch: UpdateUserPayload = {};
        if (nickname && nickname !== session.nickname)
            patch.nickname = nickname;
        if (displayCurrencyValueLocal !== (profile?.display_currency ?? 'RUB'))
            patch.display_currency = displayCurrencyValueLocal;

        setPending(true);
        try {
            if (Object.keys(patch).length) {
                await userApi.update(session.userId, patch);
                if (patch.nickname) onNicknameChange(patch.nickname);
                setProfile((prev) =>
                    prev
                        ? {
                            ...prev,
                            nickname:         patch.nickname         ?? prev.nickname,
                            display_currency: patch.display_currency ?? prev.display_currency,
                        }
                        : prev,
                );
            }
            onDefaultCurrencyChange(currency);
            storage.setDisplayCurrency(displayCurrencyValueLocal);
            onMessage('Настройки сохранены', 'ok');
            onBack();
        } catch (error) {
            onMessage(
                error instanceof Error ? error.message : 'Не удалось сохранить настройки',
                'err',
            );
        } finally {
            setPending(false);
        }
    };

    // ── Finance submit ────────────────────────────────────────────────────────
    const handleFinanceSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const salaryCurrencyValue  = String(form.get('salaryCurrency'));
        const cushionCurrencyValue = String(form.get('cushionCurrency'));
        const salaryVal            = parsePriceInput(salaryText);
        const cushionVal           = parsePriceInput(cushionText);

        if (!salary.valid) {
            onMessage('Некорректная сумма зарплаты', 'err');
            return;
        }
        if (!cushion.valid) {
            onMessage('Некорректная сумма подушки безопасности', 'err');
            return;
        }

        const patch: UpdateUserPayload = {};
        if (salaryVal >= 0 && salaryVal !== (profile?.salary ?? 0))
            patch.salary = salaryVal;
        if (salaryCurrencyValue !== (profile?.salary_currency ?? 'RUB'))
            patch.salary_currency = salaryCurrencyValue;
        if (cushionVal >= 0 && cushionVal !== (profile?.cushion ?? 0))
            patch.cushion = cushionVal;
        if (cushionCurrencyValue !== (profile?.cushion_currency ?? 'RUB'))
            patch.cushion_currency = cushionCurrencyValue;

        setPending(true);
        try {
            if (Object.keys(patch).length) {
                await userApi.update(session.userId, patch);
                setProfile((prev) =>
                    prev
                        ? {
                            ...prev,
                            salary:           patch.salary           ?? prev.salary,
                            salary_currency:  patch.salary_currency  ?? prev.salary_currency,
                            cushion:          patch.cushion          ?? prev.cushion,
                            cushion_currency: patch.cushion_currency ?? prev.cushion_currency,
                        }
                        : prev,
                );
            }
            onMessage('Финансы сохранены', 'ok');
            onBack();
        } catch (error) {
            onMessage(
                error instanceof Error ? error.message : 'Не удалось сохранить финансы',
                'err',
            );
        } finally {
            setPending(false);
        }
    };

    // ── Password submit ───────────────────────────────────────────────────────
    const handleChangePassword = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!passwordFormValid) return;

        setPasswordPending(true);
        try {
            await passwordApi.change(session.userId, oldPassword, newPassword);
            setOldPassword('');
            setNewPassword('');
            setConfirmPassword('');
            onMessage('Пароль успешно изменён', 'ok');
        } catch (error) {
            onMessage(
                error instanceof Error ? error.message : 'Не удалось изменить пароль',
                'err',
            );
        } finally {
            setPasswordPending(false);
        }
    };

    // ── Render ────────────────────────────────────────────────────────────────
    return (
        <main className="screen settings-screen">
            <TopBar title="Настройки" onBack={onBack} />

            {/* ── Tabs ─────────────────────────────────────────────────────── */}
            <div className="calc-tabs" role="tablist" aria-label="Разделы настроек">
                <button
                    role="tab"
                    type="button"
                    className={`calc-tab${activeTab === 'profile' ? ' active' : ''}`}
                    aria-selected={activeTab === 'profile'}
                    onClick={() => setActiveTab('profile')}
                >
                    Профиль
                </button>
                <button
                    role="tab"
                    type="button"
                    className={`calc-tab${activeTab === 'finance' ? ' active' : ''}`}
                    aria-selected={activeTab === 'finance'}
                    onClick={() => setActiveTab('finance')}
                >
                    Финансы
                </button>
                {!IS_OFFLINE && (
                <button
                    role="tab"
                    type="button"
                    className={`calc-tab${activeTab === 'security' ? ' active' : ''}`}
                    aria-selected={activeTab === 'security'}
                    onClick={() => setActiveTab('security')}
                >
                    Безопасность
                </button>
                )}
            </div>

            {/* ══════════════════════════════════════════════════════════════
                TAB: PROFILE
            ══════════════════════════════════════════════════════════════ */}
            {activeTab === 'profile' && (
                loadingProfile ? (
                    <p className="list-loading">Загружаем профиль…</p>
                ) : (
                    <form className="settings-form" onSubmit={handleSubmit}>

                        {/* ── Профиль ─────────────────────────────────────── */}
                        <p className="settings-section-label">Профиль</p>
                        <div className="f-row">
                            <label className="f-col">
                                <span className="f-label">Имя</span>
                                <input
                                    className="f-input"
                                    name="nickname"
                                    value={nicknameValue}
                                    onChange={(e) => setNicknameValue(e.target.value)}
                                    maxLength={NICKNAME_MAX_LENGTH}
                                />
                            </label>
                            {!IS_OFFLINE && <>Email: {emailValue}</>}
                        </div>

                        {/* ── Приложение ──────────────────────────────────── */}
                        <p className="settings-section-label">Приложение</p>
                        <label>
                            <span className="f-label">Валюта по умолчанию</span>
                            <select
                                className="f-input"
                                name="currency"
                                value={currencyValue}
                                onChange={(e) => setCurrencyValue(e.target.value)}
                            >
                                {currencies.map((c) => (
                                    <option key={c} value={c}>{c}</option>
                                ))}
                            </select>
                        </label>
                        <label>
                            <span className="f-label">Валюта конвертации</span>
                            <select
                                className="f-input"
                                name="displayCurrency"
                                value={displayCurrencyValue}
                                onChange={(e) => setDisplayCurrencyValue(e.target.value)}
                            >
                                {currencies.map((c) => (
                                    <option key={c} value={c}>{c}</option>
                                ))}
                            </select>
                        </label>

                        <button className="btn-main" type="submit" disabled={pending || !isProfileDirty}>
                            {pending ? <span className="spin" /> : 'Сохранить'}
                        </button>

                        {!IS_OFFLINE && (
                            <>
                        {/* ── Telegram section ─────────────────────────────── */}
                        <p className="settings-section-label" style={{ marginTop: 8 }}>Telegram</p>
                        {profile?.has_telegram ? (
                            <TelegramLinked
                                username={profile.telegram_username}
                                hasPassword={profile.has_password}
                                pending={telegramPending}
                                onUnlink={handleUnlinkTelegram}
                            />
                        ) : (
                            <TelegramUnlinked
                                botId={botId}
                                pending={telegramPending}
                                onAuth={handleLinkTelegram}
                            />
                        )}
                            </>
                        )}
                    </form>
                )
            )}

            {/* ══════════════════════════════════════════════════════════════
                TAB: FINANCE
            ══════════════════════════════════════════════════════════════ */}
            {activeTab === 'finance' && (
                loadingProfile ? (
                    <p className="list-loading">Загружаем профиль…</p>
                ) : (
                    <form className="settings-form" onSubmit={handleFinanceSubmit}>

                        {/* ── Зарплата ────────────────────────────────────── */}
                        <p className="settings-section-label">Зарплата</p>
                        <div className="f-row price-row">
                            <label>
                                <span className="f-label">Сумма в месяц</span>
                                <input
                                    className={`f-input price-input${
                                        salary.tooLong || salary.outOfRange ? ' input-error' : ''
                                    }`}
                                    name="salary"
                                    inputMode="decimal"
                                    value={salaryText}
                                    onChange={(e) => handleAmountChange(e.target.value, setSalaryText)}
                                    placeholder="0"
                                />
                                {salary.tooLong && (
                                    <span className="field-hint field-error">Слишком длинное число</span>
                                )}
                                {!salary.tooLong && salary.outOfRange && (
                                    <span className="field-hint field-error">
                                        Зарплата от 0 до {AMOUNT_MAX_VALUE.toLocaleString('ru-RU')}
                                    </span>
                                )}
                            </label>
                            <label>
                                <span className="f-label">Валюта</span>
                                <select
                                    className="f-input"
                                    name="salaryCurrency"
                                    value={salaryCurrency}
                                    onChange={(e) => setSalaryCurrency(e.target.value)}
                                >
                                    {currencies.map((c) => (
                                        <option key={c} value={c}>{c}</option>
                                    ))}
                                </select>
                            </label>
                        </div>

                        {/* ── Подушка безопасности ────────────────────────── */}
                        <p className="settings-section-label">Подушка безопасности</p>
                        <div className="f-row price-row">
                            <label>
                                <span className="f-label">Сумма</span>
                                <input
                                    className={`f-input price-input${
                                        cushion.tooLong || cushion.outOfRange ? ' input-error' : ''
                                    }`}
                                    name="cushion"
                                    inputMode="decimal"
                                    value={cushionText}
                                    onChange={(e) => handleAmountChange(e.target.value, setCushionText)}
                                    placeholder="0"
                                />
                                {cushion.tooLong && (
                                    <span className="field-hint field-error">Слишком длинное число</span>
                                )}
                                {!cushion.tooLong && cushion.outOfRange && (
                                    <span className="field-hint field-error">Недопустимое значение</span>
                                )}
                            </label>
                            <label>
                                <span className="f-label">Валюта</span>
                                <select
                                    className="f-input"
                                    name="cushionCurrency"
                                    value={cushionCurrency}
                                    onChange={(e) => setCushionCurrency(e.target.value)}
                                >
                                    {currencies.map((c) => (
                                        <option key={c} value={c}>{c}</option>
                                    ))}
                                </select>
                            </label>
                        </div>
                        <p className="field-hint settings-cushion-hint">
                            Влияет на прогноз накоплений: чем больше подушка - тем смелее можно откладывать.
                        </p>

                        <button className="btn-main" type="submit" disabled={pending || !isFinanceDirty}>
                            {pending ? <span className="spin" /> : 'Сохранить'}
                        </button>
                    </form>
                )
            )}

            {/* ══════════════════════════════════════════════════════════════
                TAB: SECURITY
            ══════════════════════════════════════════════════════════════ */}
            {activeTab === 'security' && (
                <form
                    className="settings-form settings-form--security"
                    onSubmit={handleChangePassword}
                >
                    <p className="settings-section-label">Безопасность</p>

                    <label>
                        <span className="f-label">Текущий пароль</span>
                        <input
                            className="f-input"
                            type={showPasswords ? 'text' : 'password'}
                            autoComplete="current-password"
                            value={oldPassword}
                            onChange={(e) => setOldPassword(e.target.value)}
                            placeholder="Введите текущий пароль"
                        />
                    </label>

                    <label>
                        <span className="f-label">Новый пароль</span>
                        <input
                            className={`f-input${
                                newPassword.length > 0 && !newPasswordLongEnough
                                    ? ' input-error'
                                    : ''
                            }`}
                            type={showPasswords ? 'text' : 'password'}
                            autoComplete="new-password"
                            value={newPassword}
                            onChange={(e) => setNewPassword(e.target.value)}
                            placeholder="Минимум 8 символов"
                        />
                        {newPassword.length > 0 && !newPasswordLongEnough && (
                            <span className="field-hint field-error">
                                Пароль должен быть не менее 8 символов
                            </span>
                        )}
                    </label>

                    <label>
                        <span className="f-label">Повторите новый пароль</span>
                        <input
                            className={`f-input${
                                confirmPassword.length > 0 && !passwordsMatch
                                    ? ' input-error'
                                    : ''
                            }`}
                            type={showPasswords ? 'text' : 'password'}
                            autoComplete="new-password"
                            value={confirmPassword}
                            onChange={(e) => setConfirmPassword(e.target.value)}
                            placeholder="Повторите новый пароль"
                        />
                        {confirmPassword.length > 0 && !passwordsMatch && (
                            <span className="field-hint field-error">Пароли не совпадают</span>
                        )}
                    </label>

                    <label className="settings-show-passwords">
                        <input
                            type="checkbox"
                            checked={showPasswords}
                            onChange={(e) => setShowPasswords(e.target.checked)}
                        />
                        Показать пароли
                    </label>

                    <button
                        className="btn-main"
                        type="submit"
                        disabled={passwordPending || !passwordFormValid}
                    >
                        {passwordPending ? <span className="spin" /> : 'Изменить пароль'}
                    </button>
                </form>
            )}

            {!IS_OFFLINE && (
                <>
            {/* ── Logout — always visible ──────────────────────────────────── */}
            <button className="nav-row logout-row" type="button" onClick={onLogout}>
                <span className="nav-row-label">Выйти из аккаунта</span>
                <span className="dot dot-red" />
            </button>
                </>
            )}
        </main>
    );
}

// ── Telegram sub-components ───────────────────────────────────────────────────

interface UnlinkTelegramFormProps {
    pending: boolean;
    onCancel: () => void;
    onSubmit: (email: string, password: string) => void;
}

/**
 * Модалка для задания email и пароля перед отключением Telegram
 * у аккаунтов, у которых ещё нет пароля.
 */
function UnlinkTelegramForm({ pending, onCancel, onSubmit }: UnlinkTelegramFormProps) {
    const [email, setEmail] = useState('');
    const [newPassword, setNewPassword] = useState('');

    const passwordValid = newPassword.length >= 8;
    const formValid = email.trim().length > 0 && passwordValid;

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!formValid || pending) return;
        onSubmit(email.trim(), newPassword);
    };

    return (
        <div
            className="modal-backdrop"
            role="presentation"
            onMouseDown={(event) => {
                if (event.target === event.currentTarget && !pending) onCancel();
            }}
        >
            <section className="modal" role="dialog" aria-modal="true" aria-labelledby="unlink-tg-title">
                <div className="modal-head">
                    <h2 id="unlink-tg-title">Отключить Telegram</h2>
                    <button
                        type="button"
                        className="modal-close"
                        onClick={onCancel}
                        disabled={pending}
                        aria-label="Закрыть"
                    >
                        ×
                    </button>
                </div>

                <p style={{ margin: '0 0 18px', fontSize: 13, fontWeight: 700, color: 'var(--muted)', lineHeight: 1.5 }}>
                    Вход в аккаунт был только через Telegram — пароля пока нет. Чтобы отключить Telegram и не потерять доступ, задайте email и пароль прямо сейчас.
                </p>

                <form className="auth-form" onSubmit={handleSubmit}>
                    <label>
                        <span className="f-label">Email</span>
                        <input
                            className="f-input"
                            type="email"
                            autoComplete="email"
                            value={email}
                            onChange={(e) => setEmail(e.target.value)}
                            required
                        />
                    </label>
                    <label>
                        <span className="f-label">Новый пароль</span>
                        <input
                            className={`f-input${newPassword.length > 0 && !passwordValid ? ' input-error' : ''}`}
                            type="password"
                            autoComplete="new-password"
                            value={newPassword}
                            onChange={(e) => setNewPassword(e.target.value)}
                            placeholder="Минимум 8 символов"
                            required
                        />
                        {newPassword.length > 0 && !passwordValid && (
                            <span className="field-hint field-error">Пароль должен быть не менее 8 символов</span>
                        )}
                    </label>
                    <button className="btn-main" type="submit" disabled={!formValid || pending}>
                        {pending ? <span className="spin" /> : 'Задать пароль и отключить'}
                    </button>
                    <button
                        type="button"
                        className="btn-main secondary"
                        style={{ marginTop: 0 }}
                        onClick={onCancel}
                        disabled={pending}
                    >
                        Отмена
                    </button>
                </form>
            </section>
        </div>
    );
}

interface TelegramLinkedProps {
    username?: string;
    /** false для аккаунтов, зарегистрированных только через Telegram (без пароля) */
    hasPassword: boolean;
    pending: boolean;
    onUnlink: (credentials?: UnlinkTelegramCredentials) => void;
}

function TelegramLinked({ username, hasPassword, pending, onUnlink }: TelegramLinkedProps) {
    const [confirming, setConfirming] = useState(false);

    const handleUnlinkClick = () => {
        if (hasPassword) {
            // Если пароль есть — отключаем сразу
            onUnlink();
        } else {
            // Если пароля нет — показываем модалку для ввода email и пароля
            setConfirming(true);
        }
    };

    const handleFormSubmit = (email: string, password: string) => {
        onUnlink({ email, password });
        // После отправки форма сама закроется, т.к. onUnlink обновит профиль и компонент перерисуется
        // (hasTelegram станет false, и этот компонент исчезнет).
        // Но на случай ошибки оставляем возможность повторной отправки.
    };

    return (
        <>
            <div style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 12,
                padding: '12px 0',
                borderBottom: '1.5px solid var(--divider)',
            }}>
                <div>
                    <div style={{ fontSize: 14, fontWeight: 800, color: 'var(--ink)' }}>
                        ✓ Подключён
                    </div>
                    {username && (
                        <div style={{ fontSize: 12, fontWeight: 700, color: 'var(--muted)', marginTop: 2 }}>
                            @{username}
                        </div>
                    )}
                </div>
                <button
                    type="button"
                    className="btn-main secondary"
                    style={{ marginTop: 0, padding: '8px 16px', fontSize: 12 }}
                    disabled={pending}
                    onClick={handleUnlinkClick}
                >
                    {pending ? <span className="spin" /> : 'Отключить'}
                </button>
            </div>

            {/* Модалка вынесена за пределы формы через портал */}
            {confirming && !hasPassword && createPortal(
                <UnlinkTelegramForm
                    pending={pending}
                    onCancel={() => setConfirming(false)}
                    onSubmit={handleFormSubmit}
                />,
                document.body
            )}
        </>
    );
}

interface TelegramUnlinkedProps {
    botId: string;
    pending: boolean;
    onAuth: (data: TelegramLoginData) => void;
}

function TelegramUnlinked({ botId, pending, onAuth }: TelegramUnlinkedProps) {
    if (!botId) {
        return (
            <p style={{ fontSize: 13, fontWeight: 700, color: 'var(--muted)', padding: '8px 0' }}>
                Вход через Telegram временно недоступен.
            </p>
        );
    }

    return (
        <div style={{ padding: '8px 0' }}>
            <p style={{ margin: '0 0 12px', fontSize: 13, fontWeight: 700, color: 'var(--muted)' }}>
                Привяжите аккаунт Telegram для быстрого входа.
            </p>
            {pending ? (
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--muted)', fontSize: 13 }}>
                    <span className="spin" style={{ borderTopColor: 'var(--muted)', borderColor: 'var(--divider)' }} />
                    Подключаем…
                </div>
            ) : (
                <TelegramLoginButton
                    botId={botId}
                    onAuth={onAuth}
                    size="medium"
                />
            )}
        </div>
    );
}