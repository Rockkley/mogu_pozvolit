import { useEffect, useState } from 'react';
import { TopBar } from '../../components/TopBar';
import type { Item, ItemKind } from '../../types/api';
import { formatDate, formatMoney } from '../../utils/format';

interface ItemsScreenProps {
    kind: ItemKind;
    items: Item[];
    activeWishId: string;
    loading: boolean;
    deletingId: string | null;
    onBack: () => void;
    onAdd: () => void;
    onEdit: (item: Item) => void;
    onDelete: (item: Item) => void;
    onSelectWish: (id: string) => void;
}

const ITEMS_PER_PAGE = 7;

export function ItemsScreen({
                                kind,
                                items,
                                activeWishId,
                                loading,
                                deletingId,
                                onBack,
                                onAdd,
                                onEdit,
                                onDelete,
                                onSelectWish,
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
        if (page > totalPages) {
            setPage(totalPages);
        }
    }, [page, totalPages]);

    const startIndex = (page - 1) * ITEMS_PER_PAGE;

    const visibleItems = items.slice(
        startIndex,
        startIndex + ITEMS_PER_PAGE,
    );

    return (
        <main className="screen list-screen">
            <TopBar title={title} onBack={onBack} />

            <div className="list-scroll">
                {loading && (
                    <p className="list-loading">Загружаем…</p>
                )}

                {!loading && items.length === 0 && (
                    <div className="list-empty">
                        <div className="list-empty-icon">{emptyIcon}</div>
                        <p>{emptyText}</p>
                    </div>
                )}

                {!loading &&
                    visibleItems.map((item) => {
                        const active =
                            isWish && item.id === activeWishId;
                        const isDeleting = deletingId === item.id;

                        return (
                            <article
                                className="list-item"
                                key={item.id}
                            >
                                <button
                                    className="li-info as-link"
                                    type="button"
                                    onClick={() =>
                                        isWish
                                            ? onSelectWish(item.id)
                                            : onEdit(item)
                                    }
                                >
                                    <span
                                        className={`li-name ${
                                            active
                                                ? 'active-goal'
                                                : ''
                                        }`}
                                    >
                                        {item.title}
                                    </span>

                                    <span className="li-date">
                                        {formatDate(
                                            item.created_at,
                                        )}
                                    </span>
                                </button>

                                <div className="li-right">
                                    {active && (
                                        <span
                                            className="active-badge"
                                            title="Активная цель"
                                        />
                                    )}

                                    <span className="li-price">
                                        {formatMoney(
                                            item.price,
                                            item.currency,
                                        )}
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
                                        {isDeleting ? (
                                            <span className="spin-xs" />
                                        ) : (
                                            '×'
                                        )}
                                    </button>
                                </div>
                            </article>
                        );
                    })}

                {!loading && (
                    <button
                        className="add-row"
                        type="button"
                        onClick={onAdd}
                    >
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
                                onClick={() =>
                                    setPage((p) => p - 1)
                                }
                                aria-label="Предыдущая страница"
                            >
                                ‹
                            </button>
                        )}
                    </div>

                    <div className="pagination-side pagination-side-right">
                        {page < totalPages && (
                            <button
                                type="button"
                                className="pagination-btn"
                                onClick={() =>
                                    setPage((p) => p + 1)
                                }
                                aria-label="Следующая страница"
                            >
                                ›
                            </button>
                        )}
                    </div>
                </div>
            )}
        </main>
    );
}