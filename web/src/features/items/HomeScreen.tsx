import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';
import { OrangeBlock } from '../../components/OrangeBlock';
import { ActionCard } from '../../components/ActionCard';
import { FavouriteExpensePill } from '../../components/FavouriteExpensePill';
const ICONS = {
    goal: `${import.meta.env.BASE_URL}icons/goal.webp`,
    expense: `${import.meta.env.BASE_URL}icons/expense.webp`,
    audit: `${import.meta.env.BASE_URL}icons/audit.webp`,
};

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
    // ── Active wish & favourite expense ──────────────────────────────
    const activeWish = wishes.find((w) => w.id === activeWishId) ?? wishes[0] ?? null;
    const activeFavExpense = expenses.find((e) => e.id === activeFavoriteExpenseId) ?? null;

    // ── Display wish ────────────────────────────────────────────
    const displayWish = shuffle.wish ?? null;
    const baseCurrency = calcData?.base_currency;
    const displayTitle = displayWish?.wish_title ?? activeWish?.title;
    const baseCalcWish = calcData?.wishes.find((w) => w.wish_title === displayTitle) ?? null;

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
                return targetEquivalents.find((eq) => eq.expense_title === preferTitle);
            }
            return undefined;
        }
        if (activeFavExpense) {
            const fav = pool.find((eq) => eq.expense_title === activeFavExpense.title);
            if (fav) return fav;
            if (allowZero) {
                const favZero = targetEquivalents.find(
                    (eq) => eq.expense_title === activeFavExpense.title,
                );
                if (favZero) return favZero;
            }
        }
        return pool.find((eq) => eq.is_best) ?? pool[0];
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

    const handleShuffle = () => {
        onShuffle(displayTitle ?? '', displayEquiv?.expense_title ?? '');
    };

    // ── Restore button visibility ──────────────────────────────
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
                >
                    ⚙
                </button>
            </section>

            {/* ── Orange block ────────────────────────────────── */}
            <OrangeBlock
                activeWish={activeWish}
                displayWish={displayWish}
                baseCurrency={baseCurrency}
                displayTitle={displayTitle}
                displayPrice={displayPrice}
                displayEquiv={displayEquiv}
                canShuffle={canShuffle}
                wishDiffers={wishDiffers}
                canRestoreWish={canRestoreWish}
                onShuffle={handleShuffle}
                onRestoreWish={onRestoreWish}
            />

            {/* ── Favourite expense pill ──────────────────────── */}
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
                >
                    Расчёт
                </button>
            </div>
        </main>
    );
}