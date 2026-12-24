import { useCallback, useEffect, useState } from 'react';
import { apiClient } from '../api/client';
import { authApi } from '../api/services';
import { LOCAL_TOKEN, LOCAL_USER_ID } from '../offline/constants';
import { IS_OFFLINE } from '../offline/mode';
import type { AuthSession } from '../types/api';
import { storage } from '../utils/storage';

export interface UseAuthReturn {
    session: AuthSession | null;
    login: (session: AuthSession) => void;
    logout: () => Promise<void>;
    /** Synchronous local-only clear — use on session expiry (no API call). */
    clearSession: () => void;
    updateNickname: (nickname: string) => void;
}

/**
 * On-device build: there are no accounts, the one local profile is always "signed in".
 * Created once on the very first launch and persisted like a regular session, so
 * the nickname edited in Settings survives restarts.
 */
function localSession(): AuthSession | null {
    if (!IS_OFFLINE) return null;

    const session: AuthSession = { token: LOCAL_TOKEN, userId: LOCAL_USER_ID, nickname: '' };
    storage.saveSession(session);
    return session;
}

export function useAuth(): UseAuthReturn {
    const [session, setSession] = useState<AuthSession | null>(
        () => storage.readSession() ?? localSession(),
    );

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
    }, [session, clearSession]);

    // Partial update — only nickname is ever changed client-side without re-auth.
    const updateNickname = useCallback((nickname: string) => {
        storage.setNickname(nickname);
        setSession((prev) => (prev ? { ...prev, nickname } : null));
    }, []);

    return { session, login, logout, clearSession, updateNickname };
}
