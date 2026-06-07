import { useState } from 'react';
import type React from 'react';
import type { ExpenseCategory, ExpenseKind, Item, ItemKind, RecurringPeriod } from '../../types/api';
import type { ItemPayload } from '../../api/services';
// import { importApi } from '../../api/services';
import {
    categoryLabel,
    ONE_TIME_CATEGORIES,
    PERIOD_OPTIONS,
    RECURRING_CATEGORIES,
} from '../../utils/categories';
import { formatPriceInput, parsePriceInput } from '../../utils/price';

// ── Списки примеров для подстановки в placeholder ─────────────────────────
const WISH_PLACEHOLDERS = [
    'велосипед',
    'iPhone 17',
    'отпуск в Турции',
    'курс по Go',
    'диван',
    'PlayStation 6',
];

const EXPENSE_PLACEHOLDERS = [
    'кофе',
    'подписка Spotify',
    'проездной',
    'ужин в ресторане',
    'стрижка',
    'интернет',
];

function randomPlaceholder(list: string[]): string {
    return list[Math.floor(Math.random() * list.length)];
}

interface ItemModalProps {
    kind: ItemKind;
    item?: Item;
    currencies: string[];
    defaultCurrency: string;
    pending: boolean;
    onClose: () => void;
    onSubmit: (payload: ItemPayload) => void;
}

// function looksLikeUrl(s: string): boolean {
//     try {
//         const u = new URL(s.trim());
//         return u.protocol === 'http:' || u.protocol === 'https:';
//     } catch {
//         return false;
//     }
// }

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

    // Controlled — могут быть заполнены импортером
    const [titleText,        setTitleText]        = useState(item?.title ?? '');
    const [priceText,        setPriceText]        = useState(() => formatPriceInput(item?.price));
    const [selectedCurrency, setSelectedCurrency] = useState(item?.currency ?? defaultCurrency);

    // URL-импорт
    // const [urlText,      setUrlText]      = useState('');
    // const [importing,    setImporting]    = useState(false);
    // const [importError,  setImportError]  = useState('');
    // const [importDone,   setImportDone]   = useState(false);

    // Expense-only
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

    // Случайный placeholder при каждом открытии модалки
    const [placeholder] = useState(() => {
        const base = randomPlaceholder(isExpense ? EXPENSE_PLACEHOLDERS : WISH_PLACEHOLDERS);
        return `Например, ${base}`;
    });

    const categories = expenseKind === 'recurring' ? RECURRING_CATEGORIES : ONE_TIME_CATEGORIES;

    const handleKindChange = (k: ExpenseKind) => {
        setExpenseKind(k);
        setCategory('');
    };

    // doImport принимает URL явно — не зависит от состояния urlText,
    // что важно при вызове из onPaste (state ещё не обновился)
    // const doImport = async (url: string) => {
    //     setImporting(true);
    //     setImportError('');
    //     setImportDone(false);
    //     try {
    //         const product = await importApi.importProduct(url);
    //         setTitleText(product.title);
    //         if (product.price > 0) setPriceText(formatPriceInput(product.price));
    //         if (product.currency) setSelectedCurrency(product.currency);
    //         setImportDone(true);
    //     } catch (err) {
    //         setImportError(err instanceof Error ? err.message : 'Не удалось загрузить данные');
    //     } finally {
    //         setImporting(false);
    //     }
    // };

    // const handleImportClick = () => {
    //     const url = urlText.trim();
    //     if (!looksLikeUrl(url)) {
    //         setImportError('Введите корректную ссылку (https://...)');
    //         return;
    //     }
    //     void doImport(url);
    // };

    // Авто-парсинг при вставке URL в поле
    // const handlePaste = (e: React.ClipboardEvent<HTMLInputElement>) => {
    //     const pasted = e.clipboardData.getData('text').trim();
    //     if (looksLikeUrl(pasted)) {
    //         setImportError('');
    //         void doImport(pasted);
    //     }
    // };

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const payload: ItemPayload = {
            title:    titleText.trim(),
            price:    parsePriceInput(priceText),
            currency: selectedCurrency,
        };
        if (isExpense) {
            payload.expense_kind = expenseKind;
            payload.category     = category;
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

                    {/* ── URL-импорт ──────────────────────────────────────── */}
                    {/*<div className="import-row">*/}
                    {/*    <label className="import-label-block">*/}
                    {/*        <span className="f-label">*/}
                    {/*            Ссылка на товар&nbsp;*/}
                    {/*            <span className="f-label-hint">Ozon · Wildberries</span>*/}
                    {/*        </span>*/}
                    {/*        <div className="import-input-row">*/}
                    {/*            <input*/}
                    {/*                className="f-input"*/}
                    {/*                type="url"*/}
                    {/*                placeholder="Вставьте ссылку — данные заполнятся автоматически"*/}
                    {/*                value={urlText}*/}
                    {/*                onChange={(e) => {*/}
                    {/*                    setUrlText(e.target.value);*/}
                    {/*                    setImportError('');*/}
                    {/*                    setImportDone(false);*/}
                    {/*                }}*/}
                    {/*                onPaste={handlePaste}*/}
                    {/*                disabled={importing}*/}
                    {/*                autoComplete="off"*/}
                    {/*            />*/}
                    {/*            <button*/}
                    {/*                type="button"*/}
                    {/*                className={`import-fetch-btn${importDone ? ' import-fetch-btn--done' : ''}`}*/}
                    {/*                onClick={handleImportClick}*/}
                    {/*                disabled={!urlText.trim() || importing}*/}
                    {/*                aria-label="Загрузить данные по ссылке"*/}
                    {/*                title="Загрузить"*/}
                    {/*            >*/}
                    {/*                {importing ? <span className="spin" /> : importDone ? '✓' : '↓'}*/}
                    {/*            </button>*/}
                    {/*        </div>*/}
                    {/*    </label>*/}
                    {/*    {importError && <p className="import-error">{importError}</p>}*/}
                    {/*</div>*/}

                    {/* ── Название ────────────────────────────────────────── */}
                    <label>
                        <span className="f-label">Название</span>
                        <input
                            className="f-input"
                            name="title"
                            value={titleText}
                            onChange={(e) => setTitleText(e.target.value)}
                            placeholder={placeholder}
                            required
                        />
                    </label>

                    {/* ── Цена + валюта ────────────────────────────────────── */}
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

                    <button className="btn-main" disabled={pending}>
                        {pending ? <span className="spin" /> : item ? 'Сохранить изменения' : 'Сохранить'}
                    </button>
                </form>
            </section>
        </div>
    );
}