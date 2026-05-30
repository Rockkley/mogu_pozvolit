import { useState } from 'react';
import type { CalculateResult, Equivalent, Item, WishEquivalent } from '../../types/api';
import { formatMoney } from '../../utils/format';

interface HomeScreenProps {
    firstName: string;
    wishes: Item[];
    expenses: Item[];
    activeWishId: string;
    calcData: CalculateResult | null;
    onNavigate: (screen: 'wishes' | 'expenses' | 'calculator' | 'settings') => void;
    onShuffle: () => void;
    onLogout: () => void;
    shuffledPair: { wish: WishEquivalent; equivalent: Equivalent } | null;
}

export function HomeScreen({ firstName, wishes, expenses, activeWishId, calcData, onNavigate, onShuffle, onLogout, shuffledPair }: HomeScreenProps) {
    const [shuffleFlashKey, setShuffleFlashKey] = useState(0);
    const activeWish = wishes.find((wish) => wish.id === activeWishId) ?? wishes[0];
    const calcWish = shuffledPair?.wish ?? calcData?.wishes.find((wish) => wish.wish_title === activeWish?.title);
    const equivalents = calcWish?.equivalents.filter((equivalent) => equivalent.count > 0) ?? [];
    const bestEquivalent = shuffledPair?.equivalent ?? equivalents.find((equivalent) => equivalent.is_best) ?? equivalents[0];
    const favouriteExpense = bestEquivalent?.expense_title;
    const displayWishTitle = shuffledPair?.wish.wish_title ?? activeWish?.title;
    const displayWishPrice = shuffledPair?.wish
        ? formatMoney(shuffledPair.wish.wish_price, shuffledPair.wish.wish_currency)
        : activeWish
            ? formatMoney(activeWish.price_base || activeWish.price, activeWish.currency)
            : '';

    const handleShuffle = () => {
        setShuffleFlashKey((key) => key + 1);
        onShuffle();
    };

    return (
        <main className="screen home-screen">
            <section className="home-title-area">
                <div>
                    <div className="home-logo">Могу <span>Позволить</span></div>
                    <p className="home-user">{firstName ? `Привет, ${firstName}` : 'Привет!'}</p>
                </div>
                <div className="top-actions">
                    <button className="settings-btn" type="button" aria-label="Настройки" title="Настройки" onClick={() => onNavigate('settings')}>⚙</button>
                    <button className="logout-btn" type="button" aria-label="Выйти" title="Выйти" onClick={onLogout}>→|</button>
                </div>
            </section>

            <p className="goal-label">Цель сейчас</p>
            <h2 className={`goal-name ${displayWishTitle ? '' : 'empty'} ${shuffleFlashKey > 0 ? 'ob-flash' : ''}`} key={`goal-${shuffleFlashKey}`}>{displayWishTitle || (wishes.length ? 'Выберите цель' : 'Пока нет целей')}</h2>

            <section className="orange-block">
                <div className={`ob-content ${shuffleFlashKey > 0 ? 'ob-flash' : ''}`} key={`orange-${shuffleFlashKey}`}>
                    {activeWish ? (
                        <>
                            <div className="ob-price">{displayWishPrice}</div>
                            {bestEquivalent ? (
                                <>
                                    <button className="ob-or-btn" type="button" onClick={handleShuffle}>— или —</button>
                                    <div className="ob-equiv">{bestEquivalent.count.toLocaleString('ru-RU')} {bestEquivalent.expense_title}</div>
                                </>
                            ) : <div className="ob-or">Добавьте траты для расчёта</div>}
                        </>
                    ) : <div className="ob-empty">Добавьте цель и трату, чтобы увидеть расчёт</div>}
                </div>
            </section>

            {favouriteExpense ? <p className="fav-row"><span className="fav-label">Любимая трата</span><span className="fav-name">{favouriteExpense}</span></p> : null}

            <button className="nav-row divrow" type="button" onClick={() => onNavigate('wishes')}><span className="nav-row-label">Добавить цели</span><span className="dot dot-orange" /></button>
            <button className="nav-row divrow" type="button" onClick={() => onNavigate('expenses')}><span className="nav-row-label">Добавить траты</span><span className="dot dot-green" /></button>
            <button className="nav-row divrow" type="button" disabled={!wishes.length || !expenses.length} onClick={() => onNavigate('calculator')}><span className="nav-row-label">Посчитать всё</span><span className="dot dot-purple" /></button>

            <div className="calc-btn-wrap">
                <button className="btn-stamp" type="button" disabled={!wishes.length || !expenses.length} onClick={() => onNavigate('calculator')}>Расчёт</button>
            </div>
        </main>
    );
}
