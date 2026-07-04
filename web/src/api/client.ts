import type { ApiErrorBody } from '../types/api';

export class ApiError extends Error {
    constructor(message: string, public readonly status: number) {
        super(message);
        this.name = 'ApiError';
    }
}

export type SessionExpiredHandler = () => void;

export class ApiClient {
    private token = '';
    private onSessionExpired: SessionExpiredHandler = () => undefined;

    setToken(token: string): void {
        this.token = token;
    }

    setSessionExpiredHandler(handler: SessionExpiredHandler): void {
        this.onSessionExpired = handler;
    }

    async get<T>(path: string): Promise<T> {
        return this.request<T>('GET', path);
    }

    async post<T>(path: string, body?: unknown): Promise<T> {
        return this.request<T>('POST', path, body);
    }

    async patch<T>(path: string, body?: unknown): Promise<T> {
        return this.request<T>('PATCH', path, body);
    }

    /** body is optional — pass it when the DELETE needs to carry data (e.g. credentials to set atomically with the deletion). */
    async delete(path: string, body?: unknown): Promise<void> {
        await this.request<void>('DELETE', path, body);
    }

    private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
        const headers = new Headers({ Accept: 'application/json' });
        if (body !== undefined) headers.set('Content-Type', 'application/json');
        if (this.token) headers.set('Authorization', `Bearer ${this.token}`);

        let response: Response;
        try {
            response = await fetch(`/api${path}`, {
                method,
                headers,
                body: body === undefined ? undefined : JSON.stringify(body),
                credentials: 'same-origin',
            });
        } catch {
            throw new ApiError('Нет соединения с сервером', 0);
        }

        if (response.status === 401) {
            this.onSessionExpired();
            throw new ApiError('Сессия истекла. Войдите снова.', 401);
        }
        if (response.status === 204) return undefined as T;

        const data = await safeJson<ApiErrorBody | T>(response);
        if (!response.ok) {
            const message = isErrorBody(data) ? data.error ?? `Ошибка ${response.status}` : `Ошибка ${response.status}`;
            throw new ApiError(message, response.status);
        }
        return data as T;
    }
}

const safeJson = async <T>(response: Response): Promise<T | null> => {
    try {
        return (await response.json()) as T;
    } catch {
        return null;
    }
};

const isErrorBody = (value: unknown): value is ApiErrorBody =>
    typeof value === 'object' && value !== null && 'error' in value;

export const apiClient = new ApiClient();