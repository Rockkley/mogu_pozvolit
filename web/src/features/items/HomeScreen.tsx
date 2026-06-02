import { useState } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

type HomeNavTarget = 'wishes' | 'expenses' | 'calculator' | 'settings';

export interface ShuffleState {
    wish: WishEquivalent | null;
    equivalent: Equivalent | null;
}

interface HomeScreenProps {
    firstName: string;
    wishes: Item[];
    expenses: Item[];
    activeWishId: string;
    activeFavoriteExpenseId: string;
    calcData: CalculateResult | null;
    shuffle: ShuffleState;
    onNavigate: (screen: HomeNavTarget) => void;
    onShuffle: () => void;
    onRestoreWish: () => void;
    onRestoreExpense: () => void;
}

export function HomeScreen({
                               firstName,
                               wishes,
                               expenses,
                               activeWishId,
                               activeFavoriteExpenseId,
                               calcData,
                               shuffle,
                               onNavigate,
                               onShuffle,
                               onRestoreWish,
                               onRestoreExpense,
                           }: HomeScreenProps) {
    const [flashKey, setFlashKey] = useState(0);
    const [arrowRotation, setArrowRotation] = useState(0);
    const [pressed, setPressed] = useState(false);
    const rotate180 = () => {
        setArrowRotation((r) => r + 180);
    };

    const handleMouseDown = () => {
        rotate180();
        setPressed(true);
    };

    const handleMouseUp = () => {
        if (!pressed) return;

        rotate180();
        setPressed(false);
    };

    const handleMouseLeave = (e: React.MouseEvent<HTMLButtonElement>) => {
        if (!(e.buttons & 1)) return; // левая кнопка уже не зажата

        if (!pressed) return;

        rotate180();
        setPressed(false);
    };


    const handleShuffle = () => {
        setFlashKey((k) => k + 1);
        onShuffle();
    };

    // ── Active wish (user pick) ───────────────────────────────────────────────
    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;

    // ── Favourite expense (user pick) ─────────────────────────────────────────
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    // ── Display wish: shuffle overrides only the wish slot ────────────────────
    const displayWish = shuffle.wish ?? null;
    const displayTitle = displayWish?.wish_title ?? activeWish?.title;
    const displayPrice = displayWish
        ? formatMoney(displayWish.wish_price, displayWish.wish_currency)
        : activeWish
            ? formatMoney(activeWish.price_base || activeWish.price, activeWish.currency)
            : '';

    // ── Display equiv: shuffle overrides only the expense slot ────────────────
    const baseCalcWish =
        calcData?.wishes.find(
            (w) => w.wish_title === (displayWish?.wish_title ?? activeWish?.title),
        ) ?? null;

    let displayEquiv: Equivalent | undefined;
    if (shuffle.equivalent) {
        displayEquiv = shuffle.equivalent;
    } else if (baseCalcWish) {
        const pos = baseCalcWish.equivalents.filter((eq) => eq.count > 0);
        displayEquiv = activeFavExpense
            ? (pos.find((eq) => eq.expense_title === activeFavExpense.title) ??
                pos.find((eq) => eq.is_best) ??
                pos[0])
            : (pos.find((eq) => eq.is_best) ?? pos[0]);
    }

    const wishIsShuffled = !!shuffle.wish;
    const canRestoreWish = !!activeWish;
    const expenseIsShuffled = !!shuffle.equivalent;

    return (
        <main className="screen home-screen">
            {/* ── Header ──────────────────────────────────────────────────── */}
            <section className="home-title-area">
                <div>
                    <div className="home-logo">Могу <span>Позволить</span></div>
                    <p className="home-user">{firstName ? `Привет, ${firstName}` : 'Привет!'}</p>
                </div>
                <button
                    className="settings-btn"
                    type="button"
                    aria-label="Настройки"
                    onClick={() => onNavigate('settings')}
                >⚙</button>
            </section>

            {/* ── "Цель сейчас" label ──────────────────────────────────────── */}
            {/* ── Goal title embedded into orange block border ─────────────── */}
            <span className="goal-label">Цель сейчас:</span>
            <div className="goal-frame-title">

                <h2
                    key={`goal-${flashKey}`}
                    className={`goal-name${displayTitle ? '' : ' empty'}${flashKey > 0 ? ' ob-flash' : ''}`}
                >
                    {displayTitle || (wishes.length ? 'Выберите цель' : 'Пока нет целей')}
                </h2>

                <button
                    className={`restore-wish-btn${wishIsShuffled && canRestoreWish ? '' : ' restore-wish-btn--hidden'}`}
                    type="button"
                    disabled={!canRestoreWish}
                    onClick={onRestoreWish}
                    aria-label="Вернуться к выбранной цели"
                    title="Вернуться к выбранной цели"
                >
                    📍
                </button>
            </div>

            {/* ── Orange block: two-tone split ─────────────────────────────── */}
            <section className="orange-block">
                {activeWish ? (
                    <>
                        {/* Top half — wish price on paper background */}
                        <div
                            key={`top-${flashKey}`}
                            className={`ob-top${flashKey > 0 ? ' ob-flash' : ''}`}
                        >
                            <div className="ob-price">{displayPrice}</div>
                        </div>

                        {/* Divider / shuffle button */}
                        {displayEquiv ? (
                            <>
                                <button
                                    className="ob-or-btn"
                                    type="button"
                                    onClick={handleShuffle}
                                    onMouseDown={handleMouseDown}
                                    onMouseUp={handleMouseUp}
                                    onMouseLeave={handleMouseLeave}
                                    style={{
                                        '--arrow-rotate': `${arrowRotation}deg`,
                                    } as React.CSSProperties}
                                >
                                    — или —
                                </button>

                                {/* Bottom half — expense count on warm cream */}
                                <div
                                    key={`bot-${flashKey}`}
                                    className={`ob-bottom${flashKey > 0 ? ' ob-flash' : ''}`}
                                >
                                    <div className="ob-equiv">
                                        {displayEquiv.count.toLocaleString('ru-RU')}{' '}
                                        {displayEquiv.expense_title}
                                    </div>
                                </div>
                            </>
                        ) : (
                            <div className="ob-or">Добавьте траты для расчёта</div>
                        )}
                    </>
                ) : (
                    <div className="ob-empty">Добавьте цель и трату, чтобы увидеть расчёт</div>
                )}
            </section>

            {/* ── Favourite expense row ────────────────────────────────────── */}
            {activeFavExpense && (
                <button
                    className={`fav-row fav-row--btn${expenseIsShuffled ? ' fav-row--shuffled' : ''}`}
                    type="button"
                    onClick={onRestoreExpense}
                    aria-label="Показать любимую трату"
                    title={expenseIsShuffled ? 'Вернуться к любимой трате' : undefined}
                >
                    <span className="fav-label">Любимая трата</span>
                    <span className="fav-name">{activeFavExpense.title}</span>
                    <span className="fav-price">
                        {formatMoney(activeFavExpense.price, activeFavExpense.currency)}
                    </span>
                    {expenseIsShuffled && (
                        <span className="fav-restore-hint" aria-hidden>↩</span>
                    )}
                </button>
            )}

            {/* ── Navigation rows ──────────────────────────────────────────── */}
            <button className="nav-row divrow" type="button" onClick={() => onNavigate('wishes')}>
                <span className="nav-row-label">Добавить цели</span>
                <span className="dot dot-orange" />
            </button>
            <button className="nav-row divrow" type="button" onClick={() => onNavigate('expenses')}>
                <span className="nav-row-label">Добавить траты</span>
                <span className="dot dot-green" />
            </button>

            {/* ── Primary CTA ──────────────────────────────────────────────── */}
            <div className="calc-btn-wrap">
                <button
                    className="btn-stamp"
                    type="button"
                    disabled={!wishes.length || !expenses.length}
                    onClick={() => onNavigate('calculator')}
                >Расчёт</button>
            </div>
        </main>
    );
}