import type { Equivalent } from '../../types/api';
import { categoryEmoji } from '../../utils/categories';
import { AnimatedNumber } from '../AnimatedNumber';
import {
    getCountParts,
    getExpensePriceLabel,
    categoryImageUrl,
    formatLargeNumber,
} from '../../utils/homeDisplay';

interface Props {
    displayEquiv?: Equivalent;
    baseCurrency?: string;
}

export function OrangeEquivalentPanel({ displayEquiv, baseCurrency }: Props) {
    if (!displayEquiv) {
        return (
            <div className="ob-right">
                <div className="ob-no-expense">Добавьте<br />траты для<br />расчёта</div>
            </div>
        );
    }

    const { numericValue, label, title } = getCountParts(displayEquiv);

    // Для чисел >= 1000 используем форматирование, иначе стандартное
    const format = numericValue >= 1000 ? formatLargeNumber : undefined;

    return (
        <div className="ob-right has-emoji">
            <div key={displayEquiv.category} className="ob-category-bg"
                 style={{ backgroundImage: `url(${categoryImageUrl(displayEquiv.category)})` }} />

            <div className="ob-item-emoji">{categoryEmoji(displayEquiv.category)}</div>

            {/* Первая строка: анимированное число с суффиксом */}
            <div className="ob-equiv-count">
                <AnimatedNumber target={numericValue} format={format} />
            </div>

            {/* Вторая строка: название траты */}
            <span className="ob-equiv-label">
                {title ?? label}
            </span>

            <span className="ob-equiv-price">
                {getExpensePriceLabel(displayEquiv, baseCurrency)}
            </span>
        </div>
    );
}