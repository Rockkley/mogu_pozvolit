import { useState, useRef, useEffect } from 'react';

interface AnimatedNumberProps {
    target: number;
    format?: (n: number) => string;
}

export function AnimatedNumber({ target, format }: AnimatedNumberProps) {
    const [display, setDisplay] = useState(target);
    const prevTargetRef = useRef(target);
    const frameRef = useRef<number | null>(null);

    useEffect(() => {
        if (target === prevTargetRef.current) return;
        prevTargetRef.current = target;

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

    const text = format ? format(display) : display.toLocaleString('ru-RU');
    return <>{text}</>;
}