import { formatMoney } from '../utils/format';
import type { Item } from '../types/api';

interface FavouriteExpensePillProps {
    expense: Item;
    isShuffled: boolean;
    onRestore: () => void;
}

export function FavouriteExpensePill({ expense, isShuffled, onRestore }: FavouriteExpensePillProps) {
    return (
        <button
            className={`fav-pill ${isShuffled ? 'is-shuffled' : ''}`}
            type="button"
            onClick={isShuffled ? onRestore : undefined}
            disabled={!isShuffled}
        >
            <span className="fav-pill__left">
                <span className="fav-pill__label">Любимая трата</span>
                <span className="fav-pill__name">{expense.title}</span>
            </span>
            <span className="fav-pill__right">
                <span className="fav-pill__price">
                    {formatMoney(expense.price, expense.currency)}
                </span>
                {isShuffled && <span className="fav-pill__action">↩</span>}
            </span>
        </button>
    );
}