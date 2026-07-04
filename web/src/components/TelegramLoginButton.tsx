import type React from 'react';
import { useCallback, useEffect, useRef, useState } from 'react';

export interface TelegramLoginData {
    id: number;
    first_name: string;
    last_name?: string;
    username?: string;
    photo_url?: string;
    auth_date: number;
    hash: string;
}

interface TelegramLoginButtonProps {
    /** Numeric bot ID (not the secret token). Widget won't render if empty. */
    botId: string;
    /** Called with signed Telegram data after the user authorises. */
    onAuth: (data: TelegramLoginData) => void;
    size?: 'large' | 'medium' | 'small';
    /** Corner radius of the button in px. */
    cornerRadius?: number;
}

// Once loaded, telegram-widget.js exposes window.Telegram.Login.auth().
// This is the JS-SDK entry point used to trigger the OAuth popup from an
// arbitrary element, as opposed to the auto-rendered iframe widget driven by
// data-telegram-login/data-onauth attributes.
//
// Why this instead of the classic data-onauth="fn(user)" attribute:
//   - data-onauth makes the widget inject an inline callback-stub <script>,
//     which needs a sha256 hash allowlisted in CSP script-src.
//   - Internally, the widget also eval()s the data-onauth string to resolve
//     it to a callable, which needs 'unsafe-eval' in CSP script-src.
// Calling Telegram.Login.auth() directly with a real function reference
// avoids both — script-src only needs 'self' and https://telegram.org.
declare global {
    interface Window {
        Telegram?: {
            Login: {
                auth: (
                    options: { bot_id: number; request_access?: boolean },
                    callback: (data: TelegramLoginData | false) => void,
                ) => void;
            };
        };
    }
}

const WIDGET_SCRIPT_SRC = 'https://telegram.org/js/telegram-widget.js?22';

// Module-level singleton: if more than one TelegramLoginButton mounts over
// the app's lifetime (auth screen, later settings screen), they share a
// single script load instead of each injecting/loading it independently.
let widgetScriptPromise: Promise<void> | null = null;

function loadTelegramWidgetScript(): Promise<void> {
    if (typeof window !== 'undefined' && window.Telegram?.Login) {
        return Promise.resolve();
    }
    if (widgetScriptPromise) return widgetScriptPromise;

    widgetScriptPromise = new Promise((resolve, reject) => {
        const existing = document.querySelector<HTMLScriptElement>(
            `script[src="${WIDGET_SCRIPT_SRC}"]`,
        );
        if (existing) {
            existing.addEventListener('load', () => resolve());
            existing.addEventListener('error', () => reject(new Error('telegram widget script failed to load')));
            return;
        }

        const script = document.createElement('script');
        script.src = WIDGET_SCRIPT_SRC;
        script.async = true;
        script.onload = () => resolve();
        script.onerror = () => reject(new Error('telegram widget script failed to load'));
        document.head.appendChild(script);
    });

    return widgetScriptPromise;
}

const SIZE_STYLES: Record<NonNullable<TelegramLoginButtonProps['size']>, React.CSSProperties> = {
    large: { padding: '13px 24px', fontSize: 15 },
    medium: { padding: '10px 20px', fontSize: 14 },
    small: { padding: '7px 16px', fontSize: 13 },
};

/**
 * Renders a custom "Log in with Telegram" button that triggers the official
 * OAuth flow via the Telegram.Login.auth() JS SDK.
 *
 * Implementation notes:
 * - onAuth is kept in a ref so parent re-renders (new function identity on
 *   every render) don't need to re-run the script-loading effect.
 * - Telegram.Login.auth() is called synchronously inside the click handler,
 *   with no awaits before it — Telegram's docs warn that calling it after an
 *   async gap can cause the browser to block the popup. botId is already
 *   loaded (ready === true) by the time the button is clickable, so this
 *   constraint holds.
 * - The callback receives `false` when the user cancels or the popup fails;
 *   that case is silently ignored rather than forwarded to onAuth, since
 *   onAuth's type assumes a valid payload.
 * - If window.Telegram.Login.auth never becomes available (script blocked,
 *   Telegram changes the API), the button hides itself (failed state)
 *   instead of rendering something non-functional.
 * - Returns null when botId is empty — graceful degradation when
 *   TELEGRAM_BOT_TOKEN is not configured on the server.
 */
export function TelegramLoginButton({
                                        botId,
                                        onAuth,
                                        size = "medium",
                                        cornerRadius = 99,
                                    }: TelegramLoginButtonProps) {
    const [ready, setReady] = useState(false);
    const [failed, setFailed] = useState(false);

    const onAuthRef = useRef(onAuth);
    onAuthRef.current = onAuth;

    useEffect(() => {
        if (!botId) return;
        let cancelled = false;

        loadTelegramWidgetScript()
            .then(() => {
                if (cancelled) return;
                if (typeof window.Telegram?.Login?.auth === 'function') {
                    setReady(true);
                } else {
                    setFailed(true);
                }
            })
            .catch(() => {
                if (!cancelled) setFailed(true);
            });

        return () => {
            cancelled = true;
        };
    }, [botId]);

    const handleClick = useCallback(() => {
        if (!ready || !botId) return;
        const login = window.Telegram?.Login;
        if (!login || typeof login.auth !== 'function') return;

        login.auth({ bot_id: Number(botId) }, (data) => {
            if (!data) return; // user cancelled or the popup failed
            onAuthRef.current(data);
        });
    }, [ready, botId]);

    if (!botId || failed) return null;

    return (
        <button
            type="button"
            onClick={handleClick}
            disabled={!ready}
            aria-label="Войти через Telegram"
            style={{
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                gap: 8,
                border: 0,
                borderRadius: cornerRadius,
                background: '#229ED9',
                color: '#fff',
                fontWeight: 800,
                fontFamily: 'inherit',
                cursor: ready ? 'pointer' : 'default',
                opacity: ready ? 1 : 0.6,
                transition: 'opacity .15s',
                ...SIZE_STYLES[size],
            }}
        >
            <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden focusable="false" fill="#fff">
                <path d="M2 21 23 12 2 3v7l15 2-15 2z" />
            </svg>
            Войти через Telegram
        </button>

    );
}