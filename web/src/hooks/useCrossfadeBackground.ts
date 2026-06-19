import { useEffect, useState } from 'react';

export function useCrossfadeBackground(
    active: boolean,
    url: string | null,
): {
    prev: string | null;
    current: string | null;
    toggle: boolean;
} {
    const [bg, setBg] = useState({
        prev: null as string | null,
        current: null as string | null,
        toggle: false,
    });

    useEffect(() => {
        if (!active || !url) return;

        setBg(prev => {
            if (prev.current === url) {
                return prev;
            }

            return {
                prev: prev.current,
                current: url,
                toggle: !prev.toggle,
            };
        });
    }, [active, url]);

    return bg;
}