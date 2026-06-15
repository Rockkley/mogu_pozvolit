import { useState, useMemo } from 'react';
import { TopBar } from '../../components/TopBar';
import type { ExpenseCategory, Item, ItemKind, RecurringPeriod } from '../../types/api';
import { categoryEmoji, categoryLabel, periodLabel } from '../../utils/categories';
import { formatDate, formatMoney } from '../../utils/format';

interface ItemsScreenProps {
    kind: ItemKind;
    items: Item[];
    activeWishId: string;
    activeFavoriteExpenseId: string;
    loading: boolean;
    deletingId: string | null;
    onBack: () => void;
    onAdd: () => void;
    onEdit: (item: Item) => void;
    onDelete: (item: Item) => void;
    onSelectWish: (id: string) => void;
    onSelectExpense: (id: string) => void;
}

const ITEMS_PER_PAGE = 6;

export function ItemsScreen({
                                kind,
                                items,
                                activeWishId,
                                activeFavoriteExpenseId,
                                loading,
                                deletingId,
                                onBack,
                                onAdd,
                                onEdit,
                                onDelete,
                                onSelectWish,
                                onSelectExpense,
                            }: ItemsScreenProps) {
    const isWish = kind === 'wish';
    const title = isWish ? 'Цели' : 'Траты';
    const emptyIcon = isWish ? '🎯' : '☕';
    const emptyText = isWish
        ? 'Целей пока нет. Добавьте первую!'
        : 'Трат пока нет. Добавьте регулярную трату!';
    const addLabel = isWish ? 'Добавить цель' : 'Добавить трату';

    // ── Состояния фильтрации и сортировки ───────────────────────
    const [page, setPage] = useState(1);
    const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc');
    const [categoryFilter, setCategoryFilter] = useState<string>('');
    const [filterOpen, setFilterOpen] = useState(false);

    // Доступные категории (только для трат)
    const availableCategories = useMemo(() => {
        if (isWish) return [];
        const cats = new Set<ExpenseCategory>();
        items.forEach((item) => {
            if (item.category) cats.add(item.category as ExpenseCategory);
        });
        return Array.from(cats).sort();
    }, [items, isWish]);

    // Отфильтрованные и отсортированные элементы
    const filteredItems = useMemo(() => {
        let result = [...items];

        if (!isWish && categoryFilter) {
            result = result.filter((item) => item.category === categoryFilter);
        }

        result.sort((a, b) => {
            const diff = a.price - b.price;
            return sortOrder === 'asc' ? diff : -diff;
        });

        return result;
    }, [items, isWish, categoryFilter, sortOrder]);

    // Элементы, не прошедшие фильтр (только если фильтр активен)
    const otherItems = useMemo(() => {
        if (isWish || !categoryFilter) return [];
        return items.filter((item) => item.category !== categoryFilter);
    }, [items, isWish, categoryFilter]);

    // Пагинация на основе отфильтрованного массива
    const totalFiltered = filteredItems.length;
    const totalPages = Math.max(1, Math.ceil(totalFiltered / ITEMS_PER_PAGE));
    const safePage = Math.min(page, totalPages);
    const startIndex = (safePage - 1) * ITEMS_PER_PAGE;
    const visibleFiltered = filteredItems.slice(startIndex, startIndex + ITEMS_PER_PAGE);

    // Сброс страницы при изменении фильтра или сортировки
    const handleCategoryChange = (cat: string) => {
        setCategoryFilter(cat);
        setPage(1);
        setFilterOpen(false);
    };

    const handleSortToggle = () => {
        setSortOrder((prev) => (prev === 'asc' ? 'desc' : 'asc'));
        setPage(1);
    };

    const handleRowClick = (item: Item) => {
        if (isWish) onSelectWish(item.id);
        else onSelectExpense(item.id);
    };

    return (
        <main className="screen list-screen">
            <TopBar title={title} onBack={onBack} />

            {/* ── Панель управления фильтрацией и сортировкой ── */}
            {!loading && items.length > 0 && (
                <div className="calc-all-head" style={{ padding: '12px 28px', borderBottom: '1.5px solid var(--divider)', marginBottom: 0 }}>
                    <h2 className="calc-all-title" style={{ margin: 0 }}>
                        {categoryFilter
                            ? `${categoryEmoji(categoryFilter as ExpenseCategory)} ${categoryLabel(categoryFilter as ExpenseCategory)}`
                            : isWish
                                ? 'Все цели'
                                : 'Все траты'}
                    </h2>
                    <div className="calc-all-actions" style={{ gap: 8 }}>
                        {/* Кнопка фильтра только для трат */}
                        {!isWish && availableCategories.length > 1 && (
                            <div style={{ position: 'relative' }}>
                                <button
                                    type="button"
                                    className={`calc-sort-btn ${categoryFilter ? 'active' : ''}`}
                                    onClick={() => setFilterOpen((prev) => !prev)}
                                    aria-label="Фильтр по категории"
                                >
                                    ⚙
                                </button>
                                {filterOpen && (
                                    <div className="calc-category-dropdown">
                                        <button
                                            onClick={() => handleCategoryChange('')}
                                            className={`calc-category-dropdown__item${
                                                categoryFilter === '' ? ' calc-category-dropdown__item--active' : ''
                                            }`}
                                        >
                                            Все категории
                                        </button>
                                        {availableCategories.map((cat) => (
                                            <button
                                                key={cat}
                                                onClick={() => handleCategoryChange(cat)}
                                                className={`calc-category-dropdown__item${
                                                    categoryFilter === cat ? ' calc-category-dropdown__item--active' : ''
                                                }`}
                                            >
                                                {categoryEmoji(cat)} {categoryLabel(cat)}
                                            </button>
                                        ))}
                                    </div>
                                )}
                            </div>
                        )}

                        {/* Кнопка сортировки */}
                        {filteredItems.length > 1 && (
                            <button
                                type="button"
                                className={`calc-sort-btn ${sortOrder}`}
                                onClick={handleSortToggle}
                                aria-label="Изменить сортировку"
                            >
                                {sortOrder === 'asc' ? '↑' : '↓'}
                            </button>
                        )}
                    </div>
                </div>
            )}

            <div className="list-scroll">
                {loading && <p className="list-loading">Загружаем…</p>}

                {!loading && items.length === 0 && (
                    <div className="list-empty">
                        <div className="list-empty-icon">{emptyIcon}</div>
                        <p>{emptyText}</p>
                    </div>
                )}

                {/* Отфильтрованные элементы */}
                {!loading && visibleFiltered.map((item) => {
                    const isActiveWish = isWish && item.id === activeWishId;
                    const isActiveFav  = !isWish && item.id === activeFavoriteExpenseId;
                    const isActive     = isActiveWish || isActiveFav;
                    const isDeleting   = deletingId === item.id;

                    const catEmoji  = !isWish && item.category ? categoryEmoji(item.category) : '';
                    const catText   = !isWish && item.category ? categoryLabel(item.category) : '';
                    const pLabel    = !isWish && item.period
                        ? periodLabel(item.period as RecurringPeriod, item.period_days)
                        : '';

                    return (
                        <article className="list-item" key={item.id}>
                            <button
                                className="li-info as-link"
                                type="button"
                                onClick={() => handleRowClick(item)}
                            >
                                <span className={`li-name${isActive ? ' active-goal' : ''}`}>
                                    {catEmoji && (
                                        <span className="li-cat-emoji" aria-hidden>{catEmoji}</span>
                                    )}
                                    {item.title}
                                </span>

                                <div className="li-meta">
                                    <span className="li-date">{formatDate(item.created_at)}</span>
                                    {catText && (
                                        <span className="li-category-label">{catText}</span>
                                    )}
                                    {pLabel && (
                                        <span className="calc-period-badge calc-period-badge--sm">
                                            {pLabel}
                                        </span>
                                    )}
                                </div>
                            </button>

                            <div className="li-right">
                                {isActive && (
                                    <span
                                        className={`active-badge${isActiveFav ? ' active-badge--expense' : ''}`}
                                        title={isWish ? 'Активная цель' : 'Любимая трата'}
                                    />
                                )}
                                <span className="li-price">
                                    {formatMoney(item.price, item.currency)}
                                </span>
                                <button
                                    className="icon-btn"
                                    type="button"
                                    onClick={() => onEdit(item)}
                                    aria-label={`Редактировать ${item.title}`}
                                    disabled={!!deletingId}
                                >
                                    ✎
                                </button>
                                <button
                                    className="icon-btn danger"
                                    type="button"
                                    onClick={() => onDelete(item)}
                                    aria-label={`Удалить ${item.title}`}
                                    aria-busy={isDeleting}
                                    disabled={!!deletingId}
                                >
                                    {isDeleting ? <span className="spin-xs" /> : '×'}
                                </button>
                            </div>
                        </article>
                    );
                })}

                {/* Неактивные элементы (не прошедшие фильтр) */}
                {!loading && categoryFilter && otherItems.length > 0 && (
                    <>
                        <div style={{ padding: '12px 28px 4px', color: 'var(--muted)', fontSize: '12px', fontWeight: 800 }}>
                            Остальные траты
                        </div>
                        {otherItems.map((item) => {
                            const catEmoji = item.category ? categoryEmoji(item.category as ExpenseCategory) : '';
                            const catText  = item.category ? categoryLabel(item.category as ExpenseCategory) : '';
                            const pLabel   = item.period
                                ? periodLabel(item.period as RecurringPeriod, item.period_days)
                                : '';

                            return (
                                <article
                                    className="list-item"
                                    key={item.id}
                                    style={{ opacity: 0.4, pointerEvents: 'none', userSelect: 'none' }}
                                >
                                    <div className="li-info as-link">
                                        <span className="li-name">
                                            {catEmoji && (
                                                <span className="li-cat-emoji" aria-hidden>{catEmoji}</span>
                                            )}
                                            {item.title}
                                        </span>

                                        <div className="li-meta">
                                            <span className="li-date">{formatDate(item.created_at)}</span>
                                            {catText && (
                                                <span className="li-category-label">{catText}</span>
                                            )}
                                            {pLabel && (
                                                <span className="calc-period-badge calc-period-badge--sm">
                                                    {pLabel}
                                                </span>
                                            )}
                                        </div>
                                    </div>

                                    <div className="li-right">
                                        <span className="li-price">
                                            {formatMoney(item.price, item.currency)}
                                        </span>
                                        {/* Кнопки не показываем */}
                                    </div>
                                </article>
                            );
                        })}
                    </>
                )}

                {!loading && (
                    <button className="add-row" type="button" onClick={onAdd}>
                        <span className="add-plus">+</span>
                        {addLabel}
                    </button>
                )}
            </div>

            {/* Пагинация только для отфильтрованных элементов */}
            {!loading && totalPages > 1 && (
                <div className="pagination">
                    <div className="pagination-side">
                        {safePage > 1 && (
                            <button
                                type="button"
                                className="pagination-btn"
                                onClick={() => setPage((p) => p - 1)}
                                aria-label="Предыдущая страница"
                            >‹</button>
                        )}
                    </div>
                    <div className="pagination-side pagination-side-right">
                        {safePage < totalPages && (
                            <button
                                type="button"
                                className="pagination-btn"
                                onClick={() => setPage((p) => p + 1)}
                                aria-label="Следующая страница"
                            >›</button>
                        )}
                    </div>
                </div>
            )}
        </main>
    );
}