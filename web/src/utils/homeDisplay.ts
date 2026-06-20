import type { Equivalent } from '../types/api';
import { formatMoney } from './format'; // ← исправленный путь

/** Склонение слова "год" */
export function yearsLabel(n: number): string {
    const lastTwo = n % 100;
    const lastOne = n % 10;
    if (lastTwo >= 11 && lastTwo <= 19) return 'лет';
    if (lastOne === 1) return 'год';
    if (lastOne >= 2 && lastOne <= 4) return 'года';
    return 'лет';
}

/** Компактное представление больших чисел */
export function formatLargeNumber(n: number): string {
    if (n >= 1_000_000_000) {
        const v = n / 1_000_000_000;
        return (v % 1 === 0 ? v.toFixed(0) : v.toFixed(1).replace('.', ',')) + ' млрд';
    }
    if (n >= 1_000_000) {
        const v = n / 1_000_000;
        return (v % 1 === 0 ? v.toFixed(0) : v.toFixed(1).replace('.', ',')) + ' млн';
    }
    if (n >= 1_000) {
        const v = n / 1_000;
        return (v % 1 === 0 ? v.toFixed(0) : v.toFixed(1).replace('.', ',')) + ' тыс';
    }
    return n.toLocaleString('ru-RU');
}

/** Возвращает числовое значение для счётчика и текст */
export function getCountParts(equiv: Equivalent): {
    numericValue: number;
    label: string;
    title?: string;        // отдельное название, если label не содержит его
} {
    const { count, expense_title: title, expense_kind } = equiv;

    if (expense_kind === 'recurring' && count >= 12) {
        const years = count / 12;
        if (years < 3) {
            const rounded = Math.round(years);
            return { numericValue: rounded, label: `${yearsLabel(rounded)} ${title}` };
        }
        const fullYears = Math.floor(years);
        return { numericValue: fullYears, label: `${yearsLabel(fullYears)} ${title}` };
    }

    if (count >= 1000) {
        return {
            numericValue: count,
            label: formatLargeNumber(count),   // "2,5 тыс"
            title: title,                      // "Бургер"
        };
    }

    return { numericValue: count, label: title };
}

/** Формирует описание цены за единицу траты */
export function getExpensePriceLabel(equiv: Equivalent, baseCurrency?: string): string {
    const price = equiv.expense_price_base || equiv.expense_price;
    const currency = equiv.expense_price_base
        ? (baseCurrency ?? equiv.expense_currency)
        : equiv.expense_currency;
    const formatted = formatMoney(price, currency);

    if (equiv.expense_kind === 'recurring') {
        if (equiv.period === 'weekly') return `${formatted} в неделю`;
        if (equiv.period === 'monthly') return `${formatted} в месяц`;
        if (equiv.period === 'every_n_days' && equiv.period_days)
            return `${formatted} раз в ${equiv.period_days} дн.`;
        return `${formatted} (регулярная)`;
    }
    return `${formatted} за 1 шт`;
}

/** Подбирает эмодзи по ключевым словам в названии желания */
export function getWishEmoji(title: string): string {
    const t = title.toLowerCase();
    if (/машин|автомобил|авто\b/.test(t)) return '🚗';
    if (/телефон|смартфон|iphone|samsung|xiaomi/.test(t)) return '📱';
    if (/ноутбук|laptop|macbook/.test(t)) return '💻';
    if (/отпуск|путешест|поездк|тур\b/.test(t)) return '✈️';
    if (/велосипед/.test(t)) return '🚲';
    if (/дом\b|квартир/.test(t)) return '🏠';
    if (/часы\b/.test(t)) return '⌚';
    if (/книг\b/.test(t)) return '📚';
    if (/диван|кровать|мебел/.test(t)) return '🛋️';
    if (/гитар|пианин/.test(t)) return '🎸';
    if (/кольц|украшен/.test(t)) return '💍';
    if (/собак|кот\b|питомец/.test(t)) return '🐾';
    if (/игр|консол|приставк/.test(t)) return '🎮';
    if (/камер|фотоаппарат/.test(t)) return '📷';
    if (/телевизор/.test(t)) return '📺';
    return '⭐';
}

/** URL изображения категории, работает и в dev (base='/'), и в prod (base='/static/'). */
export function categoryImageUrl(category: string): string {
    return `${import.meta.env.BASE_URL}categories/${category}.webp`;
}