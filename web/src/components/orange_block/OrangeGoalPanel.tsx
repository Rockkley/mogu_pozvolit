import { getWishEmoji, yearsLabel } from '../../utils/homeDisplay';

interface OrangeGoalPanelProps {
    displayTitle: string | undefined;
    displayPrice: string;
    wishDiffers: boolean;
    canRestoreWish: boolean;
    onRestoreWish: () => void;
    monthsToGoal?: number | null;
    forecastState?: 'positive' | 'warning' | 'negative' | null;
    onForecastOpen: () => void;
}

function formatBadgeText(months: number): string {
    if (months < 12) return `${months} мес.`;
    const years = Math.round(months / 12);
    return `${years} ${yearsLabel(years)}`;
}

export function OrangeGoalPanel({
                                    displayTitle,
                                    displayPrice,
                                    wishDiffers,
                                    canRestoreWish,
                                    onRestoreWish,
                                    monthsToGoal,
                                    forecastState,
                                    onForecastOpen,
                                }: OrangeGoalPanelProps) {
    // Бейдж показываем всегда, если есть состояние прогноза
    const showBadge = forecastState != null;

    // Текст бейджа
    const badgeText =
        monthsToGoal != null && monthsToGoal > 0 ? (
            <>
                {formatBadgeText(monthsToGoal)}
                <svg width="16" height="16" viewBox="0 0 16 8" style={{ marginLeft: '4px' }}>
                    <path
                        d="M4 6L8 10L12 6 "
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </svg>
            </>
        ) : (
            '—'
        );


    return (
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

            {/* Бейдж прогноза */}
            {showBadge && (
                <button
                    className={`goal-forecast-badge goal-forecast-badge--${forecastState}`}
                    type="button"
                    onClick={(e) => { e.stopPropagation(); onForecastOpen(); }}
                    title="Посмотреть детальный прогноз"
                >
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden style={{ flexShrink: 0 }}>
                        <circle cx="12" cy="12" r="10" />
                        <polyline points="12 6 12 12 16 14" />
                    </svg>
                    <span>{badgeText}</span>
                </button>
            )}
        </div>
    );
}