import { useCallback, useEffect, useMemo, useState } from 'react';
import { apiClient } from './api/client';
import { itemApi } from './api/services';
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
import type { AuthSession, Equivalent, Item, ItemKind, WishEquivalent } from './types/api';
import { storage } from './utils/storage';

type Screen = 'auth' | 'home' | 'wishes' | 'expenses' | 'calculator' | 'settings';
interface ModalState { kind: ItemKind; item?: Item }
interface PendingDelete { kind: ItemKind; item: Item }

export function App() {
    // ── Custom hooks (SRP: each manages one concern) ───────────────────────────
    const auth = useAuth();
    const items = useItems();
    const { toast, showMessage } = useToast();

    // ── Local UI state ─────────────────────────────────────────────────────────
    const [screen, setScreen] = useState<Screen>(() => (auth.session ? 'home' : 'auth'));
    const [calcIndex, setCalcIndex] = useState(0);
    const [modal, setModal] = useState<ModalState | null>(null);
    const [pendingDelete, setPendingDelete] = useState<PendingDelete | null>(null);
    const [pendingModal, setPendingModal] = useState(false);
    const [deletingId, setDeletingId] = useState<string | null>(null);
    const [defaultCurrency, setDefaultCurrency] = useState(() => storage.getDefaultCurrency());
    const [shuffledPair, setShuffledPair] = useState<{
        wish: WishEquivalent;
        equivalent: Equivalent;
    } | null>(null);

    // ── Session expiry handler (registered once) ───────────────────────────────
    // Uses stable references from hooks so this effect runs exactly once.
    useEffect(() => {
        apiClient.setSessionExpiredHandler(() => {
            auth.clearSession();
            items.clearItems();
            setScreen('auth');
        });
    }, [auth.clearSession, items.clearItems]);

    // ── Data loading ───────────────────────────────────────────────────────────
    // items.refresh has stable identity ([] deps + reads activeWishId via ref),
    // so this effect only re-fires when session changes — not on every wish click.
    useEffect(() => {
        if (auth.session) {
            void items.refresh(auth.session).then(() => setCalcIndex(0));
        } else {
            items.clearItems();
        }
    }, [auth.session, items.refresh, items.clearItems]);

    // ── Auth handlers ──────────────────────────────────────────────────────────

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
        setShuffledPair(null);
        setScreen('auth');
    }, [auth.logout, items.clearItems]);

    // ── Delete flow (ConfirmModal replaces window.confirm) ─────────────────────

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
            setCalcIndex(0); // BUG FIX: reset index so it never points beyond the new array
            showMessage('Запись удалена', 'ok');
        } catch (error) {
            showMessage(error instanceof Error ? error.message : 'Не удалось удалить запись', 'err');
        } finally {
            setDeletingId(null);
        }
    }, [auth.session, pendingDelete, items.refresh, showMessage]);

    // ── Add / Edit flow ────────────────────────────────────────────────────────

    const submitModal = useCallback(
        async (payload: { title: string; price: number; currency: string }) => {
            if (!auth.session || !modal) return;
            const collection = modal.kind === 'wish' ? 'wishes' : 'expenses';

            // Track if we're editing the currently active wish so we can re-point
            // activeWishId to the newly created item's UUID after DELETE + POST.
            const wasActiveWish =
                modal.kind === 'wish' && modal.item?.id === items.activeWishId;

            setPendingModal(true);
            try {
                if (modal.item) {
                    // No PATCH endpoint — emulate edit via DELETE + POST.
                    // Capture the new ID immediately to fix the activeWishId bug:
                    // before this fix, the ID was lost and the UI silently switched
                    // to whichever wish happened to be first after the reload.
                    await itemApi.remove(auth.session.userId, collection, modal.item.id);
                    const { id: newId } = await itemApi.add(auth.session.userId, collection, payload);
                    await items.refresh(auth.session);
                    setCalcIndex(0);
                    if (wasActiveWish) {
                        items.setActiveWishId(newId);
                    }
                } else {
                    await itemApi.add(auth.session.userId, collection, payload);
                    await items.refresh(auth.session);
                    setCalcIndex(0);
                }
                showMessage(modal.item ? 'Запись обновлена' : 'Запись добавлена', 'ok');
                setModal(null);
                setShuffledPair(null);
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

    // ── Wish selection ─────────────────────────────────────────────────────────

    const selectWish = useCallback(
        (id: string) => {
            items.setActiveWishId(id);
            setShuffledPair(null);
            setScreen('home');
        },
        [items.setActiveWishId],
    );

    // ── Shuffle (home screen orange block) ─────────────────────────────────────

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
        const wishEntry = shuffledCandidates[Math.floor(Math.random() * shuffledCandidates.length)];
        const equivalent =
            wishEntry.equivalents[Math.floor(Math.random() * wishEntry.equivalents.length)];
        setShuffledPair({ wish: wishEntry.wish, equivalent });
    }, [shuffledCandidates]);

    // ── Render ─────────────────────────────────────────────────────────────────

    // Narrow the type: below this guard auth.session is AuthSession (not null).
    const session = auth.session;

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
                    firstName={session.firstName}
                    wishes={items.wishes}
                    expenses={items.expenses}
                    activeWishId={items.activeWishId}
                    calcData={items.calcData}
                    shuffledPair={shuffledPair}
                    onShuffle={shuffleOrange}
                    onNavigate={setScreen}
                />
            )}

            {screen === 'wishes' && (
                <ItemsScreen
                    kind="wish"
                    items={items.wishes}
                    activeWishId={items.activeWishId}
                    loading={items.loading}
                    deletingId={deletingId}
                    onBack={() => setScreen('home')}
                    onAdd={() => setModal({ kind: 'wish' })}
                    onEdit={(item) => setModal({ kind: 'wish', item })}
                    onDelete={(item) => requestDelete('wish', item)}
                    onSelectWish={selectWish}
                />
            )}

            {screen === 'expenses' && (
                <ItemsScreen
                    kind="expense"
                    items={items.expenses}
                    activeWishId={items.activeWishId}
                    loading={items.loading}
                    deletingId={deletingId}
                    onBack={() => setScreen('home')}
                    onAdd={() => setModal({ kind: 'expense' })}
                    onEdit={(item) => setModal({ kind: 'expense', item })}
                    onDelete={(item) => requestDelete('expense', item)}
                    onSelectWish={selectWish}
                />
            )}

            {screen === 'calculator' && (
                <CalculatorScreen
                    data={items.calcData}
                    index={calcIndex}
                    onIndexChange={setCalcIndex}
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
                    onFirstNameChange={(firstName) => auth.updateFirstName(firstName)}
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