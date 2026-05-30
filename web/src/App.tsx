import { useCallback, useEffect, useMemo, useState } from 'react';
import { apiClient } from './api/client';
import { authApi, itemApi } from './api/services';
import { Toast, type ToastState } from './components/Toast';
import { AuthScreen } from './features/auth/AuthScreen';
import { CalculatorScreen } from './features/calculator/CalculatorScreen';
import { HomeScreen } from './features/items/HomeScreen';
import { ItemModal } from './features/items/ItemModal';
import { ItemsScreen } from './features/items/ItemsScreen';
import { SettingsScreen } from './features/settings/SettingsScreen';
import type { AuthSession, CalculateResult, Equivalent, Item, ItemKind, WishEquivalent } from './types/api';
import { storage } from './utils/storage';

type Screen = 'auth' | 'home' | 'wishes' | 'expenses' | 'calculator' | 'settings';
interface ModalState { kind: ItemKind; item?: Item }

export function App() {
    const [session, setSession] = useState<AuthSession | null>(() => storage.readSession());
    const [screen, setScreen] = useState<Screen>(() => (storage.readSession() ? 'home' : 'auth'));
    const [wishes, setWishes] = useState<Item[]>([]);
    const [expenses, setExpenses] = useState<Item[]>([]);
    const [currencies, setCurrencies] = useState<string[]>(['RUB', 'USD', 'EUR']);
    const [defaultCurrency, setDefaultCurrency] = useState(() => storage.getDefaultCurrency());
    const [activeWishId, setActiveWishId] = useState(() => storage.getActiveWishId());
    const [calcData, setCalcData] = useState<CalculateResult | null>(null);
    const [calcIndex, setCalcIndex] = useState(0);
    const [modal, setModal] = useState<ModalState | null>(null);
    const [pendingModal, setPendingModal] = useState(false);
    const [loadingLists, setLoadingLists] = useState(false);
    const [toast, setToast] = useState<ToastState>(null);
    const [shuffledPair, setShuffledPair] = useState<{ wish: WishEquivalent; equivalent: Equivalent } | null>(null);

    const showMessage = useCallback((message: string, tone: 'ok' | 'err') => {
        setToast({ message, tone });
        window.setTimeout(() => setToast(null), 2600);
    }, []);

    const logout = useCallback(async () => {
        try {
            if (session?.token) await authApi.logout();
        } catch {
            // Logout must be idempotent for the UI: local session is cleared anyway.
        }
        apiClient.setToken('');
        storage.clearSession();
        setSession(null);
        setWishes([]);
        setExpenses([]);
        setCalcData(null);
        setScreen('auth');
    }, [session?.token]);

    useEffect(() => {
        apiClient.setToken(session?.token ?? '');
        apiClient.setSessionExpiredHandler(() => {
            storage.clearSession();
            setSession(null);
            setScreen('auth');
        });
    }, [session?.token]);

    const refreshData = useCallback(async (currentSession = session) => {
        if (!currentSession) return;
        setLoadingLists(true);
        try {
            const [currencyResponse, wishesResponse, expensesResponse] = await Promise.all([
                itemApi.currencies('RUB').catch(() => ({ base: 'RUB', currencies: ['RUB', 'USD', 'EUR'] })),
                itemApi.list(currentSession.userId, 'wishes', 'RUB'),
                itemApi.list(currentSession.userId, 'expenses', 'RUB'),
            ]);
            setCurrencies(currencyResponse.currencies.length ? currencyResponse.currencies : ['RUB', 'USD', 'EUR']);
            setWishes(wishesResponse.items);
            setExpenses(expensesResponse.items);
            const nextActiveId = wishesResponse.items.some((wish) => wish.id === activeWishId)
                ? activeWishId
                : wishesResponse.items[0]?.id ?? '';
            setActiveWishId(nextActiveId);
            storage.setActiveWishId(nextActiveId);
            if (wishesResponse.items.length && expensesResponse.items.length) {
                const calculation = await itemApi.calculate(currentSession.userId, 'RUB');
                setCalcData(calculation);
            } else {
                setCalcData(null);
            }
            setShuffledPair(null);
        } catch (error) {
            showMessage(error instanceof Error ? error.message : 'Не удалось загрузить данные', 'err');
        } finally {
            setLoadingLists(false);
        }
    }, [activeWishId, session, showMessage]);

    useEffect(() => {
        if (session) void refreshData(session);
    }, [session, refreshData]);

    const handleAuthenticated = (nextSession: AuthSession) => {
        storage.saveSession(nextSession);
        apiClient.setToken(nextSession.token);
        setSession(nextSession);
        setScreen('home');
    };

    const selectWish = (id: string) => {
        setActiveWishId(id);
        storage.setActiveWishId(id);
        setShuffledPair(null);
        setScreen('home');
    };

    const submitModal = async (payload: { title: string; price: number; currency: string }) => {
        if (!session || !modal) return;
        if (!payload.title || !Number.isFinite(payload.price) || payload.price <= 0) {
            showMessage('Заполните все поля корректно', 'err');
            return;
        }
        const collection = modal.kind === 'wish' ? 'wishes' : 'expenses';
        setPendingModal(true);
        try {
            if (modal.item) {
                await itemApi.remove(session.userId, collection, modal.item.id);
            }
            await itemApi.add(session.userId, collection, payload);
            await refreshData(session);
            showMessage(modal.item ? 'Запись обновлена' : 'Запись добавлена', 'ok');
            setModal(null);
        } catch (error) {
            showMessage(error instanceof Error ? error.message : 'Не удалось сохранить запись', 'err');
        } finally {
            setPendingModal(false);
        }
    };

    const deleteItem = async (kind: ItemKind, item: Item) => {
        if (!session || !window.confirm(`Удалить «${item.title}»?`)) return;
        try {
            await itemApi.remove(session.userId, kind === 'wish' ? 'wishes' : 'expenses', item.id);
            await refreshData(session);
            showMessage('Запись удалена', 'ok');
        } catch (error) {
            showMessage(error instanceof Error ? error.message : 'Не удалось удалить запись', 'err');
        }
    };

    const shuffledCandidates = useMemo(() => calcData?.wishes
        .map((wish) => ({ wish, equivalents: wish.equivalents.filter((equivalent) => equivalent.count > 0) }))
        .filter((entry) => entry.equivalents.length) ?? [], [calcData]);

    const shuffleOrange = () => {
        if (!shuffledCandidates.length) return;
        const wishEntry = shuffledCandidates[Math.floor(Math.random() * shuffledCandidates.length)];
        const equivalent = wishEntry.equivalents[Math.floor(Math.random() * wishEntry.equivalents.length)];
        setShuffledPair({ wish: wishEntry.wish, equivalent });
    };

    return (
        <div className="app-shell">
            <Toast toast={toast} />
            {!session || screen === 'auth' ? <AuthScreen onAuthenticated={handleAuthenticated} onMessage={showMessage} /> : null}
            {session && screen === 'home' ? (
                <HomeScreen firstName={session.firstName} wishes={wishes} expenses={expenses} activeWishId={activeWishId} calcData={calcData} shuffledPair={shuffledPair} onShuffle={shuffleOrange} onNavigate={setScreen} />
            ) : null}
            {session && screen === 'wishes' ? (
                <ItemsScreen kind="wish" items={wishes} activeWishId={activeWishId} loading={loadingLists} onBack={() => setScreen('home')} onAdd={() => setModal({ kind: 'wish' })} onEdit={(item) => setModal({ kind: 'wish', item })} onDelete={(item) => void deleteItem('wish', item)} onSelectWish={selectWish} />
            ) : null}
            {session && screen === 'expenses' ? (
                <ItemsScreen kind="expense" items={expenses} activeWishId={activeWishId} loading={loadingLists} onBack={() => setScreen('home')} onAdd={() => setModal({ kind: 'expense' })} onEdit={(item) => setModal({ kind: 'expense', item })} onDelete={(item) => void deleteItem('expense', item)} onSelectWish={selectWish} />
            ) : null}
            {session && screen === 'calculator' ? <CalculatorScreen data={calcData} index={calcIndex} onIndexChange={setCalcIndex} onBack={() => setScreen('home')} /> : null}
            {session && screen === 'settings' ? (
                <SettingsScreen session={session} currencies={currencies} defaultCurrency={defaultCurrency} onBack={() => setScreen('home')} onLogout={() => void logout()} onDefaultCurrencyChange={(currency) => { storage.setDefaultCurrency(currency); setDefaultCurrency(currency); }} onFirstNameChange={(firstName) => { storage.setFirstName(firstName); setSession({ ...session, firstName }); }} onMessage={showMessage} />
            ) : null}
            {modal ? <ItemModal kind={modal.kind} item={modal.item} currencies={currencies} defaultCurrency={defaultCurrency} pending={pendingModal} onClose={() => setModal(null)} onSubmit={(payload) => void submitModal(payload)} /> : null}
        </div>
    );
}
