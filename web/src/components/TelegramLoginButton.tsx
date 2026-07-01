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

declare global {
    interface Window {
        __tgAuthCallback?: (data: TelegramLoginData) => void;
    }
}

/**
 * Renders the official Telegram Login Widget button.
 *
 * Key implementation detail — ref pattern for onAuth:
 *   onAuth is NOT included in the useEffect dependency array.
 *   Without this, every parent re-render that produces a new onAuth function
 *   reference (e.g. App.tsx re-rendering after auth state change) triggers
 *   cleanup → container cleared → script removed before the Telegram iframe
 *   has a chance to load, so the widget never appears.
 *   Instead, we store onAuth in a ref and update it synchronously on every
 *   render. The effect re-runs only when botUsername / size / cornerRadius
 *   actually change.
 */
export function TelegramLoginButton({
                                        botUsername,
                                        onAuth,
                                        size = 'large',
                                        cornerRadius = 8,
                                    }: TelegramLoginButtonProps) {
    const containerRef = useRef<HTMLDivElement>(null);


    const onAuthRef = useRef(onAuth);
    onAuthRef.current = onAuth;

    useEffect(() => {
        if (!botUsername || !containerRef.current) return;

        window.__tgAuthCallback = (data: TelegramLoginData) => {
            onAuthRef.current(data);
        };

        containerRef.current.innerHTML = '';

        const script = document.createElement('script');
        script.src = 'https://telegram.org/js/telegram-widget.js?22';
        script.async = true;
        script.setAttribute('data-telegram-login', botUsername);
        script.setAttribute('data-size', size);
        script.setAttribute('data-radius', String(cornerRadius));
        script.setAttribute('data-onauth', '__tgAuthCallback(user)');
        script.setAttribute('data-userpic', 'false');

        containerRef.current.appendChild(script);

        return () => {

            delete window.__tgAuthCallback;
            if (containerRef.current) {
                containerRef.current.innerHTML = '';
            }
        };

    }, [botUsername, size, cornerRadius]);

    if (!botUsername) return null;

    return <div ref={containerRef}/>;
}