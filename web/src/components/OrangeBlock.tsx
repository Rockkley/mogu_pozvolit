import { useState, useCallback } from 'react';
import type { Equivalent, Item } from '../types/api';
import { categoryEmoji } from '../utils/categories';
import { AnimatedNumber } from './AnimatedNumber';
import { useCrossfadeBackground } from '../hooks/useCrossfadeBackground';
import {
    getCountParts,
    getExpensePriceLabel,
    getWishEmoji,
    categoryImageUrl,
} from '../utils/homeDisplay';

interface OrangeBlockProps {
    activeWish: Item | null;
    baseCurrency: string | undefined;
    displayTitle: string | undefined;
    displayPrice: string;
    displayEquiv: Equivalent | undefined;
    canShuffle: boolean;
    wishDiffers: boolean;
    canRestoreWish: boolean;
    onShuffle: () => void;
    onRestoreWish: () => void;
}

export function OrangeBlock({
                                activeWish,
                                baseCurrency,
                                displayTitle,
                                displayPrice,
                                displayEquiv,
                                canShuffle,
                                wishDiffers,
                                canRestoreWish,
                                onShuffle,
                                onRestoreWish,
                            }: OrangeBlockProps) {
    // ── Стрелка ──
    const [arrowRotation, setArrowRotation] = useState(0);
    const [arrowScale, setArrowScale] = useState(1);
    const [pressed, setPressed] = useState(false);

    const handleMouseDown = () => { setArrowScale(0.8); setPressed(true); };
    const handleMouseUp = () => {
        if (!pressed) return;
        setPressed(false);
        setArrowScale(1);
        setArrowRotation((r) => r + 360);
    };
    const handleMouseLeave = (e: React.MouseEvent<HTMLButtonElement>) => {
        if (!(e.buttons & 1)) return;
        if (!pressed) return;
        setPressed(false);
        setArrowScale(1);
    };

    // ── Кроссфейд фона ──
    const bg = useCrossfadeBackground(
        !!displayEquiv,
        useCallback(() => {
            if (!displayEquiv) return '';
            return categoryImageUrl(displayEquiv.category);
        }, [displayEquiv?.category]),
    );

    return (
        <section className="orange-block">
            {activeWish ? (
                <div className="ob-split">
                    {/* Фоновые слои — в начале ob-split, чтобы позиционироваться от всего блока */}
                    {displayEquiv && (
                        <div className="ob-bg-layer">
                            <div
                                className={`ob-bg ${bg.toggle ? 'ob-bg--a' : 'ob-bg--b'} hide`}
                                style={{ backgroundImage: `url(${bg.prev ?? bg.current})` }}
                            />
                            <div
                                className={`ob-bg ${bg.toggle ? 'ob-bg--b' : 'ob-bg--a'} show`}
                                style={{ backgroundImage: `url(${bg.current})` }}
                            />
                        </div>
                    )}

                    <div className="ob-top-edge">
                        <div className="ob-top-left">ТВОЯ ЦЕЛЬ</div>
                        <div className="ob-top-divider" />
                        <div className="ob-top-right">ЭКВИВАЛЕНТ В ТРАТАХ</div>
                    </div>

                    {/* Left: Goal */}
                    <div className="ob-left">
                        <div className="ob-item-emoji" aria-hidden>
                            {getWishEmoji(displayTitle ?? '')}
                        </div>
                        <div className="ob-goal-name-wrap">
                            <span key={displayTitle ?? 'empty'} className="ob-goal-name fade-in-text">
                                {displayTitle ?? '—'}
                            </span>
                            {wishDiffers && canRestoreWish && (
                                <button
                                    className="ob-pin-btn"
                                    type="button"
                                    onClick={(e) => { e.stopPropagation(); onRestoreWish(); }}
                                    aria-label="Вернуться к выбранной цели"
                                    title="Вернуться к выбранной цели"
                                >
                                    📍
                                </button>
                            )}
                        </div>
                        <div key={displayPrice ?? 'no-price'} className="ob-goal-price counter-spin">
                            {displayPrice}
                        </div>
                        <span className="ob-price-sublabel">цель на сумму</span>
                    </div>

                    {/* Center: Shuffle button */}
                    <div className="ob-or-wrap">
                        <button
                            className="ob-or-btn"
                            type="button"
                            disabled={!canShuffle}
                            onClick={onShuffle}
                            onMouseDown={handleMouseDown}
                            onMouseUp={handleMouseUp}
                            onMouseLeave={handleMouseLeave}
                            style={{
                                '--arrow-rotate': `${arrowRotation}deg`,
                                '--arrow-scale': arrowScale,
                            } as React.CSSProperties}
                            title={canShuffle ? 'Показать другое сравнение' : undefined}
                            aria-label="Показать другое сравнение"
                        >
                            <span className="ob-or-icon">↻</span>
                            <span className="ob-or-label">или</span>
                        </button>
                    </div>

                    {/* Right: Equivalent */}
                    <div className="ob-right">
                        {displayEquiv ? (
                            <>
                                <div className="ob-item-emoji" aria-hidden>
                                    {categoryEmoji(displayEquiv.category)}
                                </div>
                                <div
                                    key={`${displayEquiv.expense_title}-${displayEquiv.count}`}
                                    className="ob-equiv-count counter-spin"
                                >
                                    <AnimatedNumber target={getCountParts(displayEquiv).numericValue} />
                                </div>
                                <span key={displayEquiv.expense_title} className="ob-equiv-label fade-in-text">
                                    {getCountParts(displayEquiv).label}
                                </span>
                                <span className="ob-equiv-price">
                                    {getExpensePriceLabel(displayEquiv, baseCurrency)}
                                </span>
                            </>
                        ) : (
                            <div className="ob-no-expense">Добавьте<br />траты для<br />расчёта</div>
                        )}
                    </div>
                </div>
            ) : (
                <div className="ob-empty">Добавьте цель и трату, чтобы увидеть расчёт</div>
            )}
        </section>
    );
}