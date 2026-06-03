import { useEffect, useState } from 'react';
import { TopBar } from '../../components/TopBar';
import type { Item, ItemKind, RecurringPeriod } from '../../types/api';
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

const ITEMS_PER_PAGE = 7;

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
    const [page, setPage] = useState(1);

    const isWish = kind === 'wish';
    const title = isWish ? 'Цели' : 'Траты';
    const emptyIcon = isWish ? '🎯' : '☕';
    const emptyText = isWish
        ? 'Целей пока нет. Добавьте первую!'
        : 'Трат пока нет. Добавьте регулярную трату!';
    const addLabel = isWish ? 'Добавить цель' : 'Добавить трату';

    const totalPages = Math.max(1, Math.ceil(items.length / ITEMS_PER_PAGE));

    useEffect(() => {
        if (page > totalPages) setPage(totalPages);
    }, [page, totalPages]);

    const startIndex = (page - 1) * ITEMS_PER_PAGE;
    const visibleItems = items.slice(startIndex, startIndex + ITEMS_PER_PAGE);

    const handleRowClick = (item: Item) => {
        if (isWish) onSelectWish(item.id);
        else onSelectExpense(item.id);
    };

    return (
        <main className="screen list-screen">
            <TopBar title={title} onBack={onBack} />

            <div className="list-scroll">
                {loading && <p className="list-loading">Загружаем…</p>}

                {!loading && items.length === 0 && (
                    <div className="list-empty">
                        <div className="list-empty-icon">{emptyIcon}</div>
                        <p>{emptyText}</p>
                    </div>
                )}

                {!loading && visibleItems.map((item) => {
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
                                    {item.title}
                                </span>
                                <div className="li-meta">
                                    <span className="li-date">{formatDate(item.created_at)}</span>
                                    {catText && (
                                        <span className="li-category">
                                            {catEmoji && <span>{catEmoji}</span>}
                                            {catText}
                                        </span>
                                    )}
                                    {pLabel && (
                                        <span className="li-period">{pLabel}</span>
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

                {!loading && (
                    <button className="add-row" type="button" onClick={onAdd}>
                        <span className="add-plus">+</span>
                        {addLabel}
                    </button>
                )}
            </div>

            {!loading && totalPages > 1 && (
                <div className="pagination">
                    <div className="pagination-side">
                        {page > 1 && (
                            <button
                                type="button"
                                className="pagination-btn"
                                onClick={() => setPage((p) => p - 1)}
                                aria-label="Предыдущая страница"
                            >‹</button>
                        )}
                    </div>
                    <div className="pagination-side pagination-side-right">
                        {page < totalPages && (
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