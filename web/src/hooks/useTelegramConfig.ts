import { useState, useEffect } from 'react';

interface AppConfig {
    telegram_bot_username: string;
}

/**
 * Fetches non-secret app configuration from /api/config once on mount.
 * Returns the Telegram bot username needed to render the Login Widget.
 * An empty string means Telegram auth is not configured on the server —
 * components should hide the Telegram button in that case.
 */
export function useTelegramConfig() {
    const [botUsername, setBotUsername] = useState('');
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        let cancelled = false;
        fetch('/api/config')
            .then((r) => r.json() as Promise<AppConfig>)
            .then((cfg) => {
                if (!cancelled) setBotUsername(cfg.telegram_bot_username ?? '');
            })
            .catch(() => {
                // Config unavailable — Telegram button stays hidden.
            })
            .finally(() => {
                if (!cancelled) setLoading(false);
            });
        return () => { cancelled = true; };
    }, []);

    return { botUsername, loading };
}