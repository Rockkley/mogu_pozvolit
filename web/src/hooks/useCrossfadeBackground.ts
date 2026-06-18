import { useState, useEffect } from 'react';

export function useCrossfadeBackground(
    active: boolean,
    getUrl: () => string,
): { prev: string | null; current: string | null; toggle: boolean } {
    const [bg, setBg] = useState({
        prev: null as string | null,
        current: null as string | null,
        toggle: false,
    });

    useEffect(() => {
        if (!active) return;

        const nextUrl = getUrl();

        setBg(prev => {
            // ничего не поменялось
            if (prev.current === nextUrl) {
                return prev;
            }

            return {
                prev: prev.current,
                current: nextUrl,
                toggle: !prev.toggle,
            };
        });
    }, [active, getUrl]);

    return bg;
}