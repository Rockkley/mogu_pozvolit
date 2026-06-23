import { useState } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';
import { OrangeBlock } from '../../components/orange_block/OrangeBlock';
import { ActionCard } from '../../components/ActionCard';
import { FavouriteExpensePill } from '../../components/FavouriteExpensePill';

const ICONS = {
    goal:    `${import.meta.env.BASE_URL}icons/goal.webp`,
    expense: `${import.meta.env.BASE_URL}icons/expense.webp`,
    audit:   `${import.meta.env.BASE_URL}icons/audit.webp`,
};

type HomeNavTarget = 'wishes' | 'expenses' | 'calculator' | 'settings' | 'audit';

export interface ShuffleState {
    wish: WishEquivalent | null;
    equivalent: Equivalent | null;
}

/** Состояние прогноза накопления */
export type ForecastState = 'positive' | 'warning' | 'negative' | null;

interface HomeScreenProps {
    nickname: string;
    wishes: Item[];
    expenses: Item[];
    activeWishId: string;
    activeFavoriteExpenseId: string;
    calcData: CalculateResult | null;
    shuffle: ShuffleState;
    canShuffle: boolean;
    userSalary: number;
    userSalaryCurrency: string;
    exchangeRates: Record<string, number>;
    onNavigate: (screen: HomeNavTarget) => void;
    onShuffle: (currentWishTitle: string, currentExpenseTitle: string) => void;
    onRestoreWish: () => void;
    onRestoreExpense: () => void;
}

// ── Helpers ───────────────────────────────────────────────────────────────────

function yearsLabel(n: number): string {
    const t = n % 100;
    const o = n % 10;
    if (t >= 11 && t <= 19) return 'лет';
    if (o === 1) return 'год';
    if (o >= 2 && o <= 4) return 'года';
    return 'лет';
}

function monthsWord(n: number): string {
    const t = n % 100;
    const o = n % 10;
    if (o === 1 && t !== 11) return 'месяц';
    if (o >= 2 && o <= 4 && (t < 12 || t > 14)) return 'месяца';
    return 'месяцев';
}

function formatMonthsFull(months: number): string {
    if (months < 12) return `${months} ${monthsWord(months)}`;
    const years = Math.floor(months / 12);
    const rem   = months % 12;
    const y = `${years} ${yearsLabel(years)}`;
    return rem === 0 ? y : `${y} ${rem} ${monthsWord(rem)}`;
}

/** Короткий текст для бейджа: "3 мес." | "2 года" */
export function badgeMonthsText(months: number): string {
    if (months < 12) return `${months} мес.···`;
    const y = Math.round(months / 12);
    return `${y} ${yearsLabel(y)}`;
}

/** Иконка-часы (SVG, цвет наследуется через currentColor) */
function ClockIcon({ size = 20 }: { size?: number }) {
    return (
        <svg
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden
            style={{ flexShrink: 0 }}
        >
            <circle cx="12" cy="12" r="10" />
            <polyline points="12 6 12 12 16 14" />
        </svg>
    );
}

/** Метки для состояния прогноза */
const FORECAST_LABELS: Record<NonNullable<ForecastState>, string> = {
    positive: 'Положительный прогноз',
    warning:  'Мало свободных средств',
    negative: 'Расходы выше дохода',
};

// ── Component ─────────────────────────────────────────────────────────────────

export function HomeScreen({
                               nickname,
                               wishes,
                               expenses,
                               activeWishId,
                               activeFavoriteExpenseId,
                               calcData,
                               shuffle,
                               canShuffle,
                               userSalary,
                               userSalaryCurrency,
                               exchangeRates,
                               onNavigate,
                               onShuffle,
                               onRestoreWish,
                               onRestoreExpense,
                           }: HomeScreenProps) {
    const [forecastOpen, setForecastOpen] = useState(false);

    // ── Active wish & favourite expense ──────────────────────────────
    const activeWish      = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    // ── Display wish ────────────────────────────────────────────────
    const displayWish  = shuffle.wish ?? null;
    const baseCurrency = calcData?.base_currency;
    const displayTitle = displayWish?.wish_title ?? activeWish?.title;
    const baseCalcWish = calcData?.wishes.find((w) => w.wish_title === displayTitle) ?? null;

    const displayPrice = (() => {
        if (displayWish) {
            const source = baseCalcWish ?? displayWish;
            const price    = source.wish_price_base || source.wish_price;
            const currency = source.wish_price_base ? (baseCurrency ?? source.wish_currency) : source.wish_currency;
            return formatMoney(price, currency);
        }
        if (activeWish) {
            const price    = activeWish.price_base || activeWish.price;
            const currency = activeWish.price_base ? (baseCurrency ?? activeWish.currency) : activeWish.currency;
            return formatMoney(price, currency);
        }
        return '';
    })();

    // ── Display equivalent ──────────────────────────────────────────
    const findEquiv = (
        pool: Equivalent[],
        preferTitle?: string | null,
        allowZero = false,
    ): Equivalent | undefined => {
        const candidates = allowZero ? pool : pool.filter((e) => e.count > 0);
        if (preferTitle) {
            const m = candidates.find((e) => e.expense_title === preferTitle);
            if (m) return m;
            if (allowZero) return pool.find((e) => e.expense_title === preferTitle);
            return undefined;
        }
        if (activeFavExpense) {
            const fav = candidates.find((e) => e.expense_title === activeFavExpense.title);
            if (fav) return fav;
            if (allowZero) {
                const z = pool.find((e) => e.expense_title === activeFavExpense.title);
                if (z) return z;
            }
        }
        return candidates.find((e) => e.is_best) ?? candidates[0];
    };

    let displayEquiv: Equivalent | undefined;
    if (shuffle.equivalent) {
        displayEquiv = baseCalcWish
            ? findEquiv(baseCalcWish.equivalents, shuffle.equivalent.expense_title, false)
            : undefined;
    } else if (baseCalcWish) {
        if (activeFavExpense) {
            displayEquiv = findEquiv(baseCalcWish.equivalents, activeFavExpense.title, true);
            if (!displayEquiv) {
                displayEquiv = {
                    expense_title:     activeFavExpense.title,
                    expense_price:     activeFavExpense.price,
                    expense_currency:  activeFavExpense.currency,
                    expense_price_base: activeFavExpense.price_base,
                    expense_created_at: activeFavExpense.created_at,
                    expense_kind:      activeFavExpense.expense_kind,
                    category:          activeFavExpense.category,
                    period:            activeFavExpense.period,
                    period_days:       activeFavExpense.period_days,
                    count: 0,
                    is_best: false,
                };
            }
        } else {
            displayEquiv = findEquiv(baseCalcWish.equivalents, null, false);
        }
    }

    const handleShuffle = () => onShuffle(displayTitle ?? '', displayEquiv?.expense_title ?? '');

    // ── Restore visibility ──────────────────────────────────────────
    const wishDiffers =
        !!shuffle.wish && activeWish !== null && displayWish?.wish_title !== activeWish.title;
    const canRestoreWish = !!activeWish;
    const expenseIsShuffled =
        !!shuffle.equivalent &&
        activeFavExpense !== null &&
        shuffle.equivalent.expense_title !== activeFavExpense.title;

    // ── Forecast calculations ───────────────────────────────────────
    // rates: 1 baseCurrency = rates[X] единиц X → salary / rates[salaryCurrency] = salary в base
    const baseCurrencyFallback = baseCurrency ?? 'RUB';
    const salaryRate =
        userSalaryCurrency === baseCurrencyFallback
            ? 1
            : (exchangeRates[userSalaryCurrency] ?? 0);
    const salaryInBase =
        userSalary > 0 && salaryRate > 0 ? userSalary / salaryRate : 0;

    const monthlyExpenses = calcData?.summary?.total_monthly ?? 0;
    const freePerMonth    = salaryInBase > 0 ? salaryInBase - monthlyExpenses : 0;
    const wishPriceBase   =
        baseCalcWish?.wish_price_base || activeWish?.price_base || activeWish?.price || 0;
    const monthsToGoal: number | null =
        freePerMonth > 0 && wishPriceBase > 0
            ? Math.ceil(wishPriceBase / freePerMonth)
            : null;

    // Состояние прогноза:
    //   positive — ≤ 12 мес до цели
    //   warning  — > 12 мес, но остаток положительный
    //   negative — расходы > доходов
    //   null     — нет зарплаты или нет цели
    const forecastState: ForecastState = (() => {
        if (salaryInBase <= 0) return null;
        if (freePerMonth <= 0) return 'negative';
        if (monthsToGoal === null) return null;
        return monthsToGoal <= 12 ? 'positive' : 'warning';
    })();

    return (
        <main className="screen home-screen">
            {/* ── Header ────────────────────────────────────────── */}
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

            {/* ── Orange block ──────────────────────────────────── */}
            <OrangeBlock
                activeWish={activeWish}
                baseCurrency={baseCurrency}
                displayTitle={displayTitle}
                displayPrice={displayPrice}
                displayEquiv={displayEquiv}
                canShuffle={canShuffle}
                wishDiffers={wishDiffers}
                canRestoreWish={canRestoreWish}
                monthsToGoal={monthsToGoal}
                forecastState={forecastState}
                onShuffle={handleShuffle}
                onRestoreWish={onRestoreWish}
                onForecastOpen={() => setForecastOpen(true)}
            />

            {/* ── Favourite expense pill ────────────────────────── */}
            {activeFavExpense && (
                <FavouriteExpensePill
                    expense={activeFavExpense}
                    isShuffled={expenseIsShuffled}
                    onRestore={onRestoreExpense}
                />
            )}

            {/* ── Navigation rows ───────────────────────────────── */}
            <ActionCard
                icon={ICONS.goal}
                iconClass="action-card__icon--orange"
                title="Добавить цель"
                subtitle="На что ты хочешь накопить?"
                onClick={() => onNavigate('wishes')}
            />
            <ActionCard
                icon={ICONS.expense}
                iconClass="action-card__icon--blue"
                title="Добавить трату"
                subtitle="Разовую или регулярную"
                onClick={() => onNavigate('expenses')}
            />
            <ActionCard
                icon={ICONS.audit}
                iconClass="action-card__icon--purple"
                title="Найти регулярные расходы"
                subtitle="Через увлекательный аудит"
                onClick={() => onNavigate('audit')}
            />

            {/* ── Primary CTA ───────────────────────────────────── */}
            <div className="calc-btn-wrap">
                <button
                    className="btn-stamp"
                    type="button"
                    disabled={!wishes.length || !expenses.length}
                    onClick={() => onNavigate('calculator')}
                >Расчёт</button>
            </div>

            {/* ── Forecast modal ────────────────────────────────── */}
            {forecastOpen && (
                <div
                    className="modal-backdrop"
                    role="presentation"
                    onMouseDown={(e) => {
                        if (e.target === e.currentTarget) setForecastOpen(false);
                    }}
                >
                    <section
                        className={`modal forecast-card${forecastState ? ` forecast-card--${forecastState}` : ''}`}
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="forecast-title"
                    >
                        {/* Заголовок */}
                        <div className="modal-head">
                            <h2 id="forecast-title">Твой прогноз</h2>
                            <button
                                type="button"
                                className="modal-close"
                                onClick={() => setForecastOpen(false)}
                                aria-label="Закрыть"
                            >×</button>
                        </div>

                        {salaryInBase > 0 ? (
                            <>
                                {/* Состояние */}
                                {forecastState && (
                                    <p className="forecast-state-label">
                                        {FORECAST_LABELS[forecastState]}
                                    </p>
                                )}

                                {/* Явный расчёт */}
                                {forecastState !== 'negative' && monthsToGoal !== null && monthsToGoal > 0 && (
                                    <div className="forecast-formula">
                                        <div className="forecast-formula__row">
                                            <span>Цена цели</span>
                                            <strong>{formatMoney(wishPriceBase, baseCurrencyFallback)}</strong>
                                        </div>
                                        <div className="forecast-formula__row forecast-formula__row--operator">÷</div>
                                        <div className="forecast-formula__row">
                                            <span>Остаток после трат</span>
                                            <strong>{formatMoney(freePerMonth, baseCurrencyFallback)}</strong>
                                        </div>
                                        <div className="forecast-formula__row forecast-formula__row--operator">=</div>
                                        <div className="forecast-formula__row forecast-formula__row--result">
                                            <span>Срок накопления</span>
                                            <strong>{formatMonthsFull(monthsToGoal)}</strong>
                                        </div>
                                    </div>
                                )}

                                {/* При отрицательном или нулевом остатке */}
                                {forecastState === 'negative' && (
                                    <div className="forecast-formula">
                                        <div className="forecast-formula__row">
                                            <span>Цена цели</span>
                                            <strong>{formatMoney(wishPriceBase, baseCurrencyFallback)}</strong>
                                        </div>
                                        <div className="forecast-formula__row forecast-formula__row--operator">÷</div>
                                        <div className="forecast-formula__row">
                                            <span>Остаток после трат</span>
                                            <strong>{formatMoney(freePerMonth, baseCurrencyFallback)}</strong>
                                        </div>
                                        <div className="forecast-formula__row forecast-formula__row--operator">=</div>
                                        <div className="forecast-formula__row forecast-formula__row--result">
                                            <span>Срок накопления</span>
                                            <strong>Невозможно</strong>
                                        </div>
                                    </div>
                                )}

                                {/* Разбивка */}
                                <div className="forecast-rows">
                                    <div className="forecast-row">
                                        <span>Зарплата</span>
                                        <strong>{formatMoney(salaryInBase, baseCurrencyFallback)}</strong>
                                    </div>
                                    <div className="forecast-row">
                                        <span>Расходы в месяц</span>
                                        <strong>{formatMoney(monthlyExpenses, baseCurrencyFallback)}</strong>
                                    </div>
                                    <div
                                        className={`forecast-row${freePerMonth < 0 ? ' forecast-row--negative' : freePerMonth > 0 ? ' forecast-row--accent' : ''}`}>
                                        <span>Свободно в месяц</span>
                                        <strong>{formatMoney(freePerMonth, baseCurrencyFallback)}</strong>
                                    </div>
                                </div>
                            </>
                        ) : (
                            /* Нет зарплаты */
                            <div className="forecast-empty">
                                <ClockIcon size={36}/>
                                <p>Укажите зарплату в настройках, чтобы увидеть прогноз достижения цели.</p>
                                {monthlyExpenses > 0 && (
                                    <div className="forecast-rows" style={{ marginTop: 16 }}>
                                        <div className="forecast-row">
                                            <span>Расходы в месяц</span>
                                            <strong>{formatMoney(monthlyExpenses, baseCurrencyFallback)}</strong>
                                        </div>
                                    </div>
                                )}
                            </div>
                        )}

                        <button
                            className="btn-main secondary forecast-settings-btn"
                            type="button"
                            onClick={() => { setForecastOpen(false); onNavigate('settings'); }}
                        >
                            ⚙ Настройки зарплаты
                        </button>
                    </section>
                </div>
            )}
        </main>
    );
}