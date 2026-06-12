import { categoryEmoji, periodLabel } from '../../../utils/categories';
import type { Equivalent } from '../../../types/api';

interface BestEquivalentProps {
    equivalent: Equivalent;
}

export function BestEquivalent({ equivalent }: BestEquivalentProps) {
    const emoji = categoryEmoji(equivalent.category);
    const pLabel = periodLabel(equivalent.period, equivalent.period_days);
    return (
        <>
            <div className="calc-count">{equivalent.count.toLocaleString('ru-RU')}</div>
            <div className="calc-expense-name">
                {emoji && <span className="calc-cat-emoji">{emoji}</span>}
                {equivalent.expense_title}
                {pLabel && <span className="calc-period-badge">{pLabel}</span>}
            </div>
        </>
    );
}