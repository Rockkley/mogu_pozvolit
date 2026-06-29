import { useEffect, useRef } from 'react';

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
    /** Public bot @username (without "@"). Widget won't render if empty. */
    botUsername: string;
    /** Called with signed Telegram data after the user authorises. */
    onAuth: (data: TelegramLoginData) => void;
    size?: 'large' | 'medium' | 'small';
    /** Corner radius of the button in px. Telegram default is 20. */
    cornerRadius?: number;
}

// The Telegram Login Widget calls a global function by name.
// We use a stable name to avoid collisions between multiple widget instances
// (e.g. auth screen + settings screen).
declare global {
    interface Window {
        __tgAuthCallback?: (data: TelegramLoginData) => void;
    }
}

/**
 * Renders the official Telegram Login Widget button.
 *
 * Implementation notes:
 * - Injects the widget <script> into a ref'd <div> via useEffect.
 * - Registers `window.__tgAuthCallback` as the global onAuth handler;
 *   Telegram calls it when the user completes authorisation.
 * - Cleans up both the container and the global on unmount so remounting
 *   (e.g. switching tabs in settings) doesn't leave stale state.
 * - Returns null when botUsername is empty — this is the graceful-degradation
 *   path when the server has no TELEGRAM_BOT_USERNAME configured.
 */
export function TelegramLoginButton({
                                        botUsername,
                                        onAuth,
                                        size = 'large',
                                        cornerRadius = 8,
                                    }: TelegramLoginButtonProps) {
    const containerRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!botUsername || !containerRef.current) return;

        // Register the global callback the widget will call.
        window.__tgAuthCallback = onAuth;

        // Clear any previously injected widget (important on re-renders).
        containerRef.current.innerHTML = '';

        const script = document.createElement('script');
        script.src = 'https://telegram.org/js/telegram-widget.js?22';
        script.async = true;
        script.setAttribute('data-telegram-login', botUsername);
        script.setAttribute('data-size', size);
        script.setAttribute('data-radius', String(cornerRadius));
        script.setAttribute('data-onauth', '__tgAuthCallback(user)');
        // data-userpic="false" avoids loading avatar images and keeps the CSP simple.
        script.setAttribute('data-userpic', 'false');

        containerRef.current.appendChild(script);

        return () => {
            // Clean up on unmount / dependency change.
            delete window.__tgAuthCallback;
            if (containerRef.current) {
                containerRef.current.innerHTML = '';
            }
        };
    }, [botUsername, onAuth, size, cornerRadius]);

    if (!botUsername) return null;

    return <div ref={containerRef} />;
}