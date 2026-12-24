// Pure business logic of the server (internal/domain/usecase/item_list, currency,
// currencyorder, dto.AddItemDTO) ported to TypeScript so the Android build can run
// without a backend. Every function here is a deliberate 1:1 port — keep them in
// sync with the Go code; tests/offline/golden.test.ts compares both implementations.
import { HttpError, UnsupportedCurrencyError } from './errors';
import type { StoredItem } from './types';

export type Rates = Readonly<Record<string, number>>;
export type ExpenseTab = 'all' | 'one_time' | 'recurring';

export interface ListQuery {
    page: number;
    pageSize: number;
    sort: string;
    dir: string;
    baseCurrency: string;
}

export interface PricedItem {
    item: StoredItem;
    priceBase: number;
}

// ── Currency ────────────────────────────────────────────────────────────────

export function normalizeCurrencyCode(code: string): string {
    return code.trim().toUpperCase();
}

const CURRENCY_CODE_RE = /^[A-Z]{3,4}$/;

/** currency.IsValidCode */
export function isValidCurrencyCode(code: string): boolean {
    return CURRENCY_CODE_RE.test(normalizeCurrencyCode(code));
}

function ownRate(rates: Rates, code: string): number | undefined {
    return Object.prototype.hasOwnProperty.call(rates, code) ? rates[code] : undefined;
}

/**
 * currency.ConvertCurrency — rates map form: 1 base = rates[target] units of target,
 * so an amount in `from` converts to base as amount / rates[from].
 */
export function convertCurrency(amount: number, from: string, base: string, rates: Rates): number {
    const f = normalizeCurrencyCode(from);
    const b = normalizeCurrencyCode(base);

    if (amount === 0) return 0;
    if (f === b) return amount;
    if (f === '' || b === '') throw new UnsupportedCurrencyError('empty currency');

    const r = ownRate(rates, f);
    if (r === undefined || !(r > 0)) throw new UnsupportedCurrencyError(f);

    return amount / r;
}

// ── Item helpers ────────────────────────────────────────────────────────────

/** entity.Item.DaysPerPeriod */
export function daysPerPeriod(item: Pick<StoredItem, 'period' | 'periodDays'>): number {
    switch (item.period) {
        case 'weekly':
            return 7;
        case 'monthly':
            return 30;
        case 'every_n_days':
            return item.periodDays > 0 ? item.periodDays : 0;
        default:
            return 0;
    }
}

/** Go compares strings byte-wise (UTF-8) which equals code-point order; JS `<` is UTF-16 order. */
export function compareCodePoints(a: string, b: string): number {
    const ia = a[Symbol.iterator]();
    const ib = b[Symbol.iterator]();
    for (;;) {
        const x = ia.next();
        const y = ib.next();
        if (x.done === true && y.done === true) return 0;
        if (x.done === true) return -1;
        if (y.done === true) return 1;
        const cx = x.value.codePointAt(0) ?? 0;
        const cy = y.value.codePointAt(0) ?? 0;
        if (cx !== cy) return cx < cy ? -1 : 1;
    }
}

export interface SortView {
    title: string;
    price: number;
    /** Unix seconds. */
    date: number;
}

/** item_list.itemLess */
export function itemLess(a: SortView, b: SortView, key: string, dir: string): boolean {
    const asc = dir !== 'desc';

    switch (key) {
        case 'cost':
            if (a.price !== b.price) return (a.price < b.price) === asc;
            break;
        case 'date':
            if (a.date !== b.date) return (a.date < b.date) === asc;
            break;
        default: {
            const c = compareCodePoints(a.title, b.title);
            if (c !== 0) return (c < 0) === asc;
        }
    }

    return a.date < b.date;
}

/** sort.SliceStable equivalent (Array.prototype.sort is stable). */
export function sortStable<T>(arr: readonly T[], less: (a: T, b: T) => boolean): T[] {
    return [...arr].sort((a, b) => (less(a, b) ? -1 : less(b, a) ? 1 : 0));
}

const viewOf = (title: string, price: number, date: number): SortView => ({ title, price, date });

// ── Query ───────────────────────────────────────────────────────────────────

export interface RawQuery {
    page?: number;
    pageSize?: number;
    sort?: string;
    dir?: string;
    baseCurrency?: string;
}

/** item_list.normalizeQuery */
export function normalizeQuery(q: RawQuery): ListQuery {
    return {
        page: q.page !== undefined && q.page >= 1 ? q.page : 1,
        pageSize: q.pageSize !== undefined && q.pageSize >= 1 ? q.pageSize : 5,
        sort: q.sort !== undefined && q.sort !== '' ? q.sort : 'name',
        dir: q.dir === 'desc' ? 'desc' : 'asc',
        baseCurrency: q.baseCurrency !== undefined && q.baseCurrency !== '' ? q.baseCurrency : 'RUB',
    };
}

// ── List ────────────────────────────────────────────────────────────────────

export function listItems(
    items: readonly StoredItem[],
    q: ListQuery,
    rates: Rates,
): { items: PricedItem[]; total: number } {
    const priced: PricedItem[] = items.map((item) => ({
        item,
        priceBase: convertCurrency(item.price, item.currency, q.baseCurrency, rates),
    }));

    const sorted = sortStable(priced, (a, b) =>
        itemLess(
            viewOf(a.item.title, a.priceBase, a.item.createdAt),
            viewOf(b.item.title, b.priceBase, b.item.createdAt),
            q.sort,
            q.dir,
        ),
    );

    const total = sorted.length;
    const start = (q.page - 1) * q.pageSize;
    if (start >= total) return { items: [], total };

    return { items: sorted.slice(start, Math.min(start + q.pageSize, total)), total };
}

// ── Calculate ───────────────────────────────────────────────────────────────

export interface EquivalentJson {
    expense_title: string;
    expense_price: number;
    expense_currency: string;
    expense_price_base: number;
    expense_created_at: number;
    expense_kind: string;
    category: string;
    period: string;
    period_days?: number;
    count: number;
    is_best: boolean;
}

export interface WishEquivalentJson {
    wish_title: string;
    wish_price: number;
    wish_currency: string;
    wish_price_base: number;
    wish_created_at: number;
    equivalents: EquivalentJson[];
}

export interface ExpenseSummaryJson {
    total_base: number;
    total_monthly: number;
    total_weekly: number;
    base_currency: string;
}

export interface CalculateJson {
    base_currency: string;
    rates_updated_at: number;
    tab: string;
    wishes: WishEquivalentJson[];
    page: number;
    page_size: number;
    total_wishes: number;
    has_next: boolean;
    summary: ExpenseSummaryJson;
}

interface CalcEquiv {
    expense: StoredItem;
    priceBase: number;
    count: number;
}

interface CalcWish {
    wish: StoredItem;
    priceBase: number;
    equivs: CalcEquiv[];
}

/** math.Round: half away from zero (JS Math.round rounds half up — identical for positives, fixed here for negatives). */
function goRound(x: number): number {
    return x < 0 ? -Math.round(-x) : Math.round(x);
}

/** item_list.filterExpensesByTab */
export function filterExpensesByTab(expenses: readonly StoredItem[], tab: ExpenseTab): StoredItem[] {
    if (tab === 'all') return [...expenses];
    return expenses.filter(
        (e) =>
            (tab === 'one_time' && e.expenseKind === 'one_time') ||
            (tab === 'recurring' && e.expenseKind === 'recurring'),
    );
}

/** item_list.buildSummary */
export function buildSummary(
    expenses: readonly StoredItem[],
    base: string,
    rates: Rates,
): Omit<ExpenseSummaryJson, 'base_currency'> {
    let totalOneTime = 0;
    let totalMonthly = 0;

    for (const e of expenses) {
        const pb = convertCurrency(e.price, e.currency, base, rates);

        switch (e.expenseKind) {
            case 'one_time':
                totalOneTime += pb;
                break;
            case 'recurring': {
                const days = daysPerPeriod(e);
                if (days > 0) totalMonthly += (pb * 30.0) / days;
                break;
            }
            default:
                // Legacy items with an empty kind count as one-time.
                totalOneTime += pb;
        }
    }

    return {
        total_base: totalOneTime + totalMonthly,
        total_monthly: totalMonthly,
        total_weekly: (totalMonthly / 30.0) * 7.0,
    };
}

function buildEquivs(
    wishPriceBase: number,
    expenses: readonly StoredItem[],
    base: string,
    rates: Rates,
): CalcEquiv[] {
    const out: CalcEquiv[] = [];

    for (const e of expenses) {
        if (e.price <= 0) continue;

        const eb = convertCurrency(e.price, e.currency, base, rates);
        if (eb <= 0) continue;

        out.push({ expense: e, priceBase: eb, count: goRound(wishPriceBase / eb) });
    }

    return out;
}

function buildWishEquivalent(row: CalcWish, key: string, dir: string): WishEquivalentJson {
    const positive: CalcEquiv[] = [];
    let maxCnt = -1;

    for (const e of row.equivs) {
        if (e.count <= 0) continue;
        positive.push(e);
        if (e.count > maxCnt) maxCnt = e.count;
    }

    const sorted = sortStable(positive, (a, b) =>
        itemLess(
            viewOf(a.expense.title, a.priceBase, a.expense.createdAt),
            viewOf(b.expense.title, b.priceBase, b.expense.createdAt),
            key,
            dir,
        ),
    );

    let bestMarked = false;
    const equivalents: EquivalentJson[] = sorted.map((e) => {
        const isBest = !bestMarked && maxCnt >= 0 && e.count === maxCnt;
        if (isBest) bestMarked = true;

        const out: EquivalentJson = {
            expense_title: e.expense.title,
            expense_price: e.expense.price,
            expense_currency: e.expense.currency,
            expense_price_base: e.priceBase,
            expense_created_at: e.expense.createdAt,
            expense_kind: e.expense.expenseKind,
            category: e.expense.category,
            period: e.expense.period,
            count: e.count,
            is_best: isBest,
        };
        if (e.expense.periodDays !== 0) out.period_days = e.expense.periodDays;
        return out;
    });

    return {
        wish_title: row.wish.title,
        wish_price: row.wish.price,
        wish_currency: row.wish.currency,
        wish_price_base: row.priceBase,
        wish_created_at: row.wish.createdAt,
        equivalents,
    };
}

/** item_list.CalculateWithTab */
export function calculate(
    wishes: readonly StoredItem[],
    allExpenses: readonly StoredItem[],
    q: ListQuery,
    tab: ExpenseTab,
    rates: Rates,
    ratesUpdatedAt: number,
): CalculateJson {
    const expenses = filterExpensesByTab(allExpenses, tab);
    const summary = buildSummary(expenses, q.baseCurrency, rates);

    const rows: CalcWish[] = wishes.map((wish) => {
        const priceBase = convertCurrency(wish.price, wish.currency, q.baseCurrency, rates);
        return { wish, priceBase, equivs: buildEquivs(priceBase, expenses, q.baseCurrency, rates) };
    });

    const sortedRows = sortStable(rows, (a, b) =>
        itemLess(
            viewOf(a.wish.title, a.priceBase, a.wish.createdAt),
            viewOf(b.wish.title, b.priceBase, b.wish.createdAt),
            q.sort,
            q.dir,
        ),
    );

    const totalWishes = sortedRows.length;
    let start = (q.page - 1) * q.pageSize;
    if (start > totalWishes) start = totalWishes;
    const end = Math.min(start + q.pageSize, totalWishes);

    return {
        base_currency: q.baseCurrency,
        rates_updated_at: ratesUpdatedAt,
        tab,
        wishes: sortedRows.slice(start, end).map((row) => buildWishEquivalent(row, q.sort, q.dir)),
        page: q.page,
        page_size: q.pageSize,
        total_wishes: totalWishes,
        has_next: q.page * q.pageSize < totalWishes,
        summary: { ...summary, base_currency: q.baseCurrency },
    };
}

// ── AddItemDTO.Validate ─────────────────────────────────────────────────────

export interface AddItemInput {
    title: string;
    price: number;
    currency: string;
    expenseKind: string;
    category: string;
    period: string;
    periodDays: number;
    source: string;
    suggestionId: string;
}

const runeCount = (s: string): number => Array.from(s).length;

/** dto.AddItemDTO.Validate — same checks, same order, same messages. Returns the normalised input. */
export function validateAddItem(input: AddItemInput): AddItemInput {
    if (runeCount(input.title) < 1) throw new HttpError(400, 'title is required');
    if (input.currency.trim() === '') throw new HttpError(400, 'currency is required');
    if (!Number.isFinite(input.price) || input.price <= 0) throw new HttpError(400, 'price must be positive');
    if (runeCount(input.suggestionId) > 64) throw new HttpError(400, 'suggestion_id is too long');

    const currency = normalizeCurrencyCode(input.currency);

    if (!['', 'one_time', 'recurring'].includes(input.expenseKind)) {
        throw new HttpError(400, "invalid expense_kind: must be 'one_time' or 'recurring'");
    }

    if (input.expenseKind === 'recurring') {
        switch (input.period) {
            case 'weekly':
            case 'monthly':
                break;
            case 'every_n_days':
                if (input.periodDays < 1) {
                    throw new HttpError(400, 'period_days must be >= 1 for every_n_days period');
                }
                break;
            default:
                throw new HttpError(
                    400,
                    'recurring expense requires a valid period: weekly|monthly|every_n_days',
                );
        }
    }

    if (!['manual', 'audit', 'import', ''].includes(input.source)) {
        throw new HttpError(400, "invalid source: must be 'manual', 'audit', or 'import'");
    }

    return { ...input, currency };
}

// ── currencyorder ───────────────────────────────────────────────────────────

/** currencyorder.Sanitize */
export function sanitizeOrder(order: readonly string[]): string[] {
    const seen = new Set<string>();
    const out: string[] = [];
    for (const raw of order) {
        const c = normalizeCurrencyCode(raw);
        if (c === '' || seen.has(c)) continue;
        seen.add(c);
        out.push(c);
    }
    return out;
}

/** currencyorder.Touch — moves code to the front, never mutates the input. */
export function touchOrder(order: readonly string[], code: string): string[] {
    const clean = sanitizeOrder(order);
    const c = normalizeCurrencyCode(code);
    if (c === '') return clean;
    return [c, ...clean.filter((x) => x !== c)];
}
