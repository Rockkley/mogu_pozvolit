import type { ExpenseCategory, ExpenseKind, RecurringPeriod } from '../types/api';

// ── Category metadata ─────────────────────────────────────────────────────────

export interface CategoryMeta {
    label: string;
    emoji: string;
    kind: ExpenseKind;
}

export const CATEGORY_META: Record<string, CategoryMeta> = {
    // One-time
    food:          { label: 'Еда и напитки',     emoji: '🍔', kind: 'one_time' },
    transport:     { label: 'Транспорт',          emoji: '🚌', kind: 'one_time' },
    clothing:      { label: 'Одежда и обувь',    emoji: '👗', kind: 'one_time' },
    entertainment: { label: 'Развлечения',        emoji: '🎬', kind: 'one_time' },
    health:        { label: 'Здоровье',           emoji: '💊', kind: 'one_time' },
    gifts:         { label: 'Подарки',            emoji: '🎁', kind: 'one_time' },
    animals:         { label: 'Животные',            emoji: '🐓', kind: 'one_time' },
    // Recurring
    loan:          { label: 'Кредит / ипотека',   emoji: '🏦', kind: 'recurring' },
    subscription:  { label: 'Подписки',           emoji: '📱', kind: 'recurring' },
    utilities:     { label: 'ЖКХ',               emoji: '💡', kind: 'recurring' },
    internet:      { label: 'Интернет / связь',   emoji: '🌐', kind: 'recurring' },
    rent:          { label: 'Аренда',             emoji: '🏠', kind: 'recurring' },
    insurance:     { label: 'Страховка',          emoji: '🛡️', kind: 'recurring' },
    gym:           { label: 'Спортзал / секции',  emoji: '🏋️', kind: 'recurring' },
    education:     { label: 'Образование',        emoji: '📚', kind: 'recurring' },
    other:         { label: 'Другое',             emoji: '📦', kind: 'one_time' },
};

export const ONE_TIME_CATEGORIES: ExpenseCategory[] = [
    'food', 'transport', 'clothing', 'entertainment', 'health', 'gifts', 'animals', 'other',
];

export const RECURRING_CATEGORIES: ExpenseCategory[] = [
    'loan', 'subscription', 'utilities', 'internet', 'rent', 'insurance', 'gym', 'education', 'other',
];

export function categoryLabel(cat: string): string {
    return CATEGORY_META[cat]?.label ?? cat;
}

export function categoryEmoji(cat: string): string {
    return CATEGORY_META[cat]?.emoji ?? '';
}

// ── Period helpers ────────────────────────────────────────────────────────────

export interface PeriodOption {
    value: RecurringPeriod;
    label: string;
    needsDays: boolean;
}

export const PERIOD_OPTIONS: PeriodOption[] = [
    { value: 'monthly',       label: 'Раз в месяц',   needsDays: false },
    { value: 'weekly',        label: 'Раз в неделю',  needsDays: false },
    { value: 'every_n_days',  label: 'Каждые N дней', needsDays: true  },
];

export function periodLabel(period: RecurringPeriod, periodDays?: number): string {
    switch (period) {
        case 'monthly':       return ' в месяц';
        case 'weekly':        return ' в неделю';
        case 'every_n_days':  return periodDays ? ` каждые ${periodDays} дн.` : 'по расписанию';
        default:              return '';
    }
}