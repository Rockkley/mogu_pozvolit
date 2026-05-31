import { useState } from 'react';
import type React from 'react';
import type { Item, ItemKind } from '../../types/api';
import { formatPriceInput, parsePriceInput } from '../../utils/price';

interface ItemModalProps {
    kind: ItemKind;
    item?: Item;
    currencies: string[];
    defaultCurrency: string;
    pending: boolean;
    onClose: () => void;
    onSubmit: (payload: { title: string; price: number; currency: string }) => void;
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
    const title = item
        ? `Редактировать ${kind === 'wish' ? 'цель' : 'трату'}`
        : `Добавить ${kind === 'wish' ? 'цель' : 'трату'}`;

    const [priceText, setPriceText] = useState(() => formatPriceInput(item?.price));

    const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
        event.preventDefault();
        const form = new FormData(event.currentTarget);
        onSubmit({
            title: String(form.get('title')).trim(),
            price: parsePriceInput(priceText),
            currency: String(form.get('currency') || defaultCurrency),
        });
    };

    return (
        <div
            className="modal-backdrop"
            role="presentation"
            onMouseDown={(event) => event.target === event.currentTarget && onClose()}
        >
            <section
                className="modal"
                role="dialog"
                aria-modal="true"
                aria-labelledby="item-modal-title"
            >
                <div className="modal-head">
                    <h2 id="item-modal-title">{title}</h2>
                    <button
                        type="button"
                        className="modal-close"
                        onClick={onClose}
                        aria-label="Закрыть"
                    >
                        ×
                    </button>
                </div>
                <form className="auth-form" onSubmit={handleSubmit}>
                    <label>
                        <span className="f-label">Название</span>
                        <input
                            className="f-input"
                            name="title"
                            defaultValue={item?.title ?? ''}
                            placeholder={
                                kind === 'wish' ? 'Например, велосипед' : 'Например, кофе'
                            }
                            required
                        />
                    </label>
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
                                    <option key={c} value={c}>
                                        {c}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                    <button className="btn-main" disabled={pending}>
                        {pending ? (
                            <span className="spin" />
                        ) : item ? (
                            'Сохранить изменения'
                        ) : (
                            'Сохранить'
                        )}
                    </button>
                </form>
            </section>
        </div>
    );
}