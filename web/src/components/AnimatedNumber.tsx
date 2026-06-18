import { useState, useRef, useEffect } from 'react';

interface AnimatedNumberProps {
    target: number;
}

export function AnimatedNumber({ target }: AnimatedNumberProps) {
    const [display, setDisplay] = useState(0);
    const frameRef = useRef<number | null>(null);

    useEffect(() => {
        const start = display;
        const duration = 200;
        const startTime = performance.now();

        const step = (now: number) => {
            const elapsed = now - startTime;
            const progress = Math.min(elapsed / duration, 1);
            const current = Math.round(start + (target - start) * progress);
            setDisplay(current);

            if (progress < 1) {
                frameRef.current = requestAnimationFrame(step);
            } else {
                setDisplay(target);
            }
        };

        frameRef.current = requestAnimationFrame(step);

        return () => {
            if (frameRef.current) cancelAnimationFrame(frameRef.current);
        };
    }, [target]);

    return <>{display.toLocaleString('ru-RU')}</>;
}