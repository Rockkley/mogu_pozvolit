import { useState } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

type HomeNavTarget = 'wishes' | 'expenses' | 'calculator' | 'settings';

interface HomeScreenProps {
    firstName: string;
    wishes: Item[];
    expenses: Item[];
    activeWishId: string;
    calcData: CalculateResult | null;
    onNavigate: (screen: HomeNavTarget) => void;
    onShuffle: () => void;
    shuffledPair: { wish: WishEquivalent; equivalent: Equivalent } | null;
}

export function HomeScreen({
                               firstName,
                               wishes,
                               expenses,
                               activeWishId,
                               calcData,
                               onNavigate,
                               onShuffle,
                               shuffledPair,
                           }: HomeScreenProps) {
    // flashKey is incremented on each shuffle.
    // Changing the `key` prop on a JSX element forces React to unmount the old
    // node and mount a fresh one — this is the idiomatic React equivalent of the
    // vanilla `void el.offsetWidth` reflow trick that restarts CSS animations.
    const [flashKey, setFlashKey] = useState(0);

    const handleShuffle = () => {
        setFlashKey((k) => k + 1);
        onShuffle();
    };

    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0];
    const calcWish =
        shuffledPair?.wish ??
        calcData?.wishes.find((w) => w.wish_title === activeWish?.title);
    const equivalents = calcWish?.equivalents.filter((eq) => eq.count > 0) ?? [];
    const bestEquivalent =
        shuffledPair?.equivalent ??
        equivalents.find((eq) => eq.is_best) ??
        equivalents[0];

    const displayTitle = shuffledPair?.wish.wish_title ?? activeWish?.title;
    const displayPrice = shuffledPair?.wish
        ? formatMoney(shuffledPair.wish.wish_price, shuffledPair.wish.wish_currency)
        : activeWish
            ? formatMoney(activeWish.price_base || activeWish.price, activeWish.currency)
            : '';

    const favExpense = bestEquivalent?.expense_title;

    return (
        <main className="screen home-screen">
            {/* ── Header ─────────────────────────────────────────────────── */}
            <section className="home-title-area">
                <div>
                    <div className="home-logo">
                        Могу <span>Позволить</span>
                    </div>
                    <p className="home-user">{firstName ? `Привет, ${firstName}` : 'Привет!'}</p>
                </div>
                {/* No logout button here — accessible from Settings */}
                <button
                    className="settings-btn"
                    type="button"
                    aria-label="Настройки"
                    title="Настройки"
                    onClick={() => onNavigate('settings')}
                >
                    ⚙
                </button>
            </section>

            {/* ── Active wish title ───────────────────────────────────────── */}
            {/* key={"goal-" + flashKey} remounts the h2, restarting the CSS animation */}
            <p className="goal-label">Цель сейчас</p>
            <h2
                key={`goal-${flashKey}`}
                className={`goal-name${displayTitle ? '' : ' empty'}${flashKey > 0 ? ' ob-flash' : ''}`}
            >
                {displayTitle || (wishes.length ? 'Выберите цель' : 'Пока нет целей')}
            </h2>

            {/* ── Orange block ────────────────────────────────────────────── */}
            <section className="orange-block">
                {activeWish ? (
                    // key remount restarts ob-flash animation on the entire price block
                    <div key={flashKey} className={flashKey > 0 ? 'ob-flash' : undefined}>
                        <div className="ob-price">{displayPrice}</div>
                        {bestEquivalent ? (
                            <>
                                <button
                                    className="ob-or-btn"
                                    type="button"
                                    onClick={handleShuffle}
                                    aria-label="Показать случайный расчёт"
                                >
                                    — или —
                                </button>
                                <div className="ob-equiv">
                                    {bestEquivalent.count.toLocaleString('ru-RU')}{' '}
                                    {bestEquivalent.expense_title}
                                </div>
                            </>
                        ) : (
                            <div className="ob-or">Добавьте траты для расчёта</div>
                        )}
                    </div>
                ) : (
                    <div className="ob-empty">
                        Добавьте цель и трату, чтобы увидеть расчёт
                    </div>
                )}
            </section>

            {/* ── Favourite expense ───────────────────────────────────────── */}
            {favExpense && (
                <p className="fav-row">
                    <span className="fav-label">Любимая трата</span>
                    <span className="fav-name">{favExpense}</span>
                </p>
            )}

            {/* ── Navigation rows ─────────────────────────────────────────── */}
            <button
                className="nav-row divrow"
                type="button"
                onClick={() => onNavigate('wishes')}
            >
                <span className="nav-row-label">Добавить цели</span>
                <span className="dot dot-orange" />
            </button>
            <button
                className="nav-row divrow"
                type="button"
                onClick={() => onNavigate('expenses')}
            >
                <span className="nav-row-label">Добавить траты</span>
                <span className="dot dot-green" />
            </button>

            {/* ── Primary CTA ─────────────────────────────────────────────── */}
            <div className="calc-btn-wrap">
                <button
                    className="btn-stamp"
                    type="button"
                    disabled={!wishes.length || !expenses.length}
                    onClick={() => onNavigate('calculator')}
                >
                    Посчитать
                </button>
            </div>
        </main>
    );
}