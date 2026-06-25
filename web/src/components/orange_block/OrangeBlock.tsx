import { useId } from 'react';
import type { Equivalent, Item } from '../../types/api';
import { categoryImageUrl } from '../../utils/homeDisplay';

import { OrangeGoalPanel } from './OrangeGoalPanel';
import { OrangeEquivalentPanel } from './OrangeEquivalentPanel';
import { OrangeShuffleButton } from './OrangeShuffleButton';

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
    monthsToGoal?: number | null;
    forecastState?: 'positive' | 'warning' | 'negative' | null;
    onForecastOpen: () => void;
}

const CLIP_PATH = `
M 0 1
H 0
C 0.42 1 0.46 0.78 0.50 0.50
C 0.54 0.22 0.58 0 1 0
H 1
V 1
Z
`;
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
                                monthsToGoal,
                                forecastState,
                                onForecastOpen,
                            }: OrangeBlockProps) {
    const clipId = useId();

    if (!activeWish) {
        return (
            <section className="orange-block">
                <div className="ob-empty">
                    Добавьте цель и трату, чтобы увидеть расчёт
                </div>
            </section>
        );
    }

    return (
        <section className="orange-block">
            <svg style={{ position: 'absolute', width: 0, height: 0 }} aria-hidden="true">
                <defs>
                    <clipPath id={clipId} clipPathUnits="objectBoundingBox">
                        <path d={CLIP_PATH} />
                    </clipPath>
                </defs>
            </svg>
            <div className="ob-split">
                <div className="ob-split-bg" style={{ clipPath: `url(#${clipId})` }} />

                {/* Фон категории теперь только здесь, обрезается S‑кривой */}
                {displayEquiv && (
                    <div
                        key={displayEquiv.category}
                        className="ob-category-bg"
                        aria-hidden="true"
                        style={{
                            backgroundImage: `url(${categoryImageUrl(displayEquiv.category)})`,
                            clipPath: `url(#${clipId})`,
                        }}
                    />
                )}

                <div className="ob-top-edge">
                    <div className="ob-top-left">ТВОЯ ЦЕЛЬ</div>
                    <div className="ob-top-divider" />
                    <div className="ob-top-right">ЭКВИВАЛЕНТ В ТРАТАХ</div>
                </div>

                <OrangeGoalPanel
                    displayTitle={displayTitle}
                    displayPrice={displayPrice}
                    wishDiffers={wishDiffers}
                    canRestoreWish={canRestoreWish}
                    onRestoreWish={onRestoreWish}
                    monthsToGoal={monthsToGoal}
                    forecastState={forecastState}
                    onForecastOpen={onForecastOpen}
                />

                <OrangeShuffleButton
                    canShuffle={canShuffle}
                    onShuffle={onShuffle}
                />

                <OrangeEquivalentPanel
                    displayEquiv={displayEquiv}
                    baseCurrency={baseCurrency}
                />
            </div>
        </section>
    );
}