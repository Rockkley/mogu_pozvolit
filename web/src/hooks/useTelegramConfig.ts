import { useState, useEffect } from 'react';

interface AppConfig {
    telegram_bot_username: string;
    telegram_bot_id: string;
}

/**
 * Fetches non-secret app configuration from /api/config once on mount.
 * Returns the Telegram bot username (display only) and the numeric bot ID
 * required by the Telegram.Login.auth() JS SDK call. An empty botId means
 * Telegram auth is not configured on the server — components should hide
 * the Telegram button in that case.
 */
export function useTelegramConfig() {
    const [botUsername, setBotUsername] = useState('');
    const [botId, setBotId] = useState('');
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        let cancelled = false;
        fetch('/api/config')
            .then((r) => r.json() as Promise<AppConfig>)
            .then((cfg) => {
                if (cancelled) return;
                setBotUsername(cfg.telegram_bot_username ?? '');
                setBotId(cfg.telegram_bot_id ?? '');
            })
            .catch(() => {
                // Config unavailable — Telegram button stays hidden.
            })
            .finally(() => {
                if (!cancelled) setLoading(false);
            });
        return () => { cancelled = true; };
    }, []);

    return { botUsername, botId, loading };
}