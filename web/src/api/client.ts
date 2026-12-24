import { IS_OFFLINE } from '../offline/mode';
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
        if (IS_OFFLINE) return requestLocal<T>(method, path, body);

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

/**
 * On-device build: the same request, answered by the in-process implementation of the API
 * instead of the network. Status codes and {error} bodies are mapped exactly like the HTTP
 * branch of ApiClient.request, so callers cannot tell the difference.
 *
 * Deliberately a module-level function (not a class method): it is only reachable through
 * `if (IS_OFFLINE)`, so the bundler drops it — and the whole on-device backend behind the
 * dynamic import — from the regular server build.
 */
async function requestLocal<T>(method: string, path: string, body?: unknown): Promise<T> {
    const { handleLocalRequest } = await import('../offline/transport');

    // Round-trip through JSON to get the same semantics as a real request body.
    const payload: unknown = body === undefined ? undefined : JSON.parse(JSON.stringify(body));
    const result = await handleLocalRequest(method, path, payload);

    if (result.status === 204) return undefined as T;
    if (result.status >= 400) {
        const message = isErrorBody(result.data)
            ? result.data.error ?? `Ошибка ${result.status}`
            : `Ошибка ${result.status}`;
        throw new ApiError(message, result.status);
    }
    return result.data as T;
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
