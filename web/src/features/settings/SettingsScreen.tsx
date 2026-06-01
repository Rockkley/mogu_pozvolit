import { useEffect, useState } from 'react';
import type React from 'react';
import { userApi, type UpdateUserPayload } from '../../api/services';
import { TopBar } from '../../components/TopBar';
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
    onFirstNameChange: (firstName: string) => void;
    onMessage: (message: string, tone: 'ok' | 'err') => void;
}

export function SettingsScreen({
                                   session,
                                   currencies,
                                   defaultCurrency,
                                   onBack,
                                   onLogout,
                                   onDefaultCurrencyChange,
                                   onFirstNameChange,
                                   onMessage,
                               }: SettingsScreenProps) {
    const [pending, setPending] = useState(false);
    // Server profile is fetched on mount so secondName and salary are always
    // up-to-date even after logout → login (when localStorage has been cleared).
    const [profile, setProfile] = useState<UserProfile | null>(null);
    const [salaryText, setSalaryText] = useState('');
    const [loadingProfile, setLoadingProfile] = useState(true);

    useEffect(() => {
        let cancelled = false;
        setLoadingProfile(true);

        userApi
            .profile(session.userId)
            .then((p) => {
                if (cancelled) return;
                setProfile(p);
                setSalaryText(formatPriceInput(p.salary > 0 ? p.salary : ''));
            })
            .catch(() => {
                // Silent: form still works with empty defaults.
                // firstName from session is already available.
            })
            .finally(() => {
                if (!cancelled) setLoadingProfile(false);
            });

        return () => {
            cancelled = true;
        };
    }, [session.userId]);

    const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const firstName = String(form.get('firstName')).trim();
        const secondName = String(form.get('secondName')).trim();
        const currency = String(form.get('currency'));
        const salaryCurrency = String(form.get('salaryCurrency'));
        const salaryValue = parsePriceInput(salaryText);

        const patch: UpdateUserPayload = {};
        if (firstName && firstName !== session.firstName) patch.first_name = firstName;
        if (secondName && secondName !== (profile?.second_name ?? ''))
            patch.second_name = secondName;
        if (salaryValue >= 0 && salaryValue !== (profile?.salary ?? 0))
            patch.salary = salaryValue;
        if (salaryCurrency !== (profile?.salary_currency ?? 'RUB'))
            patch.salary_currency = salaryCurrency;

        setPending(true);
        try {
            if (Object.keys(patch).length) {
                await userApi.update(session.userId, patch);
                // Reflect server changes locally.
                if (patch.first_name) onFirstNameChange(patch.first_name);
                if (patch.second_name) storage.setSecondName(patch.second_name);
                // Refresh local profile snapshot so next open has correct defaults.
                setProfile((prev) =>
                    prev
                        ? {
                            ...prev,
                            first_name: patch.first_name ?? prev.first_name,
                            second_name: patch.second_name ?? prev.second_name,
                            salary: patch.salary ?? prev.salary,
                            salary_currency: patch.salary_currency ?? prev.salary_currency,
                        }
                        : prev,
                );
            }
            onDefaultCurrencyChange(currency);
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

    return (
        <main className="screen settings-screen">
            <TopBar title="Настройки" onBack={onBack} />

            {loadingProfile ? (
                <p className="list-loading">Загружаем профиль…</p>
            ) : (
                <form className="settings-form" onSubmit={handleSubmit}>
                    {/* ── Profile ─────────────────────────────────────────── */}
                    <p className="settings-section-label">Профиль</p>

                    <div className="f-row">
                        <label className="f-col">
                            <span className="f-label">Имя</span>
                            <input
                                className="f-input"
                                name="firstName"
                                defaultValue={profile?.first_name ?? session.firstName}
                            />
                        </label>
                        <label>
                            <span className="f-label">Фамилия</span>
                            <input
                                className="f-input"
                                name="secondName"
                                // Always sourced from server profile — not localStorage.
                                // This fixes the bug where secondName disappeared after re-login.
                                defaultValue={profile?.second_name ?? ''}
                            />
                        </label>
                    </div>
                        {/* ── Salary ──────────────────────────────────────────── */}
                        <p className="settings-section-label">Зарплата</p>

                        <div className="f-row price-row">
                            <label>
                                <span className="f-label">Сумма в месяц</span>
                                <input
                                    className="f-input price-input"
                                    name="salary"
                                    inputMode="decimal"
                                    value={salaryText}
                                    onChange={(e) => setSalaryText(formatPriceInput(e.target.value))}
                                    placeholder="0"
                                />
                            </label>
                            <label>
                                <span className="f-label">Валюта</span>
                                <select
                                    className="f-input"
                                    name="salaryCurrency"
                                    defaultValue={profile?.salary_currency ?? 'RUB'}
                                >
                                    {currencies.map((c) => (
                                        <option key={c} value={c}>
                                            {c}
                                        </option>
                                    ))}
                                </select>
                            </label>
                        </div>

                        {/* ── App preferences ─────────────────────────────────── */}
                        <p className="settings-section-label">Приложение</p>

                        <label>
                            <span className="f-label">Валюта по умолчанию</span>
                            <select
                                className="f-input"
                                name="currency"
                                defaultValue={defaultCurrency}
                            >
                                {currencies.map((c) => (
                                    <option key={c} value={c}>
                                        {c}
                                    </option>
                                ))}
                            </select>
                        </label>

                        <button className="btn-main" disabled={pending}>
                            {pending ? <span className="spin"/> : 'Сохранить'}
                        </button>
                </form>
                )}

            {/* ── Logout — always visible ──────────────────────────────────── */}
            <button className="nav-row logout-row" type="button" onClick={onLogout}>
                <span className="nav-row-label">Выйти из аккаунта</span>
                <span className="dot dot-red" />
            </button>
        </main>
    );
}