import { useRef, memo } from 'react';
import type { Equivalent } from '../../../types/api';
import { categoryEmoji, periodLabel } from '../../../utils/categories';
import { formatMoney } from '../../../utils/format';
import { LONG_PRESS_DURATION_MS } from '../constants';

interface EquivalentRowProps {
    equivalent: Equivalent;
    isSelected: boolean;
    isExcluded: boolean;
    onSelect: (title: string) => void;
    onToggleExclude: (key: string) => void;
}

export const EquivalentRow = memo(function EquivalentRow({
                                                             equivalent,
                                                             isSelected,
                                                             isExcluded,
                                                             onSelect,
                                                             onToggleExclude,
                                                         }: EquivalentRowProps) {
    const excludeKey = `${equivalent.expense_title}-${equivalent.expense_created_at}`;
    const longPressTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
    const longPressTriggered = useRef(false);

    const clearTimer = () => {
        if (longPressTimer.current) {
            clearTimeout(longPressTimer.current);
            longPressTimer.current = null;
        }
    };

    const handlePointerDown = () => {
        if (isExcluded) return;
        longPressTriggered.current = false;
        longPressTimer.current = setTimeout(() => {
            longPressTriggered.current = true;
            onToggleExclude(excludeKey);
        }, LONG_PRESS_DURATION_MS);
    };

    const handlePointerUp = () => {
        clearTimer();
        if (isExcluded && !longPressTriggered.current) {
            onToggleExclude(excludeKey);
        } else if (!isExcluded && !longPressTriggered.current) {
            onSelect(equivalent.expense_title);
        }
        longPressTriggered.current = false;
    };

    const handlePointerLeaveOrCancel = () => {
        clearTimer();
        longPressTriggered.current = false;
    };

    const pLabel = periodLabel(equivalent.period, equivalent.period_days);

    return (
        <article
            className={`calc-equiv-row${isSelected ? ' selected' : ''}${isExcluded ? ' excluded' : ''}`}
            style={{
                opacity: isExcluded ? 0.4 : 1,
                transition: 'opacity 0.15s',
                cursor: 'pointer',
                userSelect: 'none',
                background: isSelected && !isExcluded ? 'var(--paper)' : undefined,
            }}
            onPointerDown={handlePointerDown}
            onPointerUp={handlePointerUp}
            onPointerLeave={handlePointerLeaveOrCancel}
            onPointerCancel={handlePointerLeaveOrCancel}
        >
            <strong
                className="calc-equiv-count"
                style={{ color: isSelected && !isExcluded ? 'var(--orange)' : undefined }}
            >
                {equivalent.count.toLocaleString('ru-RU')}
            </strong>
            {categoryEmoji(equivalent.category) && (
                <span className="calc-equiv-cat" aria-hidden>
          {categoryEmoji(equivalent.category)}
        </span>
            )}
            <span className="calc-equiv-name">{equivalent.expense_title}</span>
            {pLabel && (
                <span className="calc-period-badge calc-period-badge--sm">{pLabel}</span>
            )}
            <small className="calc-equiv-price">
                {formatMoney(equivalent.expense_price, equivalent.expense_currency)}
            </small>
        </article>
    );
});