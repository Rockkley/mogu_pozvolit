import type { AuthSession } from '../types/api';

const keys = {
    token: 'mp_token',
    userId: 'mp_userId',
    nickname: 'mp_nickname',
    activeWish: 'mp_activeWish',
    activeFavoriteExpense: 'mp_activeFavExpense',
    defaultCurrency: 'mp_defCurrency',
    displayCurrency: 'mp_displayCurrency',
} as const;

const get = (key: string): string => localStorage.getItem(key) ?? '';
const set = (key: string, value: string | null): void => {
    if (value === null) {
        localStorage.removeItem(key);
        return;
    }
    localStorage.setItem(key, value);
};

export const storage = {
    readSession(): AuthSession | null {
        const token = get(keys.token);
        const userId = get(keys.userId);
        if (!token || !userId) return null;
        return { token, userId, nickname: get(keys.nickname) };
    },
    saveSession(session: AuthSession): void {
        set(keys.token, session.token);
        set(keys.userId, session.userId);
        set(keys.nickname, session.nickname);
    },
    clearSession(): void {
        Object.values(keys).forEach((key) => set(key, null));
    },
    getActiveWishId(): string {
        return get(keys.activeWish);
    },
    setActiveWishId(id: string): void {
        set(keys.activeWish, id || null);
    },
    getActiveFavoriteExpenseId(): string {
        return get(keys.activeFavoriteExpense);
    },
    setActiveFavoriteExpenseId(id: string): void {
        set(keys.activeFavoriteExpense, id || null);
    },
    getDefaultCurrency(): string {
        return get(keys.defaultCurrency) || 'RUB';
    },
    setDefaultCurrency(currency: string): void {
        set(keys.defaultCurrency, currency);
    },
    /** Currency used as `base` for all API price-conversion calls. Server-persisted. */
    getDisplayCurrency(): string {
        return get(keys.displayCurrency) || 'RUB';
    },
    setDisplayCurrency(currency: string): void {
        set(keys.displayCurrency, currency || null);
    },
    setNickname(value: string): void {
        set(keys.nickname, value);
    },
};