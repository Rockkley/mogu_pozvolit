import { useState, useMemo } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';
import { OrangeBlock } from '../../components/orange_block/OrangeBlock';
import { ActionCard } from '../../components/ActionCard';
import { FavouriteExpensePill } from '../../components/FavouriteExpensePill';
import { SavingsModal, type BadgeData } from '../../components/SavingsModal';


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
    salary: number;
    salaryCurrency: string;
    cushion: number;
    cushionCurrency: string;
    rates: Record<string, number>;
    onNavigate: (screen: HomeNavTarget) => void;
    onShuffle: (currentWishTitle: string, currentExpenseTitle: string) => void;
    onRestoreWish: () => void;
    onRestoreExpense: () => void;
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
                               salary,
                               salaryCurrency,
                               cushion,
                               cushionCurrency,
                               rates,
                               onNavigate,
                               onShuffle,
                               onRestoreWish,
                               onRestoreExpense,
                           }: HomeScreenProps) {

    const [savingsModalOpen, setSavingsModalOpen] = useState(false);

    // ── Active wish & favourite expense ─────────────────────────────────
    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    const displayWish = shuffle.wish ?? null;
    const baseCurrency = calcData?.base_currency;
    const displayTitle = displayWish?.wish_title ?? activeWish?.title;
    const baseCalcWish = calcData?.wishes.find((w) => w.wish_title === displayTitle) ?? null;

    // Цена отображаемой цели в базовой валюте
    const displayGoalPriceBase =
        baseCalcWish?.wish_price_base ??
        displayWish?.wish_price_base ??
        activeWish?.price_base ??
        activeWish?.price ??
        0;

    const displayPrice = (() => {
        if (displayWish) {
            const src = baseCalcWish ?? displayWish;
            const price = src.wish_price_base || src.wish_price;
            const cur = src.wish_price_base ? (baseCurrency ?? src.wish_currency) : src.wish_currency;
            return formatMoney(price, cur);
        }
        if (activeWish) {
            const price = activeWish.price_base || activeWish.price;
            const cur = activeWish.price_base ? (baseCurrency ?? activeWish.currency) : activeWish.currency;
            return formatMoney(price, cur);
        }
        return '';
    })();

    // ── Прогноз накоплений (на основе отображаемой цели) ────────────────
    // ── Прогноз накоплений (на основе отображаемой цели) ────────────────
    const badgeData = useMemo((): BadgeData | null => {
        if (!salary || !displayGoalPriceBase) return null;

        const base = baseCurrency ?? 'RUB';
        const monthlyExpenses = calcData?.summary?.total_monthly ?? 0;

        const toBase = (amount: number, from: string): number => {
            if (!amount) return 0;
            if (from === base) return amount;
            const rate = rates[from];
            return rate && rate > 0 ? amount / rate : amount;
        };

        const salaryBase = toBase(salary, salaryCurrency);
        const cushionBase = toBase(cushion, cushionCurrency);
        const freeCashFlow = salaryBase - monthlyExpenses;

        const cushionMonths = monthlyExpenses > 0 ? cushionBase / monthlyExpenses : Infinity;

        const S = 0.8;
        const M = 3;
        const k = 1 / (1 + Math.exp(-S * (cushionMonths - M)));

        const safeSavings = freeCashFlow * k;

        // Если свободный поток ≤ 0 или безопасные сбережения ≤ 0 → накопить невозможно
        const months = safeSavings > 0
            ? Math.max(1, Math.ceil(displayGoalPriceBase / safeSavings))
            : 0;

        return {
            months,
            k,
            safeSavings,
            freeCashFlow,
            salaryBase,
            cushionBase,
            cushionMonths,
            monthlyExpenses,
            goalPriceBase: displayGoalPriceBase,
            base,
        };
    }, [salary, salaryCurrency, cushion, cushionCurrency, displayGoalPriceBase, calcData, rates, baseCurrency]);




    // ── Display equivalent ──────────────────────────────────────────────
    const findEquiv = (
        pool: Equivalent[],
        preferTitle?: string | null,
        allowZero = false,
    ): Equivalent | undefined => {
        const candidates = allowZero ? pool : pool.filter((e) => e.count > 0);
        if (preferTitle) {
            return candidates.find((e) => e.expense_title === preferTitle)
                ?? (allowZero ? pool.find((e) => e.expense_title === preferTitle) : undefined);
        }
        if (activeFavExpense) {
            const fav = candidates.find((e) => e.expense_title === activeFavExpense.title);
            if (fav) return fav;
            if (allowZero) return pool.find((e) => e.expense_title === activeFavExpense.title);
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

    const handleShuffle = () => onShuffle(displayTitle ?? '', displayEquiv?.expense_title ?? '');

    const wishDiffers = !!shuffle.wish && !!activeWish && shuffle.wish.wish_title !== activeWish.title;
    const expenseIsShuffled = !!shuffle.equivalent && !!activeFavExpense && shuffle.equivalent.expense_title !== activeFavExpense.title;

    // ── Данные для бейджа и модалки ─────────────────────────────────────
    const forecastMonths = badgeData?.months ?? null;
    // Цвет бейджа зависит от срока накопления, а не от коэффициента подушки:
    // ≤12 мес. → зелёный, ≤36 мес. → оранжевый, >36 мес. → красный
    const forecastState: 'positive' | 'warning' | 'negative' | null = useMemo(() => {
        if (!badgeData) return null;
        if (badgeData.months === 0) return 'negative';   // расходы ≥ доходов
        if (badgeData.months <= 12) return 'positive';
        if (badgeData.months <= 36) return 'warning';
        return 'negative';
    }, [badgeData]);

    return (
        <main className="screen home-screen">
            {/* Header */}
            <section className="home-title-area">
                <div>
                    <div className="home-logo">Могу <span>Позволить</span></div>
                    <p className="home-user">{nickname ? `Привет, ${nickname}` : 'Привет!'}</p>
                </div>
                <button className="settings-btn" type="button" aria-label="Настройки"
                        onClick={() => onNavigate('settings')}>⚙
                </button>
            </section>

            {/* Orange block */}
            <OrangeBlock
                activeWish={activeWish}
                baseCurrency={baseCurrency}
                displayTitle={displayTitle}
                displayPrice={displayPrice}
                displayEquiv={displayEquiv}
                canShuffle={canShuffle}
                wishDiffers={wishDiffers}
                canRestoreWish={!!activeWish}
                monthsToGoal={forecastMonths}
                forecastState={forecastState}
                onShuffle={handleShuffle}
                onRestoreWish={onRestoreWish}
                onForecastOpen={() => setSavingsModalOpen(true)}
            />

            {/* Favourite expense pill */}
            {activeFavExpense && (
                <FavouriteExpensePill
                    expense={activeFavExpense}
                    isShuffled={expenseIsShuffled}
                    onRestore={onRestoreExpense}
                />
            )}

            {/* Navigation */}
            <ActionCard icon={`${import.meta.env.BASE_URL}icons/goal.webp`} iconClass="action-card__icon--orange"
                        title="Добавить цель" subtitle="На что ты хочешь накопить?"
                        onClick={() => onNavigate('wishes')}/>
            <ActionCard icon={`${import.meta.env.BASE_URL}icons/expense.webp`} iconClass="action-card__icon--blue"
                        title="Добавить трату" subtitle="Разовую или регулярную"
                        onClick={() => onNavigate('expenses')}/>
            <ActionCard icon={`${import.meta.env.BASE_URL}icons/audit.webp`} iconClass="action-card__icon--purple"
                        title="Найти регулярные расходы" subtitle="Через увлекательный аудит"
                        onClick={() => onNavigate('audit')}/>

            {/* CTA */}
            <div className="calc-btn-wrap">
                <button className="btn-stamp" type="button" disabled={!wishes.length || !expenses.length}
                        onClick={() => onNavigate('calculator')}>
                    <div className="icon-wrapper">
                        <svg width="28" height="32" viewBox="0 0 20 28" fill="none" xmlns="http://www.w3.org/2000/svg">
                            <rect x="0.5" y="0.5" width="19" height="27" rx="3" fill="#1b1b1b" stroke="#ff823d"
                                  stroke-width="1.5"/>

                            <rect x="3" y="3.5" width="14" height="6" rx="1" fill="#ff823d"/>

                            <rect x="3.5" y="12" width="5" height="5" rx="1" fill="#ff823d"/>
                            <rect x="3.5" y="18.5" width="5" height="5" rx="1" fill="#ff823d"/>

                            <rect x="11.5" y="12" width="5" height="5" rx="1" fill="#1b1b1b"/>
                            <path d="M12.5 14.5 L15.5 14.5 M14 13 L14 16" stroke="#ff823d" stroke-width="2"
                                  stroke-linecap="square"/>

                            <rect x="11.5" y="18.5" width="5" height="5" rx="1" fill="#1b1b1b"/>
                            <path d="M12.5 21 L15.5 21" stroke="#ff823d" stroke-width="2" stroke-linecap="round"/>
                        </svg>
                    </div>
                    <div className="text-group">
                        <span className="main-text">Расчёт</span>
                        <span className="sub-text">Просмотреть все денежные эквиваленты</span>
                    </div>
                </button>
            </div>

            {/* Модальное окно прогноза */
            }
            {
                savingsModalOpen && badgeData && (
                    <SavingsModal
                        badge={badgeData}
                        wishTitle={displayTitle ?? ''}
                        onClose={() => setSavingsModalOpen(false)}
                    />
                )}
        </main>
    );
}