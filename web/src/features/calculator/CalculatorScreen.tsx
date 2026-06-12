import { useEffect, useMemo, useState, useRef, useCallback } from 'react';
import type { CalculateResult, Equivalent, ExpenseCategory, ExpenseTab } from '../../types/api';
import { categoryEmoji, categoryLabel, periodLabel } from '../../utils/categories';
import { formatMoney } from '../../utils/format';

interface CalculatorScreenProps {
    onFetchTab: (tab: ExpenseTab) => Promise<CalculateResult | null>;
    onBack: () => void;
}

export function CalculatorScreen({ onFetchTab, onBack }: CalculatorScreenProps) {
    const [activeTab, setActiveTab] = useState<ExpenseTab>('all');
    const [data, setData] = useState<CalculateResult | null>(null);
    const [loading, setLoading] = useState(true);
    const [index, setIndex] = useState(0);
    const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
    const [direction, setDirection] = useState<'left' | 'right'>('right');
    const [updating, setUpdating] = useState(false);
    const [categoryFilter, setCategoryFilter] = useState<string>('');
    // selectedEquivKey теперь хранит название траты (expense_title), чтобы сохранять выбор при смене цели
    const [selectedEquivTitle, setSelectedEquivTitle] = useState<string | null>(null);
    const [excludedKeys, setExcludedKeys] = useState<Set<string>>(new Set());

    const resetFilters = useCallback(() => {
        setCategoryFilter('');
        setSelectedEquivTitle(null);
        setExcludedKeys(new Set());
    }, []);

    useEffect(() => {
        let cancelled = false;
        void onFetchTab(activeTab).then((result) => {
            if (cancelled) return;
            setData(result);
            setLoading(false);
        });
        return () => { cancelled = true; };
    }, [activeTab, onFetchTab]);

    const handleTabClick = (tab: ExpenseTab) => {
        if (tab === activeTab) return;
        setLoading(true);
        setIndex(0);
        resetFilters();
        setActiveTab(tab);
    };

    const wishes = data?.wishes ?? [];
    const safeIndex = wishes.length ? Math.min(Math.max(index, 0), wishes.length - 1) : 0;
    const current = wishes[safeIndex];
    const allEquivs = current?.equivalents.filter(e => e.count > 0) ?? [];

    // Ключ для исключений по-прежнему составной (название + дата создания), чтобы исключать конкретную трату
    const equivExcludeKey = (e: Equivalent) => `${e.expense_title}-${e.expense_created_at}`;

    const visibleEquivs = useMemo(() => {
        if (!categoryFilter) return allEquivs;
        return allEquivs.filter(e => e.category === categoryFilter);
    }, [allEquivs, categoryFilter]);

    const activeEquivs = useMemo(
        () => allEquivs.filter(e => !excludedKeys.has(equivExcludeKey(e))),
        [allEquivs, excludedKeys]
    );
    const activeVisible = useMemo(
        () => visibleEquivs.filter(e => !excludedKeys.has(equivExcludeKey(e))),
        [visibleEquivs, excludedKeys]
    );

    // Лучший эквивалент: если выбранное название задано, пытаемся найти его в активных, иначе берём best
    const best = useMemo(() => {
        if (selectedEquivTitle) {
            const selected = activeEquivs.find(e => e.expense_title === selectedEquivTitle);
            if (selected) return selected;
        }
        return activeVisible.find(e => e.is_best) ?? activeVisible[0];
    }, [activeVisible, activeEquivs, selectedEquivTitle]);

    // При старте или когда нет выбранного названия, автоматически выбираем лучшее
    useEffect(() => {
        if (best && !selectedEquivTitle) {
            setSelectedEquivTitle(best.expense_title);
        }
    }, [best, selectedEquivTitle]);

    // Если выбранная трата исключена — сбрасываем выбор
    useEffect(() => {
        if (selectedEquivTitle && activeEquivs.find(e => e.expense_title === selectedEquivTitle) === undefined) {
            // Проверяем, была ли она исключена (в excludedKeys есть её ключ)
            const wasExcluded = Array.from(excludedKeys).some(key => key.startsWith(selectedEquivTitle + '-'));
            if (wasExcluded) {
                setSelectedEquivTitle(null);
            }
        }
    }, [selectedEquivTitle, activeEquivs, excludedKeys]);

    const sortedEquivs = useMemo(() => {
        const arr = [...visibleEquivs];
        arr.sort((a, b) => (sortOrder === 'asc' ? a.count - b.count : b.count - a.count));
        return arr;
    }, [visibleEquivs, sortOrder]);

    const availableCategories = useMemo(() => {
        const cats = new Set<ExpenseCategory>();
        allEquivs.forEach(e => cats.add(e.category));
        return Array.from(cats).sort();
    }, [allEquivs]);

    const categoryTotals = useMemo(() => {
        let oneTimeTotal = 0;
        let monthlyTotal = 0;
        for (const eq of activeVisible) {
            if (eq.expense_kind === 'recurring') {
                const price = eq.expense_price_base;
                if (eq.period === 'monthly') monthlyTotal += price;
                else if (eq.period === 'weekly') monthlyTotal += price * 4.33;
                else if (eq.period === 'every_n_days' && eq.period_days && eq.period_days > 0)
                    monthlyTotal += (price / eq.period_days) * 30.44;
            } else {
                oneTimeTotal += eq.expense_price_base;
            }
        }
        return { oneTimeTotal, monthlyTotal };
    }, [activeVisible]);

    const effectiveSummary = useMemo(() => {
        let oneTimeTotal = 0;
        let monthlyTotal = 0;
        let weeklyTotal = 0;
        for (const eq of activeEquivs) {
            if (eq.expense_kind === 'recurring') {
                const price = eq.expense_price_base;
                if (eq.period === 'monthly') monthlyTotal += price;
                else if (eq.period === 'weekly') {
                    weeklyTotal += price;
                    monthlyTotal += price * 4.33;
                } else if (eq.period === 'every_n_days' && eq.period_days && eq.period_days > 0)
                    monthlyTotal += (price / eq.period_days) * 30.44;
            } else {
                oneTimeTotal += eq.expense_price_base;
            }
        }
        return { oneTimeTotal, monthlyTotal, weeklyTotal };
    }, [activeEquivs]);

    const changeWish = (newIndex: number) => {
        if (newIndex === safeIndex || updating) return;
        setDirection(newIndex > safeIndex ? 'right' : 'left');
        setUpdating(true);
        // Не сбрасываем выбор траты и исключения, только категорийный фильтр
        setCategoryFilter('');
        requestAnimationFrame(() => {
            setIndex(newIndex);
            requestAnimationFrame(() => {
                window.setTimeout(() => setUpdating(false), 140);
            });
        });
    };

    const emptyText =
        activeTab === 'one_time'
            ? 'Нет разовых трат. Добавьте их в разделе «Траты».'
            : activeTab === 'recurring'
                ? 'Нет регулярных трат. Добавьте их в разделе «Траты».'
                : 'Добавьте хотя бы одну цель и одну трату, чтобы увидеть расчёт.';

    const ratesDate = data?.rates_updated_at ? formatRateUpdateDate(data.rates_updated_at) : undefined;

    const handleSelectEquiv = useCallback((title: string) => {
        setSelectedEquivTitle(title);
    }, []);

    const handleToggleExclude = useCallback((key: string) => {
        setExcludedKeys(prev => {
            const next = new Set(prev);
            if (next.has(key)) {
                next.delete(key);
            } else {
                next.add(key);
                // Если исключаем выбранную трату, сбрасываем выбор
                if (selectedEquivTitle && key.startsWith(selectedEquivTitle + '-')) {
                    setSelectedEquivTitle(null);
                }
            }
            return next;
        });
    }, [selectedEquivTitle]);

    return (
        <main className="screen calc-screen">
            <header className="screen-top calc-top">
                <span className="dot dot-purple" />
                <h1>РАСЧЁТ</h1>
                <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} />
            </header>

            <div className="calc-tabs" role="tablist" aria-label="Фильтр трат">
                {(['all', 'one_time', 'recurring'] as ExpenseTab[]).map(tab => (
                    <button
                        key={tab}
                        role="tab"
                        type="button"
                        className={`calc-tab${activeTab === tab ? ' active' : ''}`}
                        aria-selected={activeTab === tab}
                        onClick={() => handleTabClick(tab)}
                    >
                        {tab === 'all' ? 'Все' : tab === 'one_time' ? 'Разовые' : 'Регулярные'}
                    </button>
                ))}
            </div>

            {loading ? (
                <div className="calc-loading">Считаю…</div>
            ) : !current ? (
                <div className="list-empty">
                    <div className="list-empty-icon">🧮</div>
                    <p>{emptyText}</p>
                </div>
            ) : (
                <div className="calc-content">
                    <section className="calc-wish-nav" aria-label="Переключение целей">
                        <div className="calc-wish-names">
                            {wishes.map((wish, i) => (
                                <span className="calc-wish-entry" key={`${wish.wish_title}-${wish.wish_created_at}`}>
                                    <button
                                        className={i === safeIndex ? 'calc-wish-current' : 'calc-wish-dimmed'}
                                        type="button"
                                        onClick={() => changeWish(i)}
                                        aria-current={i === safeIndex ? 'true' : undefined}
                                    >
                                        {wish.wish_title}
                                    </button>
                                    {i < wishes.length - 1 && <span className="calc-slash"> / </span>}
                                </span>
                            ))}
                        </div>
                    </section>

                    <section className="calc-or-block">
                        <div className="calc-arrows">
                            <button
                                className="arrow-btn"
                                type="button"
                                disabled={safeIndex <= 0}
                                onClick={() => changeWish(safeIndex - 1)}
                                aria-label="Предыдущая цель"
                            >←</button>
                            <span className="or-badge">или</span>
                            <button
                                className="arrow-btn"
                                type="button"
                                disabled={safeIndex >= wishes.length - 1}
                                onClick={() => changeWish(safeIndex + 1)}
                                aria-label="Следующая цель"
                            >→</button>
                        </div>
                    </section>

                    <section
                        className={`calc-result-block${updating ? ' updating' : ''} ${direction}`}
                        aria-live="polite"
                    >
                        {best ? (
                            <BestEquivalent equivalent={best} />
                        ) : (
                            <div className="calc-no-expense">
                                {categoryFilter ? 'Нет данных по выбранной категории' : 'Нет данных по тратам'}
                            </div>
                        )}
                    </section>

                    {sortedEquivs.length > 0 && (
                        <EquivalentList
                            equivalents={sortedEquivs}
                            sortOrder={sortOrder}
                            onToggleSort={() => setSortOrder(p => (p === 'asc' ? 'desc' : 'asc'))}
                            categoryFilter={categoryFilter}
                            onCategoryChange={setCategoryFilter}
                            availableCategories={availableCategories}
                            selectedTitle={selectedEquivTitle}
                            onSelect={handleSelectEquiv}
                            excludedKeys={excludedKeys}
                            onToggleExclude={handleToggleExclude}
                        />
                    )}
                </div>
            )}

            {!loading && current && (
                <SummaryFooter
                    oneTimeTotal={categoryFilter ? categoryTotals.oneTimeTotal : effectiveSummary.oneTimeTotal}
                    monthlyTotal={categoryFilter ? categoryTotals.monthlyTotal : effectiveSummary.monthlyTotal}
                    weeklyTotal={effectiveSummary.weeklyTotal}
                    base={data?.base_currency ?? 'RUB'}
                    ratesDate={ratesDate}
                    label={categoryFilter
                        ? `${categoryEmoji(categoryFilter as ExpenseCategory)} ${categoryLabel(categoryFilter as ExpenseCategory)}`
                        : undefined}
                    tab={activeTab}
                />
            )}
        </main>
    );
}

// ── BestEquivalent ────────────────────────────────────────────────────────────
function BestEquivalent({ equivalent }: { equivalent: Equivalent }) {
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

// ── EquivalentRow ─────────────────────────────────────────────────────────────
function EquivalentRow({
                           equivalent,
                           isSelected,
                           isExcluded,
                           onSelect,
                           onToggleExclude,
                       }: {
    equivalent: Equivalent;
    isSelected: boolean;
    isExcluded: boolean;
    onSelect: (title: string) => void;
    onToggleExclude: (key: string) => void;
}) {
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
        }, 500);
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
}

// ── EquivalentList ────────────────────────────────────────────────────────────
function EquivalentList({
                            equivalents,
                            sortOrder,
                            onToggleSort,
                            categoryFilter,
                            onCategoryChange,
                            availableCategories,
                            selectedTitle,
                            onSelect,
                            excludedKeys,
                            onToggleExclude,
                        }: {
    equivalents: Equivalent[];
    sortOrder: 'asc' | 'desc';
    onToggleSort: () => void;
    categoryFilter: string;
    onCategoryChange: (category: string) => void;
    availableCategories: string[];
    selectedTitle: string | null;
    onSelect: (title: string) => void;
    excludedKeys: Set<string>;
    onToggleExclude: (key: string) => void;
}) {
    const [filterOpen, setFilterOpen] = useState(false);
    const showFilter = availableCategories.length > 1;

    const title = categoryFilter
        ? `${categoryEmoji(categoryFilter as ExpenseCategory)} ${categoryLabel(categoryFilter as ExpenseCategory)}`
        : 'Все варианты';

    return (
        <section className="calc-all" aria-label="Все варианты">
            <div className="calc-all-head">
                <h2 className="calc-all-title">{title}</h2>
                <div style={{ display: 'flex', gap: 8 }}>
                    {showFilter && (
                        <div style={{ position: 'relative' }}>
                            <button
                                type="button"
                                className={`calc-sort-btn ${categoryFilter ? 'active' : ''}`}
                                onClick={() => setFilterOpen(prev => !prev)}
                                aria-label="Фильтр по категории"
                            >
                                ⚙
                            </button>
                            {filterOpen && (
                                <div
                                    style={{
                                        position: 'absolute',
                                        right: 0,
                                        top: '100%',
                                        marginTop: 4,
                                        background: 'var(--white)',
                                        border: '1px solid var(--divider)',
                                        borderRadius: 12,
                                        boxShadow: '0 8px 24px rgba(0,0,0,0.12)',
                                        zIndex: 20,
                                        minWidth: 200,
                                        padding: '8px 0',
                                    }}
                                >
                                    <button
                                        onClick={() => { onCategoryChange(''); setFilterOpen(false); }}
                                        style={{
                                            display: 'block',
                                            width: '100%',
                                            background: categoryFilter === '' ? 'var(--paper)' : 'transparent',
                                            border: 'none',
                                            padding: '8px 16px',
                                            textAlign: 'left',
                                            fontSize: 14,
                                            cursor: 'pointer',
                                        }}
                                    >
                                        Все категории
                                    </button>
                                    {availableCategories.map(cat => (
                                        <button
                                            key={cat}
                                            onClick={() => { onCategoryChange(cat); setFilterOpen(false); }}
                                            style={{
                                                display: 'block',
                                                width: '100%',
                                                background: categoryFilter === cat ? 'var(--paper)' : 'transparent',
                                                border: 'none',
                                                padding: '8px 16px',
                                                textAlign: 'left',
                                                fontSize: 14,
                                                cursor: 'pointer',
                                            }}
                                        >
                                            {categoryEmoji(cat as ExpenseCategory)} {categoryLabel(cat as ExpenseCategory)}
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>
                    )}
                    {equivalents.length > 1 && (
                        <button
                            type="button"
                            className={`calc-sort-btn ${sortOrder}`}
                            onClick={onToggleSort}
                            aria-label="Изменить сортировку"
                        >
                            {sortOrder === 'asc' ? '↑' : '↓'}
                        </button>
                    )}
                </div>
            </div>
            {equivalents.map(e => (
                <EquivalentRow
                    key={`${e.expense_title}-${e.expense_created_at}`}
                    equivalent={e}
                    isSelected={selectedTitle === e.expense_title}
                    isExcluded={excludedKeys.has(`${e.expense_title}-${e.expense_created_at}`)}
                    onSelect={onSelect}
                    onToggleExclude={onToggleExclude}
                />
            ))}
        </section>
    );
}

// ── SummaryFooter ─────────────────────────────────────────────────────────────
function SummaryFooter({
                           oneTimeTotal,
                           monthlyTotal,
                           weeklyTotal,
                           base,
                           ratesDate,
                           label,
                           tab,
                       }: {
    oneTimeTotal: number;
    monthlyTotal: number;
    weeklyTotal: number;
    base: string;
    ratesDate?: string;
    label?: string;
    tab: ExpenseTab;
}) {
    const ratesLine = ratesDate ? (
        <div className="calc-summary-rates">Курсы валют обновлены: {ratesDate}</div>
    ) : null;

    if (label) {
        return (
            <footer className="calc-summary">
                {oneTimeTotal > 0 && (
                    <div className="calc-summary-row">
                        <span className="calc-summary-label">{label} (разовые):</span>
                        <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
                    </div>
                )}
                {monthlyTotal > 0 && (
                    <div className="calc-summary-row">
                        <span className="calc-summary-label">{label} / мес:</span>
                        <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
                    </div>
                )}
                {ratesLine}
            </footer>
        );
    }

    if (tab === 'one_time') {
        return (
            <footer className="calc-summary">
                <div className="calc-summary-row">
                    <span className="calc-summary-label">Итого разовые:</span>
                    <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
                </div>
                {ratesLine}
            </footer>
        );
    }

    if (tab === 'recurring') {
        return (
            <footer className="calc-summary">
                <div className="calc-summary-row">
                    <span className="calc-summary-label">В месяц:</span>
                    <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
                </div>
                <div className="calc-summary-row">
                    <span className="calc-summary-label">В неделю:</span>
                    <span className="calc-summary-value">{formatMoney(weeklyTotal, base)}</span>
                </div>
                {ratesLine}
            </footer>
        );
    }

    return (
        <footer className="calc-summary">
            <div className="calc-summary-row">
                <span className="calc-summary-label">Разовые:</span>
                <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
            </div>
            <div className="calc-summary-row">
                <span className="calc-summary-label">Регулярные / мес:</span>
                <span className="calc-summary-value">{formatMoney(monthlyTotal, base)}</span>
            </div>
            {ratesLine}
        </footer>
    );
}

function formatRateUpdateDate(unixSeconds: number): string {
    return new Intl.DateTimeFormat('ru-RU', {
        dateStyle: 'short',
        timeStyle: 'short',
    }).format(new Date(unixSeconds * 1000));
}