import { useCallback, useEffect, useMemo, useState } from 'react';
import { apiClient } from './api/client';
import { itemApi, userApi } from './api/services';
import type { ItemPayload } from './api/services';
import { ConfirmModal } from './components/ConfirmModal';
import { Toast } from './components/Toast';
import { AuthScreen } from './features/auth/AuthScreen';
import { CalculatorScreen } from './features/calculator/CalculatorScreen';
import { HomeScreen } from './features/items/HomeScreen';
import { ItemModal } from './features/items/ItemModal';
import { ItemsScreen } from './features/items/ItemsScreen';
import { SettingsScreen } from './features/settings/SettingsScreen';
import { useAuth } from './hooks/useAuth';
import { useItems } from './hooks/useItems';
import { useToast } from './hooks/useToast';
import type { AuthSession, Equivalent, ExpenseTab, Item, ItemKind, WishEquivalent } from './types/api';
import { storage } from './utils/storage';

type Screen = 'auth' | 'home' | 'wishes' | 'expenses' | 'calculator' | 'settings';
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

    // ── Session expiry ────────────────────────────────────────────────────────
    useEffect(() => {
        apiClient.setSessionExpiredHandler(() => {
            auth.clearSession();
            items.clearItems();
            setScreen('auth');
        });
    }, [auth.clearSession, items.clearItems]);

    // ── Data loading ──────────────────────────────────────────────────────────
    useEffect(() => {
        if (auth.session) {
            void items.refresh(auth.session);
        } else {
            items.clearItems();
        }
    }, [auth.session, items.refresh, items.clearItems]);

    // ── Auth handlers ─────────────────────────────────────────────────────────
    const handleAuthenticated = useCallback(
        (nextSession: AuthSession) => {
            auth.login(nextSession);
            setScreen('home');
        },
        [auth.login],
    );

    const handleLogout = useCallback(async () => {
        await auth.logout();
        items.clearItems();
        setShuffle({ wish: null, equivalent: null });
        setScreen('auth');
    }, [auth.logout, items.clearItems]);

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
            // ON DELETE SET NULL fires in DB for both active_wish_id and favorite_expense_id.
            // refresh() normalises both slots via server profile regardless.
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
    }, [auth.session, pendingDelete, items.refresh, showMessage]);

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
                    // Edit: delete old + create new (no PATCH for items).
                    await itemApi.remove(auth.session.userId, collection, modal.item.id);
                    const { id: newId } = await itemApi.add(
                        auth.session.userId,
                        collection,
                        payload,
                    );
                    // refresh() reads the profile which now has NULL for the cascaded field.
                    // We re-persist the new ID immediately after so subsequent logins are correct.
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

    // ── Wish selection — persists to server ───────────────────────────────────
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
        [items.setActiveWishId, showMessage, auth.session],
    );

    // ── Expense selection (favourite) — persists to server ────────────────────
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
        [items.setActiveFavoriteExpenseId, showMessage, auth.session],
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

    const shuffleOrange = useCallback(() => {
        if (!shuffledCandidates.length) return;
        const wishEntry =
            shuffledCandidates[Math.floor(Math.random() * shuffledCandidates.length)];
        const equivalent =
            wishEntry.equivalents[Math.floor(Math.random() * wishEntry.equivalents.length)];
        setShuffle({ wish: wishEntry.wish, equivalent });
    }, [shuffledCandidates]);

    // ── fetchTab callback ─────────────────────────────────────────────────────
    const session = auth.session;

    const handleFetchTab = useCallback(
        (tab: ExpenseTab) => {
            if (!session) return Promise.resolve(null);
            return items.fetchTab(session, tab);
        },
        [session, items.fetchTab],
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
                <CalculatorScreen
                    onFetchTab={handleFetchTab}
                    onBack={() => setScreen('home')}
                />
            )}

            {screen === 'settings' && (
                <SettingsScreen
                    session={session}
                    currencies={items.currencies}
                    defaultCurrency={defaultCurrency}
                    onBack={() => setScreen('home')}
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
                    currencies={items.currencies}
                    defaultCurrency={defaultCurrency}
                    pending={pendingModal}
                    onClose={() => setModal(null)}
                    onSubmit={(payload) => void submitModal(payload)}
                />
            )}
+,,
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