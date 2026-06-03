import { useCallback, useRef, useState } from 'react';
import { itemApi } from '../api/services';
import type { AuthSession, CalculateResult, ExpenseTab, Item } from '../types/api';
import { storage } from '../utils/storage';

export interface UseItemsReturn {
    wishes: Item[];
    expenses: Item[];
    currencies: string[];
    calcData: CalculateResult | null;
    activeWishId: string;
    activeFavoriteExpenseId: string;
    loading: boolean;
    error: string | null;
    /** Changes active wish without triggering a data reload. */
    setActiveWishId: (id: string) => void;
    /** Changes active favourite expense without triggering a data reload. */
    setActiveFavoriteExpenseId: (id: string) => void;
    /**
     * Reloads all data from the server.
     * Stable reference — safe to put in useEffect deps without causing loops,
     * because activeWishId / activeFavoriteExpenseId are read from refs.
     */
    refresh: (session: AuthSession) => Promise<void>;
    /**
     * Fetches calculate data for a specific tab.
     * Stable reference, used by CalculatorScreen to load per-tab data.
     */
    fetchTab: (session: AuthSession, tab: ExpenseTab) => Promise<CalculateResult | null>;
    clearItems: () => void;
}

const FALLBACK_CURRENCIES = ['RUB', 'USD', 'EUR'];

export function useItems(): UseItemsReturn {
    const [wishes, setWishes] = useState<Item[]>([]);
    const [expenses, setExpenses] = useState<Item[]>([]);
    const [currencies, setCurrencies] = useState<string[]>(FALLBACK_CURRENCIES);
    const [calcData, setCalcData] = useState<CalculateResult | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    // Dual storage: state for renders, ref for stable closures.
    const [activeWishId, setActiveWishIdState] = useState<string>(
        () => storage.getActiveWishId(),
    );
    const activeWishIdRef = useRef<string>(storage.getActiveWishId());

    const [activeFavoriteExpenseId, setActiveFavoriteExpenseIdState] = useState<string>(
        () => storage.getActiveFavoriteExpenseId(),
    );
    const activeFavoriteExpenseIdRef = useRef<string>(storage.getActiveFavoriteExpenseId());

    const setActiveWishId = useCallback((id: string) => {
        activeWishIdRef.current = id;
        setActiveWishIdState(id);
        storage.setActiveWishId(id);
    }, []);

    const setActiveFavoriteExpenseId = useCallback((id: string) => {
        activeFavoriteExpenseIdRef.current = id;
        setActiveFavoriteExpenseIdState(id);
        storage.setActiveFavoriteExpenseId(id);
    }, []);

    // Empty deps [] → stable reference across renders.
    const refresh = useCallback(async (session: AuthSession) => {
        setLoading(true);
        setError(null);
        const base = storage.getDefaultCurrency() || 'RUB';
        try {
            const [currencyResponse, wishesResponse, expensesResponse] = await Promise.all([
                itemApi.currencies(base).catch(() => ({ base, currencies: FALLBACK_CURRENCIES })),
                itemApi.list(session.userId, 'wishes', base),
                itemApi.list(session.userId, 'expenses', base),
            ]);

            setCurrencies(
                currencyResponse.currencies.length
                    ? currencyResponse.currencies
                    : FALLBACK_CURRENCIES,
            );
            setWishes(wishesResponse.items);
            setExpenses(expensesResponse.items);

            // Normalize activeWishId: keep if still exists, else fall back to first
            const nextWishId = wishesResponse.items.some(
                (w) => w.id === activeWishIdRef.current,
            )
                ? activeWishIdRef.current
                : wishesResponse.items[0]?.id ?? '';
            activeWishIdRef.current = nextWishId;
            setActiveWishIdState(nextWishId);
            storage.setActiveWishId(nextWishId);

            // Normalize activeFavoriteExpenseId: keep if still exists, else reset (don't auto-pick)
            const favStillExists = expensesResponse.items.some(
                (e) => e.id === activeFavoriteExpenseIdRef.current,
            );
            if (!favStillExists) {
                activeFavoriteExpenseIdRef.current = '';
                setActiveFavoriteExpenseIdState('');
                storage.setActiveFavoriteExpenseId('');
            }

            if (wishesResponse.items.length && expensesResponse.items.length) {
                const calc = await itemApi.calculate(session.userId, base, 'all');
                setCalcData(calc);
            } else {
                setCalcData(null);
            }
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Не удалось загрузить данные');
        } finally {
            setLoading(false);
        }
    }, []); // ← intentionally empty: reads via refs and storage

    // Stable: no deps that change during the session.
    const fetchTab = useCallback(
        async (session: AuthSession, tab: ExpenseTab): Promise<CalculateResult | null> => {
            const base = storage.getDefaultCurrency() || 'RUB';
            try {
                return await itemApi.calculate(session.userId, base, tab);
            } catch {
                return null;
            }
        },
        [],
    );

    const clearItems = useCallback(() => {
        setWishes([]);
        setExpenses([]);
        setCurrencies(FALLBACK_CURRENCIES);
        setCalcData(null);
        setError(null);
        activeWishIdRef.current = '';
        setActiveWishIdState('');
        storage.setActiveWishId('');
        activeFavoriteExpenseIdRef.current = '';
        setActiveFavoriteExpenseIdState('');
        storage.setActiveFavoriteExpenseId('');
    }, []);

    return {
        wishes,
        expenses,
        currencies,
        calcData,
        activeWishId,
        activeFavoriteExpenseId,
        loading,
        error,
        setActiveWishId,
        setActiveFavoriteExpenseId,
        refresh,
        fetchTab,
        clearItems,
    };
}