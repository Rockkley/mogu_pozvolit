// The on-device database: one JSON document in localStorage (or any KeyValueStore).
// The dataset is tiny (a few dozen wishes/expenses), so a single document keeps the
// code simple, atomic per write and trivially testable.
import { DB_STORAGE_KEY, DEFAULT_LANGUAGE, LOCAL_USER_ID, SUPPORTED_LANGUAGES } from './constants';
import { HttpError } from './errors';
import { pickRates } from './fx';
import type {
    ItemType,
    LocalDbData,
    RatesBook,
    StoredItem,
    StoredPreferences,
    StoredUser,
} from './types';

export interface KeyValueStore {
    getItem(key: string): string | null;
    setItem(key: string, value: string): void;
    removeItem(key: string): void;
}

export class MemoryStore implements KeyValueStore {
    private readonly map = new Map<string, string>();

    getItem(key: string): string | null {
        return this.map.get(key) ?? null;
    }

    setItem(key: string, value: string): void {
        this.map.set(key, value);
    }

    removeItem(key: string): void {
        this.map.delete(key);
    }
}

export interface DbOptions {
    /** Milliseconds since epoch. */
    now: () => number;
    newId: () => string;
    /** Language preselected on the very first launch (device language when supported). */
    defaultLanguage: string;
    bundledRates: RatesBook;
}

const nowSec = (opts: DbOptions): number => Math.floor(opts.now() / 1000);

function freshData(opts: DbOptions): LocalDbData {
    const t = nowSec(opts);
    const language = (SUPPORTED_LANGUAGES as readonly string[]).includes(opts.defaultLanguage)
        ? opts.defaultLanguage
        : DEFAULT_LANGUAGE;

    return {
        schemaVersion: 1,
        user: {
            id: LOCAL_USER_ID,
            nickname: '',
            email: '',
            salary: 0,
            salaryCurrency: 'RUB',
            cushion: 0,
            cushionCurrency: 'RUB',
            favoriteExpenseId: '',
            activeWishId: '',
            displayCurrency: 'RUB',
            createdAt: t,
            lastSeenAt: t,
        },
        preferences: { language, defaultCurrency: 'RUB', currencyOrder: [], updatedAt: t },
        items: [],
        rates: null,
    };
}

const isRecord = (v: unknown): v is Record<string, unknown> =>
    typeof v === 'object' && v !== null && !Array.isArray(v);
const str = (v: unknown, d = ''): string => (typeof v === 'string' ? v : d);
const num = (v: unknown, d = 0): number => (typeof v === 'number' && Number.isFinite(v) ? v : d);

function readItem(v: unknown): StoredItem | null {
    if (!isRecord(v)) return null;
    const type = v.type === 'wish' || v.type === 'expense' ? v.type : null;
    const id = str(v.id);
    if (type === null || id === '' || str(v.title) === '' || num(v.price) <= 0) return null;

    return {
        id,
        type,
        title: str(v.title),
        price: num(v.price),
        currency: str(v.currency),
        createdAt: num(v.createdAt),
        expenseKind: str(v.expenseKind),
        category: str(v.category),
        period: str(v.period),
        periodDays: num(v.periodDays),
        source: str(v.source),
        suggestionId: str(v.suggestionId),
    };
}

/** Rebuilds a full document from whatever was persisted, filling gaps with defaults. */
function readData(raw: unknown, opts: DbOptions): LocalDbData | null {
    if (!isRecord(raw) || raw.schemaVersion !== 1) return null;

    const base = freshData(opts);
    const u = isRecord(raw.user) ? raw.user : {};
    const p = isRecord(raw.preferences) ? raw.preferences : {};

    const user: StoredUser = {
        id: LOCAL_USER_ID,
        nickname: str(u.nickname),
        email: str(u.email),
        salary: num(u.salary),
        salaryCurrency: str(u.salaryCurrency, base.user.salaryCurrency) || base.user.salaryCurrency,
        cushion: num(u.cushion),
        cushionCurrency: str(u.cushionCurrency, base.user.cushionCurrency) || base.user.cushionCurrency,
        favoriteExpenseId: str(u.favoriteExpenseId),
        activeWishId: str(u.activeWishId),
        displayCurrency: str(u.displayCurrency, base.user.displayCurrency) || base.user.displayCurrency,
        createdAt: num(u.createdAt, base.user.createdAt),
        lastSeenAt: num(u.lastSeenAt, base.user.lastSeenAt),
    };

    const preferences: StoredPreferences = {
        language: str(p.language, base.preferences.language) || base.preferences.language,
        defaultCurrency: str(p.defaultCurrency, 'RUB') || 'RUB',
        currencyOrder: Array.isArray(p.currencyOrder)
            ? p.currencyOrder.filter((c): c is string => typeof c === 'string')
            : [],
        updatedAt: num(p.updatedAt, base.preferences.updatedAt),
    };

    const items = Array.isArray(raw.items)
        ? raw.items.map(readItem).filter((i): i is StoredItem => i !== null)
        : [];

    let rates: RatesBook | null = null;
    if (isRecord(raw.rates) && isRecord(raw.rates.rates) && num(raw.rates.updatedAt) > 0) {
        const map: Record<string, number> = {};
        for (const [code, value] of Object.entries(raw.rates.rates)) {
            if (typeof value === 'number' && Number.isFinite(value) && value > 0) map[code] = value;
        }
        if (map.USD === 1) rates = { base: 'USD', rates: map, updatedAt: num(raw.rates.updatedAt) };
    }

    return { schemaVersion: 1, user, preferences, items, rates };
}

export class LocalDatabase {
    private data: LocalDbData;
    private readonly store: KeyValueStore;
    private readonly opts: DbOptions;

    constructor(store: KeyValueStore, opts: DbOptions) {
        this.store = store;
        this.opts = opts;
        this.data = this.load();
    }

    private load(): LocalDbData {
        const raw = this.store.getItem(DB_STORAGE_KEY);
        if (raw === null) return freshData(this.opts);

        try {
            const parsed = readData(JSON.parse(raw) as unknown, this.opts);
            if (parsed !== null) return parsed;
        } catch {
            // fall through to the corrupt-document path
        }

        // Never silently overwrite something we could not read: keep the raw bytes
        // next to the new database so the data can still be recovered by hand.
        try {
            this.store.setItem(`${DB_STORAGE_KEY}.corrupt`, raw);
        } catch {
            // nothing more we can do
        }
        return freshData(this.opts);
    }

    /** Persists `next` and only then makes it current: a failed write leaves the state untouched. */
    private commit(next: LocalDbData): void {
        try {
            this.store.setItem(DB_STORAGE_KEY, JSON.stringify(next));
        } catch {
            throw new HttpError(500, 'could not save data on the device (storage is full or unavailable)');
        }
        this.data = next;
    }

    get user(): Readonly<StoredUser> {
        return this.data.user;
    }

    get preferences(): Readonly<StoredPreferences> {
        return this.data.preferences;
    }

    itemsOfType(type: ItemType): StoredItem[] {
        return this.data.items.filter((i) => i.type === type);
    }

    newItemId(): string {
        return this.opts.newId();
    }

    nowSeconds(): number {
        return nowSec(this.opts);
    }

    addItem(item: StoredItem): void {
        this.commit({ ...this.data, items: [...this.data.items, item] });
    }

    /** Returns false when there is no such item. Like the server, the item type is not checked. */
    removeItem(id: string): boolean {
        const items = this.data.items.filter((i) => i.id !== id);
        if (items.length === this.data.items.length) return false;
        this.commit({ ...this.data, items });
        return true;
    }

    updateUser(patch: Partial<Omit<StoredUser, 'id' | 'createdAt'>>): void {
        this.commit({ ...this.data, user: { ...this.data.user, ...patch, lastSeenAt: this.nowSeconds() } });
    }

    updatePreferences(patch: Partial<Omit<StoredPreferences, 'updatedAt'>>): void {
        this.commit({
            ...this.data,
            preferences: { ...this.data.preferences, ...patch, updatedAt: this.nowSeconds() },
        });
    }

    /** The freshest rates available: bundled snapshot vs. what was fetched at runtime. */
    ratesBook(): RatesBook {
        return pickRates(this.opts.bundledRates, this.data.rates);
    }

    setFetchedRates(book: RatesBook): void {
        this.commit({ ...this.data, rates: book });
    }
}
