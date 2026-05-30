import { apiClient } from './client';
import type { AuthSession, CalculateResult, CurrencyResponse, Item, ListResponse, UserProfile } from '../types/api';

export interface RegisterPayload {
    firstName: string;
    secondName: string;
    email: string;
    password: string;
}

export interface ItemPayload {
    title: string;
    price: number;
    currency: string;
}

interface LoginResponse {
    token: string;
    user_id: string;
    first_name: string;
}

export const authApi = {
    async login(email: string, password: string): Promise<AuthSession> {
        const data = await apiClient.post<LoginResponse>('/login', { email, password });
        return { token: data.token, userId: data.user_id, firstName: data.first_name ?? '' };
    },
    register(payload: RegisterPayload): Promise<{ id: string }> {
        return apiClient.post('/register', payload);
    },
    logout(): Promise<void> {
        return apiClient.post('/logout');
    },
};

export const userApi = {
    profile(userId: string): Promise<UserProfile> {
        return apiClient.get(`/users/${userId}/`);
    },
    update(userId: string, payload: Partial<{ first_name: string; second_name: string; email: string }>): Promise<void> {
        return apiClient.patch(`/users/${userId}/`, payload);
    },
};

export const itemApi = {
    currencies(base = 'RUB'): Promise<CurrencyResponse> {
        return apiClient.get(`/currencies?base=${encodeURIComponent(base)}`);
    },
    list(userId: string, kind: 'wishes' | 'expenses', base = 'RUB'): Promise<ListResponse<Item>> {
        return apiClient.get(`/users/${userId}/${kind}?pageSize=100&sort=date&dir=desc&base=${encodeURIComponent(base)}`);
    },
    add(userId: string, kind: 'wishes' | 'expenses', payload: ItemPayload): Promise<{ id: string }> {
        return apiClient.post(`/users/${userId}/${kind}`, payload);
    },
    remove(userId: string, kind: 'wishes' | 'expenses', itemId: string): Promise<void> {
        return apiClient.delete(`/users/${userId}/${kind}/${itemId}`);
    },
    calculate(userId: string, base = 'RUB'): Promise<CalculateResult> {
        return apiClient.get(`/users/${userId}/calculate?pageSize=100&base=${encodeURIComponent(base)}`);
    },
};
