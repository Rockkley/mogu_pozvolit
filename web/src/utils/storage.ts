import type { AuthSession } from '../types/api';

const keys = {
    token: 'mp_token',
    userId: 'mp_userId',
    firstName: 'mp_firstName',
    secondName: 'mp_secondName',
    activeWish: 'mp_activeWish',
    activeFavoriteExpense: 'mp_activeFavExpense',
    defaultCurrency: 'mp_defCurrency',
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
        return { token, userId, firstName: get(keys.firstName) };
    },
    saveSession(session: AuthSession): void {
        set(keys.token, session.token);
        set(keys.userId, session.userId);
        set(keys.firstName, session.firstName);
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
    getSecondName(): string {
        return get(keys.secondName);
    },
    setSecondName(value: string): void {
        set(keys.secondName, value);
    },
    setFirstName(value: string): void {
        set(keys.firstName, value);
    },
};