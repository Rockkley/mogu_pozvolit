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
 * - onAuth is kept in a ref (NOT in the effect's deps array). If onAuth were a
 *   dep, every parent re-render producing a new function reference would tear
 *   down and rebuild the widget — each rebuild re-injects the widget's inline
 *   callback-stub script, which is what caused duplicate CSP violations.
 * - Cleans up both the container and the global on unmount.
 * - Returns null when botUsername is empty — graceful degradation when
 *   TELEGRAM_BOT_USERNAME is not configured on the server.
 */
export function TelegramLoginButton({
                                        botUsername,
                                        onAuth,
                                        size = 'large',
                                        cornerRadius = 8,
                                    }: TelegramLoginButtonProps) {
    const containerRef = useRef<HTMLDivElement>(null);

    // Always points at the latest onAuth without being a dependency of the
    // effect below — see notes above.
    const onAuthRef = useRef(onAuth);
    onAuthRef.current = onAuth;

    useEffect(() => {
        if (!botUsername || !containerRef.current) return;

        // Register the global callback BEFORE appending the script so it's
        // available when the widget initialises.
        window.__tgAuthCallback = (data: TelegramLoginData) => onAuthRef.current(data);

        // Clear any previously injected widget (relevant on botUsername/size changes).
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
            // Clean up on unmount / botUsername change.
            delete window.__tgAuthCallback;
            if (containerRef.current) {
                containerRef.current.innerHTML = '';
            }
        };
    }, [botUsername, size, cornerRadius]); // onAuth intentionally excluded — see onAuthRef above

    if (!botUsername) return null;

    return <div ref={containerRef} />;
}