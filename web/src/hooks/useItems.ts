import { useCallback, useRef, useState } from 'react';
import { itemApi, userApi } from '../api/services';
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
    userSalary: number;
    userSalaryCurrency: string;
    exchangeRates: Record<string, number>;
    setActiveWishId: (id: string) => void;
    setActiveFavoriteExpenseId: (id: string) => void;
    refresh: (session: AuthSession) => Promise<void>;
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
    const [userSalary, setUserSalary] = useState(0);
    const [userSalaryCurrency, setUserSalaryCurrency] = useState('RUB');
    const [exchangeRates, setExchangeRates] = useState<Record<string, number>>({});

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

    const refresh = useCallback(async (session: AuthSession) => {
        setLoading(true);
        setError(null);

        try {
            const profileResponse = await userApi.profile(session.userId).catch(() => null);
            const base =
                profileResponse?.display_currency?.trim() ||
                storage.getDisplayCurrency() ||
                'RUB';
            storage.setDisplayCurrency(base);

            // Fetch salary from profile
            if (profileResponse) {
                setUserSalary(profileResponse.salary ?? 0);
                setUserSalaryCurrency(profileResponse.salary_currency ?? 'RUB');
            }

            const [currencyResponse, wishesResponse, expensesResponse] = await Promise.all([
                itemApi
                    .currencies(base)
                    .catch(() => ({ base, currencies: FALLBACK_CURRENCIES, rates: {} as Record<string, number> })),
                itemApi.list(session.userId, 'wishes', base),
                itemApi.list(session.userId, 'expenses', base),
            ]);

            setCurrencies(
                currencyResponse.currencies.length
                    ? currencyResponse.currencies
                    : FALLBACK_CURRENCIES,
            );
            // Store exchange rates for forecast calculations
            setExchangeRates(currencyResponse.rates ?? {});

            setWishes(wishesResponse.items);
            setExpenses(expensesResponse.items);

            // ── Active wish: server is source of truth ────────────────────────
            const serverWishId = profileResponse?.active_wish_id ?? '';
            const localWishId = activeWishIdRef.current;
            const candidateWishId = serverWishId || localWishId;
            const nextWishId =
                candidateWishId &&
                wishesResponse.items.some((w) => w.id === candidateWishId)
                    ? candidateWishId
                    : wishesResponse.items[0]?.id ?? '';
            activeWishIdRef.current = nextWishId;
            setActiveWishIdState(nextWishId);
            storage.setActiveWishId(nextWishId);

            // ── Favourite expense: server is source of truth ──────────────────
            const serverFavId = profileResponse?.favorite_expense_id ?? '';
            const localFavId = activeFavoriteExpenseIdRef.current;
            const candidateFavId = serverFavId || localFavId;
            const newFavId =
                candidateFavId &&
                expensesResponse.items.some((e) => e.id === candidateFavId)
                    ? candidateFavId
                    : '';
            activeFavoriteExpenseIdRef.current = newFavId;
            setActiveFavoriteExpenseIdState(newFavId);
            storage.setActiveFavoriteExpenseId(newFavId);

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
    }, []);

    const fetchTab = useCallback(
        async (session: AuthSession, tab: ExpenseTab): Promise<CalculateResult | null> => {
            const base = storage.getDisplayCurrency() || 'RUB';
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
        setUserSalary(0);
        setUserSalaryCurrency('RUB');
        setExchangeRates({});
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
        userSalary,
        userSalaryCurrency,
        exchangeRates,
        setActiveWishId,
        setActiveFavoriteExpenseId,
        refresh,
        fetchTab,
        clearItems,
    };
}