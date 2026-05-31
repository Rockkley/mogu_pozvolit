import { useCallback, useRef, useState } from 'react';
import { itemApi } from '../api/services';
import type { AuthSession, CalculateResult, Item } from '../types/api';
import { storage } from '../utils/storage';

export interface UseItemsReturn {
    wishes: Item[];
    expenses: Item[];
    currencies: string[];
    calcData: CalculateResult | null;
    activeWishId: string;
    loading: boolean;
    error: string | null;
    /** Changes active wish without triggering a data reload. */
    setActiveWishId: (id: string) => void;
    /**
     * Reloads all data from the server.
     * Stable reference — safe to put in useEffect deps without causing loops,
     * because activeWishId is read from a ref rather than captured in a closure.
     */
    refresh: (session: AuthSession) => Promise<void>;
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
    // Without the ref, putting activeWishId in useCallback deps would mean
    // refresh() changes identity on every wish selection → useEffect re-fires → 3 extra HTTP requests.
    const [activeWishId, setActiveWishIdState] = useState<string>(() => storage.getActiveWishId());
    const activeWishIdRef = useRef<string>(storage.getActiveWishId());

    const setActiveWishId = useCallback((id: string) => {
        activeWishIdRef.current = id;
        setActiveWishIdState(id);
        storage.setActiveWishId(id);
    }, []);

    // Empty deps [] → stable reference across renders.
    // Reads activeWishId via ref so it always sees the latest value without
    // needing to appear in the dependency array.
    const refresh = useCallback(async (session: AuthSession) => {
        setLoading(true);
        setError(null);
        try {
            const [currencyResponse, wishesResponse, expensesResponse] = await Promise.all([
                itemApi.currencies('RUB').catch(() => ({ base: 'RUB', currencies: FALLBACK_CURRENCIES })),
                itemApi.list(session.userId, 'wishes', 'RUB'),
                itemApi.list(session.userId, 'expenses', 'RUB'),
            ]);

            setCurrencies(
                currencyResponse.currencies.length ? currencyResponse.currencies : FALLBACK_CURRENCIES,
            );
            setWishes(wishesResponse.items);
            setExpenses(expensesResponse.items);

            // Normalize activeWishId: keep stored value if still present, else fall back to first.
            const nextId = wishesResponse.items.some((w) => w.id === activeWishIdRef.current)
                ? activeWishIdRef.current
                : wishesResponse.items[0]?.id ?? '';

            activeWishIdRef.current = nextId;
            setActiveWishIdState(nextId);
            storage.setActiveWishId(nextId);

            if (wishesResponse.items.length && expensesResponse.items.length) {
                const calc = await itemApi.calculate(session.userId, 'RUB');
                setCalcData(calc);
            } else {
                setCalcData(null);
            }
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Не удалось загрузить данные');
        } finally {
            setLoading(false);
        }
    }, []); // ← intentionally empty: reads activeWishId via ref

    const clearItems = useCallback(() => {
        setWishes([]);
        setExpenses([]);
        setCurrencies(FALLBACK_CURRENCIES);
        setCalcData(null);
        setError(null);
        activeWishIdRef.current = '';
        setActiveWishIdState('');
        storage.setActiveWishId('');
    }, []);

    return {
        wishes,
        expenses,
        currencies,
        calcData,
        activeWishId,
        loading,
        error,
        setActiveWishId,
        refresh,
        clearItems,
    };
}