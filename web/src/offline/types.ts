export type ItemType = 'wish' | 'expense';

/** One wish or expense as persisted on the device (the on-device twin of entity.Item). */
export interface StoredItem {
    id: string;
    type: ItemType;
    title: string;
    price: number;
    currency: string;
    /** Unix seconds — the server stores second precision too, which matters for sort ties. */
    createdAt: number;
    expenseKind: string;
    category: string;
    period: string;
    periodDays: number;
    source: string;
    suggestionId: string;
}

export interface StoredUser {
    id: string;
    nickname: string;
    email: string;
    salary: number;
    salaryCurrency: string;
    cushion: number;
    cushionCurrency: string;
    favoriteExpenseId: string;
    activeWishId: string;
    displayCurrency: string;
    createdAt: number;
    lastSeenAt: number;
}

export interface StoredPreferences {
    language: string;
    defaultCurrency: string;
    currencyOrder: string[];
    updatedAt: number;
}

/** Exchange rates as "units of <code> per 1 USD" — any other base is derived (see fx.ts). */
export interface RatesBook {
    base: 'USD';
    rates: Record<string, number>;
    /** Unix seconds. */
    updatedAt: number;
}

export interface LocalDbData {
    schemaVersion: 1;
    user: StoredUser;
    preferences: StoredPreferences;
    items: StoredItem[];
    /** Rates fetched at runtime; replaces the bundled snapshot while it is newer. */
    rates: RatesBook | null;
}
