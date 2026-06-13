import { useCallback, useEffect, useMemo, useState } from 'react';
import { apiClient } from './api/client';
import { itemApi, userApi } from './api/services';
import type { ItemPayload } from './api/services';
import { ConfirmModal } from './components/ConfirmModal';
import { Toast } from './components/Toast';
import { AuthScreen } from './features/auth/AuthScreen';
import { AuditScreen } from './features/audit/AuditScreen';
import { CalculatorContainer } from './features/calculator/CalculatorContainer'
import { HomeScreen } from './features/items/HomeScreen';
import { ItemModal } from './features/items/ItemModal';
import { ItemsScreen } from './features/items/ItemsScreen';
import { SettingsScreen } from './features/settings/SettingsScreen';
import { useAuth } from './hooks/useAuth';
import { useItems } from './hooks/useItems';
import { useToast } from './hooks/useToast';

import type { AuthSession, Equivalent, ExpenseTab, Item, ItemKind, WishEquivalent } from './types/api';
import { storage } from './utils/storage';

type Screen = 'auth' | 'home' | 'wishes' | 'expenses' | 'calculator' | 'settings' | 'audit';
interface ModalState { kind: ItemKind; item?: Item }
interface PendingDelete { kind: ItemKind; item: Item }

interface ShuffleState {
    wish: WishEquivalent | null;
    equivalent: Equivalent | null;
}

export function App() {
    const auth = useAuth();
    const items = useItems();
    const { toast, showMessage } = useToast();

    const [screen, setScreen] = useState<Screen>(() => (auth.session ? 'home' : 'auth'));
    const [modal, setModal] = useState<ModalState | null>(null);
    const [pendingDelete, setPendingDelete] = useState<PendingDelete | null>(null);
    const [pendingModal, setPendingModal] = useState(false);
    const [deletingId, setDeletingId] = useState<string | null>(null);
    const [defaultCurrency, setDefaultCurrency] = useState(() => storage.getDefaultCurrency());
    const [shuffle, setShuffle] = useState<ShuffleState>({ wish: null, equivalent: null });

    // Допустим, курсы валют хранятся в items.rates или мы можем их загрузить отдельно.
    // Для MVP можно использовать заглушку или попытаться взять из calcData.
    // В идеале нужно добавить состояние rates и загружать через fx-сервис.
    const [rates, ] = useState<Record<string, number>>({});

    // ── Sorted currencies (USD, EUR, RUB first, then alphabetical) ────────────
    const priorityCurrencies = ['USD', 'EUR', 'RUB'];
    const sortedCurrencies = useMemo(() => {
        const currencies = items.currencies ?? [];
        const priority = currencies.filter(c => priorityCurrencies.includes(c));
        const others = currencies.filter(c => !priorityCurrencies.includes(c));
        priority.sort((a, b) => priorityCurrencies.indexOf(a) - priorityCurrencies.indexOf(b));
        others.sort((a, b) => a.localeCompare(b));
        return [...priority, ...others];
    }, [items.currencies]);

    // ── Session expiry ────────────────────────────────────────────────────────
    useEffect(() => {
        apiClient.setSessionExpiredHandler(() => {
            auth.clearSession();
            items.clearItems();
            setScreen('auth');
        });
    }, [auth, items]);

    // ── Data loading ──────────────────────────────────────────────────────────
    useEffect(() => {
        if (auth.session) {
            void items.refresh(auth.session).then(() => {
                // После обновления данных можно попытаться загрузить курсы валют,
                // если они не приходят автоматически.
                // Здесь для примера оставляем заглушку.
            });
        } else {
            items.clearItems();
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [auth.session]);

    // ── Auth handlers ─────────────────────────────────────────────────────────
    const handleAuthenticated = useCallback(
        (nextSession: AuthSession) => {
            auth.login(nextSession);
            setScreen('home');
        },
        [auth],
    );

    const handleLogout = useCallback(async () => {
        await auth.logout();
        items.clearItems();
        setShuffle({ wish: null, equivalent: null });
        setScreen('auth');
    }, [auth, items]);

    // ── Delete flow ───────────────────────────────────────────────────────────
    const requestDelete = useCallback((kind: ItemKind, item: Item) => {
        setPendingDelete({ kind, item });
    }, []);

    const confirmDelete = useCallback(async () => {
        if (!auth.session || !pendingDelete) return;
        const { kind, item } = pendingDelete;
        setPendingDelete(null);
        setDeletingId(item.id);
        try {
            await itemApi.remove(
                auth.session.userId,
                kind === 'wish' ? 'wishes' : 'expenses',
                item.id,
            );
            await items.refresh(auth.session);
            setShuffle({ wish: null, equivalent: null });
            showMessage('Запись удалена', 'ok');
        } catch (error) {
            showMessage(
                error instanceof Error ? error.message : 'Не удалось удалить запись',
                'err',
            );
        } finally {
            setDeletingId(null);
        }
    }, [auth, items, pendingDelete, showMessage]);

    // ── Add / Edit flow ───────────────────────────────────────────────────────
    const submitModal = useCallback(
        async (payload: ItemPayload) => {
            if (!auth.session || !modal) return;
            const collection = modal.kind === 'wish' ? 'wishes' : 'expenses';
            const wasActiveWish =
                modal.kind === 'wish' && modal.item?.id === items.activeWishId;
            const wasActiveFavExpense =
                modal.kind === 'expense' && modal.item?.id === items.activeFavoriteExpenseId;

            setPendingModal(true);
            try {
                if (modal.item) {
                    await itemApi.remove(auth.session.userId, collection, modal.item.id);
                    const { id: newId } = await itemApi.add(
                        auth.session.userId,
                        collection,
                        payload,
                    );
                    await items.refresh(auth.session);
                    setShuffle({ wish: null, equivalent: null });

                    if (wasActiveWish) {
                        items.setActiveWishId(newId);
                        void userApi
                            .update(auth.session.userId, { active_wish_id: newId })
                            .catch(() => {});
                    }
                    if (wasActiveFavExpense) {
                        items.setActiveFavoriteExpenseId(newId);
                        void userApi
                            .update(auth.session.userId, { favorite_expense_id: newId })
                            .catch(() => {});
                    }
                } else {
                    await itemApi.add(auth.session.userId, collection, payload);
                    await items.refresh(auth.session);
                    setShuffle({ wish: null, equivalent: null });
                }
                showMessage(modal.item ? 'Запись обновлена' : 'Запись добавлена', 'ok');
                setModal(null);
            } catch (error) {
                showMessage(
                    error instanceof Error ? error.message : 'Не удалось сохранить запись',
                    'err',
                );
            } finally {
                setPendingModal(false);
            }
        },
        [auth.session, modal, items, showMessage],
    );

    // ── Wish selection ────────────────────────────────────────────────────────
    const selectWish = useCallback(
        (id: string) => {
            items.setActiveWishId(id);
            setShuffle((prev) => ({ ...prev, wish: null }));
            if (auth.session) {
                void userApi
                    .update(auth.session.userId, { active_wish_id: id })
                    .catch(() => {});
            }
            showMessage('Цель выбрана', 'ok');
        },
        [auth.session, items, showMessage],
    );

    // ── Expense selection (favourite) ─────────────────────────────────────────
    const selectExpense = useCallback(
        (id: string) => {
            items.setActiveFavoriteExpenseId(id);
            setShuffle((prev) => ({ ...prev, equivalent: null }));
            if (auth.session) {
                void userApi
                    .update(auth.session.userId, { favorite_expense_id: id })
                    .catch(() => {});
            }
            showMessage('Любимая трата выбрана', 'ok');
        },
        [auth.session, items, showMessage],
    );

    // ── Restore slots independently ───────────────────────────────────────────
    const handleRestoreWish = useCallback(() => {
        setShuffle((prev) => ({ ...prev, wish: null }));
    }, []);

    const handleRestoreExpense = useCallback(() => {
        setShuffle((prev) => ({ ...prev, equivalent: null }));
    }, []);

    // ── Shuffle ───────────────────────────────────────────────────────────────
    const shuffledCandidates = useMemo(
        () =>
            items.calcData?.wishes
                .map((wish) => ({
                    wish,
                    equivalents: wish.equivalents.filter((eq) => eq.count > 0),
                }))
                .filter((entry) => entry.equivalents.length) ?? [],
        [items.calcData],
    );
    const canShuffle = useMemo(() => {
        if (!shuffledCandidates.length) return false;
        if (shuffledCandidates.length > 1) return true;
        return shuffledCandidates[0].equivalents.length > 1;
    }, [shuffledCandidates]);

    const shuffleOrange = useCallback(
        (currentWishTitle: string, currentExpenseTitle: string) => {
            if (!shuffledCandidates.length) return;

            const combos: { wish: WishEquivalent; equiv: Equivalent }[] = [];
            for (const entry of shuffledCandidates) {
                for (const equiv of entry.equivalents) {
                    combos.push({ wish: entry.wish, equiv });
                }
            }

            const otherCombos = combos.filter(
                (c) =>
                    c.wish.wish_title !== currentWishTitle ||
                    c.equiv.expense_title !== currentExpenseTitle,
            );

            if (otherCombos.length === 0) return;

            const picked = otherCombos[Math.floor(Math.random() * otherCombos.length)];
            setShuffle({ wish: picked.wish, equivalent: picked.equiv });
        },
        [shuffledCandidates],
    );

    // ── fetchTab callback ─────────────────────────────────────────────────────
    const session = auth.session;

    const handleFetchTab = useCallback(
        (tab: ExpenseTab) => {
            if (!session) return Promise.resolve(null);
            return items.fetchTab(session, tab);
        },
        [session, items],
    );

    // ── Сохранение валюты конвертации ───────────────────────────────────────
    const handleDisplayCurrencyChange = useCallback(
        (currency: string) => {
            if (session) {
                // Обновляем профиль на сервере
                userApi.update(session.userId, { display_currency: currency }).catch(() => {});
            }
            // Также обновляем локальное хранилище, чтобы HomeScreen сразу увидел
            storage.setDisplayCurrency(currency);
            // При необходимости можно также обновить items.calcData или перезапросить данные
        },
        [session],
    );

    // ── Render ────────────────────────────────────────────────────────────────
    if (!session || screen === 'auth') {
        return (
            <div className="app-shell">
                <Toast toast={toast} />
                <AuthScreen onAuthenticated={handleAuthenticated} onMessage={showMessage} />
            </div>
        );
    }

    return (
        <div className="app-shell">
            <Toast toast={toast} />

            {screen === 'home' && (
                <HomeScreen
                    nickname={session.nickname}
                    wishes={items.wishes}
                    expenses={items.expenses}
                    activeWishId={items.activeWishId}
                    activeFavoriteExpenseId={items.activeFavoriteExpenseId}
                    calcData={items.calcData}
                    shuffle={shuffle}
                    canShuffle={canShuffle}
                    onShuffle={shuffleOrange}
                    onRestoreWish={handleRestoreWish}
                    onRestoreExpense={handleRestoreExpense}
                    onNavigate={setScreen}
                />
            )}

            {screen === 'wishes' && (
                <ItemsScreen
                    kind="wish"
                    items={items.wishes}
                    activeWishId={items.activeWishId}
                    activeFavoriteExpenseId={items.activeFavoriteExpenseId}
                    loading={items.loading}
                    deletingId={deletingId}
                    onBack={() => setScreen('home')}
                    onAdd={() => setModal({ kind: 'wish' })}
                    onEdit={(item) => setModal({ kind: 'wish', item })}
                    onDelete={(item) => requestDelete('wish', item)}
                    onSelectWish={selectWish}
                    onSelectExpense={selectExpense}
                />
            )}

            {screen === 'expenses' && (
                <ItemsScreen
                    kind="expense"
                    items={items.expenses}
                    activeWishId={items.activeWishId}
                    activeFavoriteExpenseId={items.activeFavoriteExpenseId}
                    loading={items.loading}
                    deletingId={deletingId}
                    onBack={() => setScreen('home')}
                    onAdd={() => setModal({ kind: 'expense' })}
                    onEdit={(item) => setModal({ kind: 'expense', item })}
                    onDelete={(item) => requestDelete('expense', item)}
                    onSelectWish={selectWish}
                    onSelectExpense={selectExpense}
                />
            )}

            {screen === 'calculator' && (
                <CalculatorContainer
                    onFetchTab={handleFetchTab}
                    onBack={() => setScreen('home')}
                />
            )}

            {screen === 'audit' && (
                <AuditScreen
                    session={session}
                    existingExpenses={items.expenses}
                    defaultCurrency={defaultCurrency}
                    currencies={sortedCurrencies}
                    activeFavoriteExpenseId={items.activeFavoriteExpenseId}
                    onFavoriteExpenseChange={selectExpense}
                    refreshItems={() => items.refresh(session)}
                    onBack={() => setScreen('home')}
                    onGoToExpenses={() => setScreen('expenses')}
                    onDone={() => setScreen('home')}
                    onMessage={showMessage}
                    // Новые пропсы для конвертации валют
                    displayCurrency={storage.getDisplayCurrency() || defaultCurrency}
                    rates={rates}                         // пока заглушка, нужно заполнить реальными курсами
                    onDisplayCurrencyChange={handleDisplayCurrencyChange}
                />
            )}

            {screen === 'settings' && (
                <SettingsScreen
                    session={session}
                    currencies={sortedCurrencies}
                    defaultCurrency={defaultCurrency}
                    onBack={() => {
                        setScreen('home');
                        void items.refresh(session);
                    }}
                    onLogout={() => void handleLogout()}
                    onDefaultCurrencyChange={(currency) => {
                        storage.setDefaultCurrency(currency);
                        setDefaultCurrency(currency);
                    }}
                    onNicknameChange={(nickname) => auth.updateNickname(nickname)}
                    onMessage={showMessage}
                />
            )}

            {modal && (
                <ItemModal
                    kind={modal.kind}
                    item={modal.item}
                    currencies={sortedCurrencies}
                    defaultCurrency={defaultCurrency}
                    pending={pendingModal}
                    onClose={() => setModal(null)}
                    onSubmit={(payload) => void submitModal(payload)}
                />
            )}
            {pendingDelete && (
                <ConfirmModal
                    message={`Удалить «${pendingDelete.item.title}»?`}
                    onConfirm={() => void confirmDelete()}
                    onCancel={() => setPendingDelete(null)}
                />
            )}
        </div>
    );
}