import type { ExpenseTab, Equivalent, ExpenseCategory } from '../../types/api';
import { categoryEmoji, categoryLabel } from '../../utils/categories';
import { BestEquivalent } from './components/BestEquivalent';
import { EquivalentList } from './components/EquivalentList';
import { SummaryFooter } from './components/SummaryFooter';

interface CalculatorScreenProps {
    loading: boolean;
    error: string | null;
    activeTab: ExpenseTab;
    wishes: any[];
    safeIndex: number;
    current: any;
    sortOrder: 'asc' | 'desc';
    direction: 'left' | 'right';
    updating: boolean;
    categoryFilter: string;
    selectedEquivTitle: string | null;
    excludedKeys: Set<string>;
    best: Equivalent | undefined;
    sortedEquivs: Equivalent[];
    availableCategories: string[];
    categoryTotals: { oneTimeTotal: number; monthlyTotal: number; weeklyTotal: number };
    effectiveSummary: { oneTimeTotal: number; monthlyTotal: number; weeklyTotal: number };
    ratesDate: string | undefined;
    baseCurrency: string;
    onBack: () => void;
    onTabClick: (tab: ExpenseTab) => void;
    onSortToggle: () => void;
    onChangeWish: (index: number) => void;
    onSelectEquiv: (title: string) => void;
    onToggleExclude: (key: string) => void;
    onCategoryChange: (category: string) => void;
    onRetry: () => void;
}

export function CalculatorScreen({
                                     loading,
                                     error,
                                     activeTab,
                                     wishes,
                                     safeIndex,
                                     current,
                                     sortOrder,
                                     direction,
                                     updating,
                                     categoryFilter,
                                     selectedEquivTitle,
                                     excludedKeys,
                                     best,
                                     sortedEquivs,
                                     availableCategories,
                                     categoryTotals,
                                     effectiveSummary,
                                     ratesDate,
                                     baseCurrency,
                                     onBack,
                                     onTabClick,
                                     onSortToggle,
                                     onChangeWish,
                                     onSelectEquiv,
                                     onToggleExclude,
                                     onCategoryChange,
                                     onRetry,
                                 }: CalculatorScreenProps) {
    const emptyText =
        activeTab === 'one_time'
            ? 'Нет разовых трат. Добавьте их в разделе «Траты».'
            : activeTab === 'recurring'
                ? 'Нет регулярных трат. Добавьте их в разделе «Траты».'
                : 'Добавьте хотя бы одну цель и одну трату, чтобы увидеть расчёт.';

    if (loading) {
        return (
            <main className="screen calc-screen">
                <header className="screen-top calc-top">
                    <span className="dot dot-purple" />
                    <h1>РАСЧЁТ</h1>
                    <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} />
                </header>
                <div className="calc-loading">Считаю…</div>
            </main>
        );
    }

    if (error) {
        return (
            <main className="screen calc-screen">
                <header className="screen-top calc-top">
                    <span className="dot dot-purple" />
                    <h1>РАСЧЁТ</h1>
                    <button className="dot dot-back" type="button" aria-label="Назад" onClick={onBack} />
                </header>
                <div className="list-empty">
                    <div className="list-empty-icon">⚠️</div>
                    <p>{error}</p>
                    <button className="btn-main" onClick={onRetry}>Повторить</button>
                </div>
            </main>
        );
    }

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
                        onClick={() => onTabClick(tab)}
                    >
                        {tab === 'all' ? 'Все' : tab === 'one_time' ? 'Разовые' : 'Регулярные'}
                    </button>
                ))}
            </div>

            {!current ? (
                <div className="list-empty">
                    <div className="list-empty-icon">🧮</div>
                    <p>{emptyText}</p>
                </div>
            ) : (
                <div className="calc-content">
                    <section className="calc-wish-nav" aria-label="Переключение целей">
                        <div className="calc-wish-names">
                            {wishes.map((wish: any, i: number) => (
                                <span className="calc-wish-entry" key={`${wish.wish_title}-${wish.wish_created_at}`}>
                  <button
                      className={i === safeIndex ? 'calc-wish-current' : 'calc-wish-dimmed'}
                      type="button"
                      onClick={() => onChangeWish(i)}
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
                                onClick={() => onChangeWish(safeIndex - 1)}
                                aria-label="Предыдущая цель"
                            >←</button>
                            <span className="or-badge">или</span>
                            <button
                                className="arrow-btn"
                                type="button"
                                disabled={safeIndex >= wishes.length - 1}
                                onClick={() => onChangeWish(safeIndex + 1)}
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
                            onToggleSort={onSortToggle}
                            categoryFilter={categoryFilter}
                            onCategoryChange={onCategoryChange}
                            availableCategories={availableCategories}
                            selectedTitle={selectedEquivTitle}
                            onSelect={onSelectEquiv}
                            excludedKeys={excludedKeys}
                            onToggleExclude={onToggleExclude}
                        />
                    )}
                </div>
            )}

            {current && (
                <SummaryFooter
                    oneTimeTotal={categoryFilter ? categoryTotals.oneTimeTotal : effectiveSummary.oneTimeTotal}
                    monthlyTotal={categoryFilter ? categoryTotals.monthlyTotal : effectiveSummary.monthlyTotal}
                    weeklyTotal={effectiveSummary.weeklyTotal}
                    base={baseCurrency}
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