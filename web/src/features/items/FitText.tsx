import { useRef, useLayoutEffect } from 'react';

interface FitTextProps {
    text: string;
    className?: string;
    minFontSize?: number;
    maxFontSize?: number;
}

export function FitText({
                            text,
                            className,
                            minFontSize = 14,
                            maxFontSize = 26,
                        }: FitTextProps) {
    const ref = useRef<HTMLSpanElement>(null);

    useLayoutEffect(() => {
        const el = ref.current;
        if (!el) return;

        // Сбрасываем на максимум, чтобы измерить реальную ширину
        el.style.fontSize = `${maxFontSize}px`;
        let size = maxFontSize;

        // Пока текст шире контейнера – уменьшаем шрифт
        while (el.scrollWidth > el.offsetWidth && size > minFontSize) {
            size -= 1;
            el.style.fontSize = `${size}px`;
        }
    }, [text, maxFontSize, minFontSize]);

    return (
        <span
            ref={ref}
            className={className}
            style={{
                whiteSpace: 'nowrap',
                overflow: 'hidden',
                maxWidth: '100%',
                display: 'inline-block',  // чтобы ширина определялась родителем
                fontSize: maxFontSize,    // начальное значение (переопределяется в эффекте)
            }}
        >
            {text}
        </span>
    );
}