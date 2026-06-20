import type { Equivalent } from '../../types/api';
import { categoryEmoji } from '../../utils/categories';
import { AnimatedNumber } from '../AnimatedNumber';
import {
    getCountParts,
    getExpensePriceLabel,
    categoryImageUrl,
} from '../../utils/homeDisplay';

interface Props {
    displayEquiv?: Equivalent;
    baseCurrency?: string;
}

export function OrangeEquivalentPanel({
                                          displayEquiv,
                                          baseCurrency,
                                      }: Props) {
    if (!displayEquiv) {
        return (
            <div className="ob-right">
                <div className="ob-no-expense">
                    Добавьте<br />траты для<br />расчёта
                </div>
            </div>
        );
    }

    const { numericValue, label, title, format } = getCountParts(displayEquiv);

    return (
        <div className="ob-right has-emoji">
            <div
                key={displayEquiv.category}
                className="ob-category-bg"
                aria-hidden="true"
                style={{
                    backgroundImage: `url(${categoryImageUrl(displayEquiv.category)})`,
                }}
            />

            <div className="ob-item-emoji" aria-hidden>
                {categoryEmoji(displayEquiv.category)}
            </div>

            {/* Первая строка: число + подпись (склонение / "шт." / компактное значение) */}
            <div className="ob-equiv-count">
                <AnimatedNumber target={numericValue} format={format} />
                {label && (
                    <span className="ob-equiv-label ob-equiv-label--inline">
                        {' '}{label}
                    </span>
                )}
            </div>

            {/* Вторая строка: название траты (если отделено) */}
            {title && (
                <span className="ob-equiv-label">
                    {title}
                </span>
            )}

            {/* Цена */}
            <span className="ob-equiv-price">
                {getExpensePriceLabel(displayEquiv, baseCurrency)}
            </span>
        </div>
    );
}