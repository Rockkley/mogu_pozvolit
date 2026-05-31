import { useCallback, useEffect, useState } from 'react';
import { apiClient } from '../api/client';
import { authApi } from '../api/services';
import type { AuthSession } from '../types/api';
import { storage } from '../utils/storage';

export interface UseAuthReturn {
    session: AuthSession | null;
    login: (session: AuthSession) => void;
    logout: () => Promise<void>;
    /** Synchronous local-only clear — use on session expiry (no API call). */
    clearSession: () => void;
    updateFirstName: (firstName: string) => void;
}

export function useAuth(): UseAuthReturn {
    const [session, setSession] = useState<AuthSession | null>(() => storage.readSession());

    // Keep apiClient token in sync whenever session changes.
    useEffect(() => {
        apiClient.setToken(session?.token ?? '');
    }, [session?.token]);

    const clearSession = useCallback(() => {
        apiClient.setToken('');
        storage.clearSession();
        setSession(null);
    }, []);

    const login = useCallback((nextSession: AuthSession) => {
        storage.saveSession(nextSession);
        apiClient.setToken(nextSession.token);
        setSession(nextSession);
    }, []);

    // User-initiated logout: tries POST /logout, ignores 401 (already expired).
    const logout = useCallback(async () => {
        try {
            if (session?.token) await authApi.logout();
        } catch {
            // Idempotent: local session is cleared regardless of server response.
        }
        clearSession();
    }, [session?.token, clearSession]);

    // Partial update — only firstName is ever changed client-side without re-auth.
    const updateFirstName = useCallback((firstName: string) => {
        storage.setFirstName(firstName);
        setSession((prev) => (prev ? { ...prev, firstName } : null));
    }, []);

    return { session, login, logout, clearSession, updateFirstName };
}