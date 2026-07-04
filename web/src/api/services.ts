import { apiClient } from './client';
import type {
    AuthSession,
    CalculateResult,
    CurrencyResponse,
    ExpenseTab,
    Item,
    ItemSource,
    ListResponse,
    UserProfile,
} from '../types/api';
import type { TelegramLoginData } from '../components/TelegramLoginButton';

export interface RegisterPayload {
    nickname: string;
    email: string;
    password: string;
}

export interface ItemPayload {
    title: string;
    price: number;
    currency: string;
    expense_kind?: string;
    category?: string;
    period?: string;
    period_days?: number;
    /** Provenance of this item — omit for manual entries (backend defaults to ''). */
    source?: ItemSource;
}

export interface UpdateUserPayload {
    nickname?: string;
    email?: string;
    salary?: number;
    salary_currency?: string;
    /** Safety cushion amount. */
    cushion?: number;
    /** ISO 4217 currency code for cushion. */
    cushion_currency?: string;
    /** UUID of the pinned favourite expense, or "" to clear. */
    favorite_expense_id?: string;
    /** UUID of the active wish, or "" to clear. */
    active_wish_id?: string;
    /** ISO 4217 currency code for price conversion on the home screen. */
    display_currency?: string;
}

interface LoginResponse {
    token: string;
    user_id: string;
    nickname: string;
    email: string;
}

const PAGE_SIZE = 200;

export const authApi = {
    async login(email: string, password: string): Promise<AuthSession> {
        const data = await apiClient.post<LoginResponse>('/login', { email, password });
        return { email: data.email, token: data.token, userId: data.user_id, nickname: data.nickname ?? '' };
    },
    register(payload: RegisterPayload): Promise<{ id: string }> {
        return apiClient.post('/register', payload);
    },
    logout(): Promise<void> {
        return apiClient.post('/logout');
    },
};

/** Credentials to set atomically when unlinking Telegram from an account that has no password yet. */
export interface UnlinkTelegramCredentials {
    email: string;
    password: string;
}

/**
 * Telegram Login Widget API.
 *
 * login  — POST /api/auth/telegram   (public, no auth header)
 * link   — POST /api/users/{id}/telegram   (requires auth + ownership)
 * unlink — DELETE /api/users/{id}/telegram (requires auth + ownership)
 */
export const telegramApi = {
    /**
     * Authenticates (or auto-registers) a user via the Telegram Login Widget.
     * `data` is the signed payload the widget passes to the onAuth callback.
     */
    async login(data: TelegramLoginData): Promise<AuthSession> {
        const resp = await apiClient.post<LoginResponse>('/auth/telegram', data);
        return { token: resp.token, userId: resp.user_id, nickname: resp.nickname ?? '' };
    },

    /**
     * Links a Telegram account to the currently authenticated user.
     * Call this from the Settings screen after the widget fires its callback.
     */
    link(userId: string, data: TelegramLoginData): Promise<void> {
        return apiClient.post(`/users/${userId}/telegram`, data);
    },

    /**
     * Removes the Telegram association from the currently authenticated user.
     * `credentials` (email + a new password) is required only when the
     * account has no password yet — the server sets both atomically with the
     * unlink and does NOT invalidate the current session either way. Always
     * sends a JSON body (defaulting to {}) so the backend's strict decoder
     * never sees an empty request body.
     */
    unlink(userId: string, credentials?: UnlinkTelegramCredentials): Promise<void> {
        return apiClient.delete(`/users/${userId}/telegram`, credentials ?? {});
    },
};

export const userApi = {
    profile(userId: string): Promise<UserProfile> {
        return apiClient.get(`/users/${userId}/`);
    },
    update(userId: string, payload: UpdateUserPayload): Promise<void> {
        return apiClient.patch(`/users/${userId}/`, payload);
    },
};

export const passwordApi = {
    /**
     * Requests a password reset for the given email.
     * The server ALWAYS responds 200 regardless of whether the email exists
     * (to prevent email enumeration). A temporary password is sent by email.
     */
    async reset(email: string): Promise<void> {
        await apiClient.post<{ message: string }>('/password/reset', { email });
    },

    /**
     * Changes the password for the authenticated user.
     * Requires the current password for verification.
     */
    change(userId: string, oldPassword: string, newPassword: string): Promise<void> {
        return apiClient.patch<void>(`/users/${userId}/password`, {
            old_password: oldPassword,
            new_password: newPassword,
        });
    },
};

export const itemApi = {
    currencies(base = 'RUB'): Promise<CurrencyResponse> {
        return apiClient.get(`/currencies?base=${encodeURIComponent(base)}`);
    },
    list(userId: string, kind: 'wishes' | 'expenses', base = 'RUB'): Promise<ListResponse<Item>> {
        return apiClient.get(
            `/users/${userId}/${kind}?pageSize=${PAGE_SIZE}&sort=date&dir=desc&base=${encodeURIComponent(base)}`,
        );
    },
    add(userId: string, kind: 'wishes' | 'expenses', payload: ItemPayload): Promise<{ id: string }> {
        return apiClient.post(`/users/${userId}/${kind}`, payload);
    },
    remove(userId: string, kind: 'wishes' | 'expenses', itemId: string): Promise<void> {
        return apiClient.delete(`/users/${userId}/${kind}/${itemId}`);
    },
    calculate(userId: string, base = 'RUB', tab: ExpenseTab = 'all'): Promise<CalculateResult> {
        return apiClient.get(
            `/users/${userId}/calculate?pageSize=${PAGE_SIZE}&base=${encodeURIComponent(base)}&tab=${tab}`,
        );
    },
};