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

    const [priceText, setPriceText] = useState(() => formatPriceInput(item?.price));

    // Expense-only state — wishes keep these as empty defaults
    const [expenseKind, setExpenseKind] = useState<ExpenseKind>(() => {
        if (!isExpense) return '';
        return (item?.expense_kind as ExpenseKind) || 'one_time';
    });
    const [category, setCategory] = useState<ExpenseCategory>(
        () => (item?.category as ExpenseCategory) || '',
    );
    const [period, setPeriod] = useState<RecurringPeriod>(
        () => (item?.period as RecurringPeriod) || 'monthly',
    );
    const [periodDaysText, setPeriodDaysText] = useState(
        () => (item?.period_days ? String(item.period_days) : ''),
    );

    const categories = expenseKind === 'recurring' ? RECURRING_CATEGORIES : ONE_TIME_CATEGORIES;

    const handleKindChange = (k: ExpenseKind) => {
        setExpenseKind(k);
        setCategory(''); // reset category when switching kind
    };

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        const payload: ItemPayload = {
            title: String(form.get('title')).trim(),
            price: parsePriceInput(priceText),
            currency: String(form.get('currency') || defaultCurrency),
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
                    {/* ── Title ── */}
                    <label>
                        <span className="f-label">Название</span>
                        <input
                            className="f-input"
                            name="title"
                            defaultValue={item?.title ?? ''}
                            placeholder={isExpense ? 'Например, кофе' : 'Например, велосипед'}
                            required
                        />
                    </label>

                    {/* ── Price + currency ── */}
                    <div className="f-row price-row">
                        <label>
                            <span className="f-label">Цена</span>
                            <input
                                className="f-input price-input"
                                name="price"
                                inputMode="decimal"
                                value={priceText}
                                onChange={(e) => setPriceText(formatPriceInput(e.target.value))}
                                placeholder="10 000"
                                required
                            />
                        </label>
                        <label>
                            <span className="f-label">Валюта</span>
                            <select
                                className="f-input"
                                name="currency"
                                defaultValue={item?.currency ?? defaultCurrency}
                            >
                                {currencies.map((c) => (
                                    <option key={c} value={c}>{c}</option>
                                ))}
                            </select>
                        </label>
                    </div>

                    {/* ── Expense-only fields ── */}
                    {isExpense && (
                        <>
                            {/* Kind toggle */}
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

                            {/* Category */}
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

                            {/* Period — only for recurring */}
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

                    <button className="btn-main" disabled={pending}>
                        {pending ? <span className="spin" /> : item ? 'Сохранить изменения' : 'Сохранить'}
                    </button>
                </form>
            </section>
        </div>
    );
}