import {useEffect, useState} from 'react';
import type {CalculateResult, Equivalent, ExpenseSummary, ExpenseTab} from '../../types/api';
import {categoryEmoji, periodLabel} from '../../utils/categories';
import {formatMoney} from '../../utils/format';

interface CalculatorScreenProps {
    onFetchTab: (tab: ExpenseTab) => Promise<CalculateResult | null>;
    onBack: () => void;
}

export function CalculatorScreen({onFetchTab, onBack}: CalculatorScreenProps) {
    const [activeTab, setActiveTab] = useState<ExpenseTab>('all');
    const [data, setData] = useState<CalculateResult | null>(null);
    const [loading, setLoading] = useState(true);
    const [index, setIndex] = useState(0);
    const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
    const [direction, setDirection] = useState<'left' | 'right'>('right');
    const [updating, setUpdating] = useState(false);

    useEffect(() => {
        let cancelled = false;

        void onFetchTab(activeTab).then((result) => {
            if (cancelled) return;
            setData(result);
            setLoading(false);
        });

        return () => {
            cancelled = true;
        };
    }, [activeTab, onFetchTab]);

    const handleTabClick = (tab: ExpenseTab) => {
        if (tab === activeTab) return;
        setLoading(true);
        setIndex(0);
        setActiveTab(tab);
    };

    // ── Wish data ─────────────────────────────────────────────────────────
    const wishes = data?.wishes ?? [];
    const safeIndex = wishes.length ? Math.min(Math.max(index, 0), wishes.length - 1) : 0;
    const current = wishes[safeIndex];
    const allEquivs = current?.equivalents.filter((e) => e.count > 0) ?? [];
    const best = allEquivs.find((e) => e.is_best) ?? allEquivs[0];

    const sortedEquivs = [...allEquivs].sort((a, b) =>
        sortOrder === 'asc' ? a.count - b.count : b.count - a.count,
    );

    // ── Wish switching with slide animation ───────────────────────────────
    const changeWish = (newIndex: number) => {
        if (newIndex === safeIndex || updating) return;
        setDirection(newIndex > safeIndex ? 'right' : 'left');
        setUpdating(true);
        requestAnimationFrame(() => {
            setIndex(newIndex);
            requestAnimationFrame(() => {
                window.setTimeout(() => setUpdating(false), 140);
            });
        });
    };

    // ── Empty state text by tab ───────────────────────────────────────────
    const emptyText =
        activeTab === 'one_time'
            ? 'Нет разовых трат. Добавьте их в разделе «Траты».'
            : activeTab === 'recurring'
                ? 'Нет регулярных трат. Добавьте их в разделе «Траты».'
                : 'Добавьте хотя бы одну цель и одну трату, чтобы увидеть расчёт.';

    // ── Rates date for footer ─────────────────────────────────────────────
    const ratesDate = data?.rates_updated_at
        ? formatRateUpdateDate(data.rates_updated_at)
        : undefined;

    return (
        <main className="screen calc-screen">
            <header className="screen-top calc-top">
                <span className="dot dot-purple" />
                <h1>РАСЧЁТ</h1>
                <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} />
            </header>

            {/* ── Tabs ── */}
            <div className="calc-tabs" role="tablist" aria-label="Фильтр трат">
                {(['all', 'one_time', 'recurring'] as ExpenseTab[]).map((tab) => (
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

            {/* ── Content ── */}
            {loading ? (
                <div className="calc-loading">Считаю…</div>
            ) : !current ? (
                <div className="list-empty">
                    <div className="list-empty-icon">🧮</div>
                    <p>{emptyText}</p>
                </div>
            ) : (
                <div className="calc-content">
                    {/* Wish name navigation */}
                    <section className="calc-wish-nav" aria-label="Переключение целей">
                        <div className="calc-wish-names">
                            {wishes.map((wish, i) => (
                                <span
                                    className="calc-wish-entry"
                                    key={`${wish.wish_title}-${wish.wish_created_at}`}
                                >
                                    <button
                                        className={i === safeIndex ? 'calc-wish-current' : 'calc-wish-dimmed'}
                                        type="button"
                                        onClick={() => changeWish(i)}
                                        aria-current={i === safeIndex ? 'true' : undefined}
                                    >
                                        {wish.wish_title}
                                    </button>
                                    {i < wishes.length - 1 && (
                                        <span className="calc-slash"> / </span>
                                    )}
                                </span>
                            ))}
                        </div>
                    </section>

                    {/* Arrow navigation */}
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

                    {/* Best result */}
                    <section
                        className={`calc-result-block${updating ? ' updating' : ''} ${direction}`}
                        aria-live="polite"
                    >
                        {best ? (
                            <BestEquivalent equivalent={best} />
                        ) : (
                            <div className="calc-no-expense">Нет данных по тратам</div>
                        )}
                    </section>

                    {/* All equivalents */}
                    {sortedEquivs.length > 0 && (
                        <EquivalentList
                            equivalents={sortedEquivs}
                            sortOrder={sortOrder}
                            onToggleSort={() => setSortOrder((p) => (p === 'asc' ? 'desc' : 'asc'))}
                        />
                    )}
                </div>
            )}

            {/* ── Summary footer — sticky at bottom ── */}
            {!loading && data && (
                <SummaryFooter
                    summary={data.summary}
                    tab={activeTab}
                    base={data.base_currency}
                    ratesDate={ratesDate}
                />
            )}
        </main>
    );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function BestEquivalent({equivalent}: { equivalent: Equivalent }) {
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

function EquivalentList({
                            equivalents,
                            sortOrder,
                            onToggleSort,
                        }: {
    equivalents: Equivalent[];
    sortOrder: 'asc' | 'desc';
    onToggleSort: () => void;
}) {
    return (
        <section className="calc-all" aria-label="Все варианты">
            <div className="calc-all-head">
                <h2 className="calc-all-title">Все варианты</h2>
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
            {equivalents.map((e) => {
                const pLabel = periodLabel(e.period, e.period_days);
                return (
                    <article
                        className="calc-equiv-row"
                        key={`${e.expense_title}-${e.expense_created_at}`}
                    >
                        <strong className={`calc-equiv-count${e.is_best ? ' best' : ''}`}>
                            {e.count.toLocaleString('ru-RU')}
                        </strong>
                        {categoryEmoji(e.category) && (
                            <span className="calc-equiv-cat" aria-hidden>
                                {categoryEmoji(e.category)}
                            </span>
                        )}
                        <span className="calc-equiv-name">{e.expense_title}</span>
                        {pLabel && (
                            <span className="calc-period-badge calc-period-badge--sm">{pLabel}</span>
                        )}
                        <small className="calc-equiv-price">
                            {formatMoney(e.expense_price, e.expense_currency)}
                        </small>
                    </article>
                );
            })}
        </section>
    );
}

function SummaryFooter({
                           summary,
                           tab,
                           base,
                           ratesDate,
                       }: {
    summary: ExpenseSummary;
    tab: ExpenseTab;
    base: string;
    ratesDate?: string;
}) {
    const ratesLine = ratesDate ? (
        <div className="calc-summary-rates">Курсы валют обновлены: {ratesDate}</div>
    ) : null;

    if (tab === 'one_time') {
        return (
            <footer className="calc-summary">
                <div className="calc-summary-row">
                    <span className="calc-summary-label">Итого разовые:</span>
                    <span className="calc-summary-value">{formatMoney(summary.total_base, base)}</span>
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
                    <span className="calc-summary-value">
                        {formatMoney(summary.total_monthly, base)}
                    </span>
                </div>
                <div className="calc-summary-row">
                    <span className="calc-summary-label">В неделю:</span>
                    <span className="calc-summary-value">
                        {formatMoney(summary.total_weekly, base)}
                    </span>
                </div>
                {ratesLine}
            </footer>
        );
    }

    // Tab "all"
    const oneTimeTotal = summary.total_base - summary.total_monthly;
    return (
        <footer className="calc-summary">
            <div className="calc-summary-row">
                <span className="calc-summary-label">Разовые:</span>
                <span className="calc-summary-value">{formatMoney(oneTimeTotal, base)}</span>
            </div>
            <div className="calc-summary-row">
                <span className="calc-summary-label">Регулярные / мес:</span>
                <span className="calc-summary-value">
                    {formatMoney(summary.total_monthly, base)}
                </span>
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