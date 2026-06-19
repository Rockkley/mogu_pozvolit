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

    const countParts = getCountParts(displayEquiv);

    return (
        <div className="ob-right">
            {/* Фон – key гарантирует перезапуск анимации */}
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
            <div className="ob-equiv-count">
                <AnimatedNumber target={countParts.numericValue} />
            </div>
            <span className="ob-equiv-label">
                {countParts.label}
            </span>
            <span className="ob-equiv-price">
                {getExpensePriceLabel(displayEquiv, baseCurrency)}
            </span>
        </div>
    );
}