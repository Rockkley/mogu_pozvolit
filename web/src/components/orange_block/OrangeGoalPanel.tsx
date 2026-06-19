import { getWishEmoji } from '../../utils/homeDisplay';

interface Props {
    displayTitle?: string;
    displayPrice: string;
    wishDiffers: boolean;
    canRestoreWish: boolean;
    onRestoreWish: () => void;
}

export function OrangeGoalPanel({
                                    displayTitle,
                                    displayPrice,
                                    wishDiffers,
                                    canRestoreWish,
                                    onRestoreWish,
                                }: Props) {
    return (
        <div className="ob-left">
            <div className="ob-item-emoji" aria-hidden>
                {getWishEmoji(displayTitle ?? '')}
            </div>

            <div className="ob-goal-name-wrap">
                <span className="ob-goal-name">
                    {displayTitle ?? '—'}
                </span>

                {wishDiffers && canRestoreWish && (
                    <button
                        className="ob-pin-btn"
                        onClick={(e) => {
                            e.stopPropagation();
                            onRestoreWish();
                        }}
                    >
                        📍
                    </button>
                )}
            </div>

            <div className="ob-goal-price">
                {displayPrice}
            </div>

            <span className="ob-price-sublabel">
                цель на сумму
            </span>
        </div>
    );
}