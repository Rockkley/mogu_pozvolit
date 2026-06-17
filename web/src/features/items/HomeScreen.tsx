import { useState, useRef, useEffect } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

type HomeNavTarget = 'wishes' | 'expenses' | 'calculator' | 'settings' | 'audit';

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
    canShuffle: boolean;
    onNavigate: (screen: HomeNavTarget) => void;
    onShuffle: (currentWishTitle: string, currentExpenseTitle: string) => void;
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

/** Возвращает числовое значение для счётчика и текст */
function getCountParts(equiv: Equivalent): { numericValue: number; label: string } {
    const { count, expense_title: title, expense_kind } = equiv;

    if (expense_kind === 'recurring' && count >= 12) {
        const years = count / 12;
        const frac = years - Math.floor(years);
        if (frac >= 0.9 || frac <= 0.1) {
            const rounded = Math.round(years);
            return { numericValue: rounded, label: `${yearsLabel(rounded)} ${title}` };
        }
    }

    return { numericValue: count, label: title };
}

/** Формирует описание цены за единицу траты */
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

/** URL изображения категории, работает и в dev (base='/'), и в prod (base='/static/'). */
function categoryImageUrl(category: string): string {
    return `${import.meta.env.BASE_URL}categories/${category}.webp`;
}

/** Иконки для кнопок действий (data URI, можно заменить на свои файлы) */
const ICONS = {
    goal: `${import.meta.env.BASE_URL}icons/goal.webp`,
    expense: `${import.meta.env.BASE_URL}icons/expense.webp`,
    audit: `${import.meta.env.BASE_URL}icons/audit.webp`,
};

/** Компонент плавного счётчика — всегда стартует с 0 */
function AnimatedNumber({ target }: { target: number }) {
    const [display, setDisplay] = useState(target);
    const prevTargetRef = useRef(target);
    const frameRef = useRef<number | null>(null);

    useEffect(() => {
        if (target === prevTargetRef.current) return;
        prevTargetRef.current = target;

        const start = 0;
        const duration = 200;
        const startTime = performance.now();

        const step = (now: number) => {
            const elapsed = now - startTime;
            const progress = Math.min(elapsed / duration, 1);
            const current = Math.round(start + (target - start) * progress);
            setDisplay(current);

            if (progress < 1) {
                frameRef.current = requestAnimationFrame(step);
            } else {
                setDisplay(target);
            }
        };

        frameRef.current = requestAnimationFrame(step);
        return () => {
            if (frameRef.current) cancelAnimationFrame(frameRef.current);
        };
    }, [target]);

    return <>{display.toLocaleString('ru-RU')}</>;
}

export function HomeScreen({
                               nickname,
                               wishes,
                               expenses,
                               activeWishId,
                               activeFavoriteExpenseId,
                               calcData,
                               shuffle,
                               canShuffle,
                               onNavigate,
                               onShuffle,
                               onRestoreWish,
                               onRestoreExpense,
                           }: HomeScreenProps) {
    const [arrowRotation, setArrowRotation] = useState(0);
    const [arrowScale, setArrowScale] = useState(1);
    const [pressed, setPressed] = useState(false);

    const handleMouseDown = () => {
        setArrowScale(0.8);
        setPressed(true);
    };
    const handleMouseUp = () => {
        if (!pressed) return;
        setPressed(false);
        setArrowScale(1);
        setArrowRotation((r) => r + 360);
    };
    const handleMouseLeave = (e: React.MouseEvent<HTMLButtonElement>) => {
        if (!(e.buttons & 1)) return;
        if (!pressed) return;
        setPressed(false);
        setArrowScale(1);
    };

    const handleShuffle = () => {
        onShuffle(
            displayTitle ?? '',
            displayEquiv?.expense_title ?? '',
        );
    };

    const handleRestoreWish = () => {
        onRestoreWish();
    };
    const handleRestoreExpense = () => {
        onRestoreExpense();
    };

    // ── Active wish & favourite expense ──────────────────────────
    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    // ── Display wish ────────────────────────────────────────────
    const displayWish = shuffle.wish ?? null;
    const baseCurrency = calcData?.base_currency;

    const displayTitle = displayWish?.wish_title ?? activeWish?.title;

    const baseCalcWish =
        calcData?.wishes.find((w) => w.wish_title === displayTitle) ?? null;

    const displayPrice = (() => {
        if (displayWish) {
            const source = baseCalcWish ?? displayWish;
            const price = source.wish_price_base || source.wish_price;
            const currency = source.wish_price_base
                ? (baseCurrency ?? source.wish_currency)
                : source.wish_currency;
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

    // ── Display equivalent ─────────────────────────────────────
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

    // ── Плавная смена фона ────────────────────────────────────
    const [bgKey, setBgKey] = useState(0);
    useEffect(() => {
        if (displayEquiv) {
            setBgKey(k => k + 1);
        }
    }, [displayEquiv?.category]);

    // ── Условия показа кнопок восстановления ─────────────────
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

    // ── Размер шрифта метки в оранжевом блоке ────────────────
    const equivParts = displayEquiv ? getCountParts(displayEquiv) : null;
    const equivLabelSizeClass = !equivParts ? ''
        : equivParts.label.length > 20 ? 'ob-equiv-main--xs'
            : equivParts.label.length > 10 ? 'ob-equiv-main--sm'
                : '';

    return (
        <main className="screen home-screen">
            {/* ── Header ──────────────────────────────────────── */}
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
                >⚙
                </button>
            </section>

            {/* ── "Цель сейчас" label ────────────────────────── */}
            <span className="goal-label">Цель сейчас:</span>
            <div className="goal-frame-title">
                <h2
                    key={displayTitle || 'empty'}
                    className={`goal-name${displayTitle ? '' : ' empty'} fade-in-text`}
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

            {/* ── Orange block ────────────────────────────────── */}
            <section className="orange-block">
                {activeWish ? (
                    <>
                        <div className="ob-top">
                            <div
                                key={displayPrice || 'empty'}
                                className="ob-price counter-spin"
                            >
                                {displayPrice}
                            </div>
                        </div>

                        <button
                            className="ob-or-btn"
                            type="button"
                            disabled={!canShuffle}
                            onClick={handleShuffle}
                            onMouseDown={handleMouseDown}
                            onMouseUp={handleMouseUp}
                            onMouseLeave={handleMouseLeave}
                            style={{
                                '--arrow-rotate': `${arrowRotation}deg`,
                                '--arrow-scale': arrowScale,
                            } as React.CSSProperties}
                            title={canShuffle ? 'Показать другую цель / трату' : 'Нечего перемешивать'}
                        >
                            <span className="icon">═</span> или <span className="icon">═</span>
                        </button>

                        <div
                            className="ob-bottom"
                            style={!displayEquiv ? {justifyContent: 'center'} : undefined}
                        >
                            {displayEquiv && (
                                <div
                                    key={bgKey}
                                    className="ob-category-bg"
                                    aria-hidden="true"
                                    style={{
                                        backgroundImage: `url(${categoryImageUrl(displayEquiv.category)})`,
                                        backgroundSize: 'cover',
                                        backgroundPosition: 'center',
                                        position: 'absolute',
                                        inset: 0,
                                        zIndex: 0,
                                        animation: 'bg-fade-in 0.3s ease-in-out',
                                    }}
                                />
                            )}

                            {displayEquiv && equivParts ? (
                                <div className="ob-equiv" style={{position: 'relative', zIndex: 1}}>
                                    <span className="ob-equiv-row">
                                            <span className="ob-equiv-main">
                                            <AnimatedNumber target={equivParts.numericValue}/>
                                        </span>
                                        <span
                                            key={`${displayEquiv.expense_title}-${displayEquiv.count}`}
                                            className={`ob-equiv-main${equivLabelSizeClass ? ` ${equivLabelSizeClass}` : ''} fade-in-text`}
                                        >
                                            {' '}{equivParts.label}
                                        </span>
                                    </span>
                                    <span className="ob-equiv-price">
                                        {getExpensePriceLabel(displayEquiv, baseCurrency)}
                                    </span>
                                </div>
                            ) : (
                                <div className="add-spending">Добавьте траты для расчёта</div>
                            )}
                        </div>
                    </>
                ) : (
                    <div className="ob-empty">Добавьте цель и трату, чтобы увидеть расчёт</div>
                )}
            </section>

            {/* ── Favourite expense row ──────────────────────── */}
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

            {/* ── Navigation rows ────────────────────────────── */}
            <button
                className="action-card"
                type="button"
                onClick={() => onNavigate('wishes')}
            >
                <div className="action-card__icon action-card__icon--orange">
                    <img src={ICONS.goal} alt="" className="action-card__icon-img" />
                </div>

                <div className="action-card__content">
                    <div className="action-card__title">
                        Добавить цель
                    </div>

                    <div className="action-card__subtitle">
                        На что ты хочешь накопить?
                    </div>
                </div>

                <div className="action-card__arrow">›</div>
            </button>

            <button
                className="action-card"
                type="button"
                onClick={() => onNavigate('expenses')}
            >
                <div className="action-card__icon action-card__icon--blue">
                    <img src={ICONS.expense} alt="" className="action-card__icon-img" />
                </div>

                <div className="action-card__content">
                    <div className="action-card__title">
                        Добавить трату
                    </div>

                    <div className="action-card__subtitle">
                        Разовую или регулярную
                    </div>
                </div>

                <div className="action-card__arrow">›</div>
            </button>

            <button
                className="action-card"
                type="button"
                onClick={() => onNavigate('audit')}
            >
                <div className="action-card__icon action-card__icon--purple">
                    <img src={ICONS.audit} alt="" className="action-card__icon-img" />
                </div>

                <div className="action-card__content">
                    <div className="action-card__title">
                        Найти регулярные расходы
                    </div>

                    <div className="action-card__subtitle">
                        Через увлекательный аудит
                    </div>
                </div>

                <div className="action-card__arrow">›</div>
            </button>

            {/* ── Primary CTA ────────────────────────────────── */}
            <div className="calc-btn-wrap">
                <button
                    className="btn-stamp"
                    type="button"
                    disabled={!wishes.length || !expenses.length}
                    onClick={() => onNavigate('calculator')}
                >Расчёт
                </button>
            </div>
        </main>
    );
}