import type { Equivalent, Item } from '../../types/api';
import { categoryImageUrl } from '../../utils/homeDisplay';
import { useCrossfadeBackground } from '../../hooks/useCrossfadeBackground';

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
    const bgUrl = displayEquiv
        ? categoryImageUrl(displayEquiv.category)
        : null;

    const bg = useCrossfadeBackground(!!displayEquiv, bgUrl);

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
            <div className="ob-split">
                {displayEquiv && (
                    <div className="ob-bg-layer">
                        <div
                            className="ob-bg hide"
                            style={{ backgroundImage: `url(${bg.prev ?? bg.current})` }}
                        />
                        <div
                            className="ob-bg show"
                            style={{ backgroundImage: `url(${bg.current})` }}
                        />
                    </div>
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