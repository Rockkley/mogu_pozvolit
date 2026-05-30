import type React from 'react';
import { useState } from 'react';
import { TopBar } from '../../components/TopBar';
import { userApi } from '../../api/services';
import type { AuthSession } from '../../types/api';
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

export function SettingsScreen({ session, currencies, defaultCurrency, onBack, onLogout, onDefaultCurrencyChange, onFirstNameChange, onMessage }: SettingsScreenProps) {
    const [pending, setPending] = useState(false);

    const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const firstName = String(form.get('firstName')).trim();
        const secondName = String(form.get('secondName')).trim();
        const currency = String(form.get('currency'));
        const patch: Partial<{ first_name: string; second_name: string }> = {};

        if (firstName && firstName !== session.firstName) patch.first_name = firstName;
        if (secondName && secondName !== storage.getSecondName()) patch.second_name = secondName;

        setPending(true);
        try {
            if (Object.keys(patch).length) {
                await userApi.update(session.userId, patch);
                if (patch.first_name) onFirstNameChange(patch.first_name);
                if (patch.second_name) storage.setSecondName(patch.second_name);
            }
            onDefaultCurrencyChange(currency);
            onMessage('Настройки сохранены', 'ok');
            onBack();
        } catch (error) {
            onMessage(error instanceof Error ? error.message : 'Не удалось сохранить настройки', 'err');
        } finally {
            setPending(false);
        }
    };

    return (
        <main className="screen settings-screen">
            <TopBar title="Настройки" onBack={onBack} />
            <form className="settings-form" onSubmit={handleSubmit}>
                <label><span className="f-label">Имя</span><input className="f-input" name="firstName" defaultValue={session.firstName} /></label>
                <label><span className="f-label">Фамилия</span><input className="f-input" name="secondName" defaultValue={storage.getSecondName()} /></label>
                <label>
                    <span className="f-label">Валюта по умолчанию</span>
                    <select className="f-input" name="currency" defaultValue={defaultCurrency}>{currencies.map((currency) => <option key={currency} value={currency}>{currency}</option>)}</select>
                </label>
                <button className="btn-main" disabled={pending}>{pending ? <span className="spin" /> : 'Сохранить'}</button>
            </form>
            <button className="nav-row logout-row" type="button" onClick={onLogout}><span className="nav-row-label">Выйти из аккаунта</span><span className="dot dot-red" /></button>
        </main>
    );
}
