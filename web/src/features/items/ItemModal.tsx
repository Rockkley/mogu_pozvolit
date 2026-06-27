import { useState } from 'react';
import type React from 'react';
import type { ExpenseCategory, ExpenseKind, Item, ItemKind, RecurringPeriod } from '../../types/api';
import type { ItemPayload } from '../../api/services';
import {
    categoryLabel,
    ONE_TIME_CATEGORIES,
    PERIOD_OPTIONS,
    RECURRING_CATEGORIES,
} from '../../utils/categories';
import { formatPriceInput, parsePriceInput } from '../../utils/price';

// ── Списки примеров для подстановки в placeholder
const WISH_PLACEHOLDERS = [
    'велосипед',
    'отпуск',
    'курс',
    'диван',
    'игровая приставка',
    'смартфон',
    'автомобиль',
    'гитара',
    'нимбус 3000'
];

const EXPENSE_PLACEHOLDERS = [
    'оверпрайс кофе',
    'подписка',
    'проездной',
    'ужин в ресторане',
    'стрижка',
    'интернет',
    'бургер',
    'такси',
    'таблетки'
];

function randomPlaceholder(list: string[]): string {
    return list[Math.floor(Math.random() * list.length)];
}

// ── Константы ограничений ─────────────────────────────────────────────────
const TITLE_MAX_LENGTH = 31;
const PRICE_MAX_LENGTH = 12;         // символов в поле ввода
const PRICE_MAX_VALUE = 1_000_000_000_000; // 10^12 (один триллион)
const PRICE_MIN_VALUE = 0;

interface ItemModalProps {
    kind: ItemKind;
    item?: Item;
    currencies: string[];
    defaultCurrency: string;
    pending: boolean;
    onClose: () => void;
    onSubmit: (payload: ItemPayload) => void;
}

export function ItemModal({
                              kind,
                              item,
                              currencies,
                              defaultCurrency,
                              pending,
                              onClose,
                              onSubmit,
                          }: ItemModalProps) {
    const isExpense = kind === 'expense';

    const dialogTitle = item
        ? `Редактировать ${isExpense ? 'трату' : 'цель'}`
        : `Добавить ${isExpense ? 'трату' : 'цель'}`;

    const [titleText, setTitleText] = useState(item?.title ?? '');
    const [priceText, setPriceText] = useState(() => formatPriceInput(item?.price));
    const [selectedCurrency, setSelectedCurrency] = useState(item?.currency ?? defaultCurrency);

    const [expenseKind, setExpenseKind] = useState<ExpenseKind>(() =>
        isExpense ? ((item?.expense_kind as ExpenseKind) || 'one_time') : '',
    );
    const [category, setCategory] = useState<ExpenseCategory>(
        () => (item?.category as ExpenseCategory) || '',
    );
    const [period, setPeriod] = useState<RecurringPeriod>(
        () => (item?.period as RecurringPeriod) || 'monthly',
    );
    const [periodDaysText, setPeriodDaysText] = useState(
        () => (item?.period_days ? String(item.period_days) : ''),
    );

    const [placeholder] = useState(() => {
        const base = randomPlaceholder(isExpense ? EXPENSE_PLACEHOLDERS : WISH_PLACEHOLDERS);
        return `Например, ${base}`;
    });

    const categories = expenseKind === 'recurring' ? RECURRING_CATEGORIES : ONE_TIME_CATEGORIES;

    const handleKindChange = (k: ExpenseKind) => {
        setExpenseKind(k);
        setCategory('');
    };

    // ── Валидация ──────────────────────────────────────────────────────────
    const titleTooLong = titleText.length > TITLE_MAX_LENGTH;
    const priceTooLong = priceText.length > PRICE_MAX_LENGTH;
    const priceValue = parsePriceInput(priceText);
    const priceOutOfRange = priceValue < PRICE_MIN_VALUE || priceValue > PRICE_MAX_VALUE;
    const priceValid = !priceTooLong && !priceOutOfRange && priceText.trim().length > 0;

    const formValid = titleText.trim().length > 0 && !titleTooLong && priceValid;

    const handlePriceChange = (value: string) => {
        const formatted = formatPriceInput(value);
        if (formatted.length <= PRICE_MAX_LENGTH) {
            setPriceText(formatted);
        }
    };

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        if (!formValid || pending) return;

        const payload: ItemPayload = {
            title: titleText.trim(),
            price: priceValue,
            currency: selectedCurrency,
        };
        if (isExpense) {
            payload.expense_kind = expenseKind;
            payload.category = category;
            if (expenseKind === 'recurring') {
                payload.period = period;
                if (period === 'every_n_days') {
                    payload.period_days = parseInt(periodDaysText, 10) || 1;
                }
            }
        }
        onSubmit(payload);
    };

    return (
        <div
            className="modal-backdrop"
            role="presentation"
            onMouseDown={(e) => e.target === e.currentTarget && onClose()}
        >
            <section className="modal" role="dialog" aria-modal="true" aria-labelledby="item-modal-title">
                <div className="modal-head">
                    <h2 id="item-modal-title">{dialogTitle}</h2>
                    <button type="button" className="modal-close" onClick={onClose} aria-label="Закрыть">
                        ×
                    </button>
                </div>

                <form className="auth-form item-modal-form" onSubmit={handleSubmit}>
                    {/* ── Название ────────────────────────────────────────── */}
                    <label>
                        <span className="f-label">Название</span>
                        <input
                            className={`f-input${titleTooLong ? ' input-error' : ''}`}
                            name="title"
                            value={titleText}
                            onChange={(e) => setTitleText(e.target.value)}
                            placeholder={placeholder}
                            maxLength={TITLE_MAX_LENGTH} // небольшой запас, чтобы пользователь видел, что ввод ограничен
                            required
                        />
                        {titleTooLong && (
                            <span className="field-hint field-error">
                                Название не должно превышать {TITLE_MAX_LENGTH} символов (сейчас {titleText.length})
                            </span>
                        )}
                    </label>

                    {/* ── Цена + валюта ────────────────────────────────────── */}
                    <div className="f-row price-row">
                        <label>
                            <span className="f-label">Цена</span>
                            <input
                                className={`f-input price-input${priceTooLong || priceOutOfRange ? ' input-error' : ''}`}
                                name="price"
                                inputMode="decimal"
                                value={priceText}
                                onChange={(e) => handlePriceChange(e.target.value)}
                                placeholder="10 000"
                                required
                            />
                            {priceTooLong && (
                                <span className="field-hint field-error">Слишком длинное число</span>
                            )}
                            {!priceTooLong && priceOutOfRange && (
                                <span className="field-hint field-error">
                                    Цена должна быть от 0 до {PRICE_MAX_VALUE.toLocaleString('ru-RU')}
                                </span>
                            )}
                        </label>
                        <label>
                            <span className="f-label">Валюта</span>
                            <select
                                className="f-input"
                                name="currency"
                                value={selectedCurrency}
                                onChange={(e) => setSelectedCurrency(e.target.value)}
                            >
                                {currencies.map((c) => (
                                    <option key={c} value={c}>{c}</option>
                                ))}
                            </select>
                        </label>
                    </div>

                    {/* ── Expense-only ─────────────────────────────────────── */}
                    {isExpense && (
                        <>
                            <fieldset className="kind-toggle">
                                <legend className="f-label">Тип траты</legend>
                                <div className="kind-toggle-btns">
                                    <button
                                        type="button"
                                        className={`kind-btn${expenseKind === 'one_time' ? ' active' : ''}`}
                                        onClick={() => handleKindChange('one_time')}
                                    >
                                        Разовая
                                    </button>
                                    <button
                                        type="button"
                                        className={`kind-btn${expenseKind === 'recurring' ? ' active' : ''}`}
                                        onClick={() => handleKindChange('recurring')}
                                    >
                                        Регулярная
                                    </button>
                                </div>
                            </fieldset>

                            <label>
                                <span className="f-label">Категория</span>
                                <select
                                    className="f-input"
                                    value={category}
                                    onChange={(e) => setCategory(e.target.value as ExpenseCategory)}
                                >
                                    <option value="">— без категории —</option>
                                    {categories.map((c) => (
                                        <option key={c} value={c}>{categoryLabel(c)}</option>
                                    ))}
                                </select>
                            </label>

                            {expenseKind === 'recurring' && (
                                <div className="period-row">
                                    <label>
                                        <span className="f-label">Периодичность</span>
                                        <select
                                            className="f-input"
                                            value={period}
                                            onChange={(e) => setPeriod(e.target.value as RecurringPeriod)}
                                        >
                                            {PERIOD_OPTIONS.map((o) => (
                                                <option key={o.value} value={o.value}>{o.label}</option>
                                            ))}
                                        </select>
                                    </label>
                                    {period === 'every_n_days' && (
                                        <label className="period-days-label">
                                            <span className="f-label">Дней</span>
                                            <input
                                                className="f-input"
                                                type="number"
                                                min={1}
                                                max={365}
                                                value={periodDaysText}
                                                onChange={(e) => setPeriodDaysText(e.target.value)}
                                                placeholder="30"
                                                required
                                            />
                                        </label>
                                    )}
                                </div>
                            )}
                        </>
                    )}

                    <button className="btn-main" disabled={pending || !formValid}>
                        {pending ? <span className="spin" /> : item ? 'Сохранить изменения' : 'Сохранить'}
                    </button>
                </form>
            </section>
        </div>
    );
}