import { useState } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

type HomeNavTarget = 'wishes' | 'expenses' | 'calculator' | 'settings';

export interface ShuffleState {
    wish: WishEquivalent | null;
    equivalent: Equivalent | null;
}

interface HomeScreenProps {
    nickname: string;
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

/** Склонение слова "год" */
function yearsLabel(n: number): string {
    const lastTwo = n % 100;
    const lastOne = n % 10;
    if (lastTwo >= 11 && lastTwo <= 19) return 'лет';
    if (lastOne === 1) return 'год';
    if (lastOne >= 2 && lastOne <= 4) return 'года';
    return 'лет';
}

/* Возвращает строку с количеством и названием траты, для регулярных трат, кратных 12 – в годах
  Для регулярных трат, если количество >= 12 и дробная часть года
 >= 0.9 или <= 0.1, округляет до целых лет. */
function getCountLabel(equiv: Equivalent): string {
    const { count, expense_title: title, expense_kind } = equiv;

    if (expense_kind === 'recurring' && count >= 12) {
        const years = count / 12;
        const frac = years - Math.floor(years);
        // Округляем только если близко к целому
        if (frac >= 0.9 || frac <= 0.1) {
            const rounded = Math.round(years);
            return `${rounded} ${yearsLabel(rounded)} ${title}`;
        }
    }

    // Обычный вывод (месяцы или штуки)
    return `${count.toLocaleString('ru-RU')} ${title}`;
}

/** Формирует описание цены за единицу траты (за период или за штуку) */
function getExpensePriceLabel(equiv: Equivalent, baseCurrency?: string): string {
    const price = equiv.expense_price_base || equiv.expense_price;
    const currency = equiv.expense_price_base
        ? (baseCurrency ?? equiv.expense_currency)
        : equiv.expense_currency;
    const formatted = formatMoney(price, currency);

    if (equiv.expense_kind === 'recurring') {
        if (equiv.period === 'weekly') return `${formatted} в неделю`;
        if (equiv.period === 'monthly') return `${formatted} в месяц`;
        if (equiv.period === 'every_n_days' && equiv.period_days) return `${formatted} раз в ${equiv.period_days} дн.`;
        return `${formatted} (регулярная)`;
    }
    return `${formatted} за 1 шт`;
}

export function HomeScreen({
                               nickname,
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

    const rotate180 = () => setArrowRotation((r) => r + 180);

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
        if (!(e.buttons & 1)) return;
        if (!pressed) return;
        rotate180();
        setPressed(false);
    };

    const handleShuffle = () => {
        setFlashKey((k) => k + 1);
        onShuffle();
    };

    // ── Active wish & favourite expense (user picks) ──────────────────────────
    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    // ── Display wish ──────────────────────────────────────────────────────────
    const displayWish = shuffle.wish ?? null;
    const baseCurrency = calcData?.base_currency;

    const displayPrice = (() => {
        if (displayWish) {
            const price = displayWish.wish_price_base || displayWish.wish_price;
            const currency = displayWish.wish_price_base
                ? (baseCurrency ?? displayWish.wish_currency)
                : displayWish.wish_currency;
            return formatMoney(price, currency);
        }
        if (activeWish) {
            const price = activeWish.price_base || activeWish.price;
            const currency = activeWish.price_base
                ? (baseCurrency ?? activeWish.currency)
                : activeWish.currency;
            return formatMoney(price, currency);
        }
        return '';
    })();

    const displayTitle = displayWish?.wish_title ?? activeWish?.title;

    // ── Display equivalent ────────────────────────────────────────────────────
    const baseCalcWish =
        calcData?.wishes.find(
            (w) => w.wish_title === (displayWish?.wish_title ?? activeWish?.title),
        ) ?? null;

    const findEquiv = (
        targetEquivalents: Equivalent[],
        preferTitle?: string | null,
        allowZero = false,
    ): Equivalent | undefined => {
        const pool = allowZero ? targetEquivalents : targetEquivalents.filter((eq) => eq.count > 0);

        if (preferTitle) {
            const matched = pool.find((eq) => eq.expense_title === preferTitle);
            if (matched) return matched;
            if (allowZero) {
                const zeroMatch = targetEquivalents.find((eq) => eq.expense_title === preferTitle);
                if (zeroMatch) return zeroMatch;
            }
            // Не нашли — не подставляем другую трату
            return undefined;
        }

        if (activeFavExpense) {
            const fav = pool.find((eq) => eq.expense_title === activeFavExpense.title);
            if (fav) return fav;
            if (allowZero) {
                const favZero = targetEquivalents.find((eq) => eq.expense_title === activeFavExpense.title);
                if (favZero) return favZero;
            }
        }

        return pool.find((eq) => eq.is_best) ?? pool[0];
    };

    let displayEquiv: Equivalent | undefined;

    if (shuffle.equivalent) {
        const preferredTitle = shuffle.equivalent.expense_title;
        displayEquiv = baseCalcWish
            ? findEquiv(baseCalcWish.equivalents, preferredTitle, false)
            : undefined;
    } else if (baseCalcWish) {
        if (activeFavExpense) {
            displayEquiv = findEquiv(baseCalcWish.equivalents, activeFavExpense.title, true);
            // Если любимая трата не найдена в ответе, создаём фейковый эквивалент с count = 0
            if (!displayEquiv) {
                displayEquiv = {
                    expense_title: activeFavExpense.title,
                    expense_price: activeFavExpense.price,
                    expense_currency: activeFavExpense.currency,
                    expense_price_base: activeFavExpense.price_base,
                    expense_created_at: activeFavExpense.created_at,
                    expense_kind: activeFavExpense.expense_kind,
                    category: activeFavExpense.category,
                    period: activeFavExpense.period,
                    period_days: activeFavExpense.period_days,
                    count: 0,
                    is_best: false,
                };
            }
        } else {
            displayEquiv = findEquiv(baseCalcWish.equivalents, null, false);
        }
    }

    // ── Условия показа кнопок восстановления ─────────────────────────────────
    const wishIsShuffled = !!shuffle.wish;
    const wishDiffers =
        wishIsShuffled &&
        activeWish !== null &&
        displayWish?.wish_title !== activeWish.title;
    const canRestoreWish = !!activeWish;

    const expenseIsShuffled =
        !!shuffle.equivalent &&
        activeFavExpense !== null &&
        shuffle.equivalent.expense_title !== activeFavExpense.title;

    const handleRestoreWish = () => {
        onRestoreWish();
    };
    const handleRestoreExpense = () => {
        onRestoreExpense();
    };

    return (
        <main className="screen home-screen">
            {/* ── Header ──────────────────────────────────────────────────── */}
            <section className="home-title-area">
                <div>
                    <div className="home-logo">Могу <span>Позволить</span></div>
                    <p className="home-user">{nickname ? `Привет, ${nickname}` : 'Привет!'}</p>
                </div>
                <button
                    className="settings-btn"
                    type="button"
                    aria-label="Настройки"
                    onClick={() => onNavigate('settings')}
                >⚙</button>
            </section>

            {/* ── "Цель сейчас" label ──────────────────────────────────────── */}
            <span className="goal-label">Цель сейчас:</span>
            <div className="goal-frame-title">
                <h2
                    key={`goal-${flashKey}`}
                    className={`goal-name${displayTitle ? '' : ' empty'} fade-scale-in`}
                >
                    {displayTitle || (wishes.length ? 'Выберите цель' : 'Пока нет целей')}
                </h2>

                <button
                    className={`restore-wish-btn${
                        wishDiffers && canRestoreWish ? '' : ' restore-wish-btn--hidden'
                    }`}
                    type="button"
                    disabled={!canRestoreWish}
                    onClick={handleRestoreWish}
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
                        <div
                            key={`top-${flashKey}`}
                            className={`ob-top fade-scale-in`}
                        >
                            <div className="ob-price">{displayPrice}</div>
                        </div>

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

                                <div
                                    key={`bot-${flashKey}`}
                                    className={`ob-bottom fade-scale-in`}
                                >
                                    <div className="ob-equiv">
                                        <span className="ob-equiv-main">
                                            {getCountLabel(displayEquiv)}
                                        </span>
                                        <span className="ob-equiv-price">
                                            {getExpensePriceLabel(displayEquiv, baseCurrency)}
                                        </span>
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
                    disabled={!expenseIsShuffled}
                    onClick={expenseIsShuffled ? handleRestoreExpense : undefined}
                    aria-label={
                        expenseIsShuffled
                            ? 'Вернуться к любимой трате'
                            : 'Любимая трата (выбрана)'
                    }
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