import { TopBar } from '../../components/TopBar';
import type { Item, ItemKind } from '../../types/api';
import { formatDate, formatMoney } from '../../utils/format';

interface ItemsScreenProps {
    kind: ItemKind;
    items: Item[];
    activeWishId: string;
    loading: boolean;
    onBack: () => void;
    onAdd: () => void;
    onEdit: (item: Item) => void;
    onDelete: (item: Item) => void;
    onSelectWish: (id: string) => void;
}

export function ItemsScreen({ kind, items, activeWishId, loading, onBack, onAdd, onEdit, onDelete, onSelectWish }: ItemsScreenProps) {
    const isWish = kind === 'wish';
    const title = isWish ? 'Цели' : 'Траты';
    const emptyIcon = isWish ? '🎯' : '☕';
    const emptyText = isWish ? 'Целей пока нет. Добавьте первую!' : 'Трат пока нет. Добавьте регулярную трату!';

    return (
        <main className="screen list-screen">
            <TopBar title={title} onBack={onBack} />
            <div className="list-scroll">
                {loading ? <p className="list-loading">Загружаем…</p> : null}
                {!loading && items.length === 0 ? (
                    <div className="list-empty"><div className="list-empty-icon">{emptyIcon}</div><p>{emptyText}</p></div>
                ) : null}
                {items.map((item) => {
                    const active = isWish && item.id === activeWishId;
                    return (
                        <article className="list-item" key={item.id}>
                            <button className="li-info as-link" type="button" onClick={() => (isWish ? onSelectWish(item.id) : onEdit(item))}>
                                <span className={`li-name ${active ? 'active-goal' : ''}`}>{item.title}</span>
                                <span className="li-date">{formatDate(item.created_at)}</span>
                            </button>
                            <div className="li-right">
                                {active ? <span className="active-badge" title="Активная цель" /> : null}
                                <span className="li-price">{formatMoney(item.price, item.currency)}</span>
                                <button className="icon-btn" type="button" onClick={() => onEdit(item)} aria-label="Редактировать">✎</button>
                                <button className="icon-btn danger" type="button" onClick={() => onDelete(item)} aria-label="Удалить">×</button>
                            </div>
                        </article>
                    );
                })}
            </div>
            <button className="add-row" type="button" onClick={onAdd}><span className="add-plus">+</span>{isWish ? 'Добавить цель' : 'Добавить трату'}</button>
        </main>
    );
}
