// An in-process implementation of the HTTP API (internal/transport/handlers) on top of
// LocalDatabase. ApiClient routes requests here instead of fetch() in the on-device
// build, so every service, hook and screen keeps working unchanged: same paths, same
// JSON shapes, same status codes and {error} bodies.
import { LOCAL_TOKEN, LOCAL_USER_ID, SUPPORTED_LANGUAGES } from './constants';
import type { LocalDatabase } from './db';
import { HttpError, UnsupportedCurrencyError } from './errors';
import { ratesForBase, supportedCurrencies } from './fx';
import type { AddItemInput, ExpenseTab, RawQuery } from './logic';
import {
    calculate,
    isValidCurrencyCode,
    listItems,
    normalizeCurrencyCode,
    normalizeQuery,
    touchOrder,
    validateAddItem,
} from './logic';
import type { ItemType, StoredItem } from './types';

export interface HttpResult {
    status: number;
    data: unknown;
}

type Body = Record<string, unknown>;

const NOT_AVAILABLE = 'not available in the offline version';

const ok = (data: unknown, status = 200): HttpResult => ({ status, data });
const noContent = (): HttpResult => ({ status: 204, data: undefined });
const badBody = (): HttpError => new HttpError(400, 'invalid request body');

function bodyOf(raw: unknown): Body {
    if (typeof raw === 'object' && raw !== null && !Array.isArray(raw)) return raw as Body;
    throw badBody();
}

function optString(b: Body, key: string): string | undefined {
    const v = b[key];
    if (v === undefined || v === null) return undefined;
    if (typeof v !== 'string') throw badBody();
    return v;
}

function optNumber(b: Body, key: string): number | undefined {
    const v = b[key];
    if (v === undefined || v === null) return undefined;
    if (typeof v !== 'number' || !Number.isFinite(v)) throw badBody();
    return v;
}

function intParam(p: URLSearchParams, ...names: string[]): number | undefined {
    for (const name of names) {
        const v = p.get(name);
        if (v !== null && v.trim() !== '') {
            const n = Number.parseInt(v, 10);
            if (Number.isFinite(n)) return n;
        }
    }
    return undefined;
}

function parseListQuery(p: URLSearchParams) {
    const raw: RawQuery = {
        page: intParam(p, 'page'),
        pageSize: intParam(p, 'pageSize', 'page_size'),
        sort: p.get('sort') ?? undefined,
        dir: p.get('dir') ?? undefined,
        baseCurrency: normalizeCurrencyCode(p.get('base') ?? ''),
    };
    return normalizeQuery(raw);
}

function itemOut(item: StoredItem, priceBase: number): Record<string, unknown> {
    const out: Record<string, unknown> = {
        id: item.id,
        title: item.title,
        price: item.price,
        currency: item.currency,
        created_at: item.createdAt,
        price_base: priceBase,
    };
    // `omitempty` on the Go side
    if (item.expenseKind !== '') out.expense_kind = item.expenseKind;
    if (item.category !== '') out.category = item.category;
    if (item.period !== '') out.period = item.period;
    if (item.periodDays !== 0) out.period_days = item.periodDays;
    if (item.source !== '') out.source = item.source;
    if (item.suggestionId !== '') out.suggestion_id = item.suggestionId;
    return out;
}

export class LocalApi {
    private readonly db: LocalDatabase;

    constructor(db: LocalDatabase) {
        this.db = db;
    }

    handle(method: string, path: string, body?: unknown): HttpResult {
        try {
            return this.route(method.toUpperCase(), new URL(path, 'http://local'), body);
        } catch (e) {
            if (e instanceof HttpError) return { status: e.status, data: { error: e.message } };
            if (e instanceof UnsupportedCurrencyError) return { status: 400, data: { error: e.message } };
            console.error('offline api: unexpected error', e);
            return { status: 500, data: { error: 'internal error' } };
        }
    }

    private route(method: string, url: URL, body: unknown): HttpResult {
        const seg = url.pathname.split('/').filter((s) => s !== '');
        const q = url.searchParams;
        const only = (...allowed: string[]): void => {
            if (!allowed.includes(method)) throw new HttpError(405, 'method not allowed');
        };

        switch (seg[0]) {
            case 'config':
                only('GET');
                return ok({ telegram_bot_username: '', telegram_bot_id: '' });

            case 'currencies':
                only('GET');
                return this.currencies(q);

            case 'login':
                only('POST');
                return ok({
                    token: LOCAL_TOKEN,
                    user_id: LOCAL_USER_ID,
                    nickname: this.db.user.nickname,
                });

            case 'logout':
                only('POST');
                return noContent();

            case 'register':
            case 'password':
            case 'auth':
            case 'wishes': // POST /wishes/import
                throw new HttpError(400, NOT_AVAILABLE);

            case 'users':
                return this.userRoute(method, seg.slice(1), q, body);

            default:
                throw new HttpError(404, 'not found');
        }
    }

    private userRoute(method: string, seg: string[], q: URLSearchParams, body: unknown): HttpResult {
        const [id, ...rest] = seg;
        if (id !== LOCAL_USER_ID) throw new HttpError(403, 'forbidden');

        const only = (...allowed: string[]): void => {
            if (!allowed.includes(method)) throw new HttpError(405, 'method not allowed');
        };

        const [a, b, c] = rest;

        if (a === undefined) {
            only('GET', 'PATCH');
            return method === 'GET' ? this.getProfile() : this.updateProfile(bodyOf(body));
        }

        switch (a) {
            case 'password':
            case 'telegram':
                throw new HttpError(400, NOT_AVAILABLE);

            case 'preferences':
                if (b === undefined) {
                    only('GET', 'PATCH');
                    return method === 'GET' ? this.getPreferences() : this.updatePreferences(bodyOf(body));
                }
                if (b === 'currencies' && c === 'touch') {
                    only('POST');
                    return this.touchCurrency(bodyOf(body));
                }
                throw new HttpError(404, 'not found');

            case 'wishes':
            case 'expenses': {
                const type: ItemType = a === 'wishes' ? 'wish' : 'expense';
                if (b === undefined) {
                    only('GET', 'POST');
                    return method === 'GET' ? this.list(type, q) : this.add(type, bodyOf(body));
                }
                only('DELETE');
                return this.remove(b);
            }

            case 'calculate':
                only('GET');
                return this.calculate(q);

            default:
                throw new HttpError(404, 'not found');
        }
    }

    // ── currencies ──────────────────────────────────────────────────────────

    private currencies(q: URLSearchParams): HttpResult {
        const base = normalizeCurrencyCode(q.get('base') ?? '') || 'RUB';
        const book = this.db.ratesBook();
        const rates = ratesForBase(book, base);
        return ok({ base, currencies: supportedCurrencies(book), rates });
    }

    // ── profile ─────────────────────────────────────────────────────────────

    private getProfile(): HttpResult {
        const u = this.db.user;
        return ok({
            id: u.id,
            nickname: u.nickname,
            email: u.email,
            salary: u.salary,
            salary_currency: u.salaryCurrency,
            favorite_expense_id: u.favoriteExpenseId,
            active_wish_id: u.activeWishId,
            display_currency: u.displayCurrency,
            created_at: u.createdAt,
            last_seen_at: u.lastSeenAt,
            cushion: u.cushion,
            cushion_currency: u.cushionCurrency,
            has_telegram: false,
            has_password: false,
        });
    }

    private updateProfile(b: Body): HttpResult {
        const patch: Parameters<LocalDatabase['updateUser']>[0] = {};

        const nickname = optString(b, 'nickname');
        if (nickname !== undefined) {
            const n = nickname.trim();
            const len = Array.from(n).length;
            if (len < 1 || len > 50) throw new HttpError(400, 'nickname must be 1-50 characters');
            patch.nickname = n;
        }

        const email = optString(b, 'email');
        if (email !== undefined) patch.email = email.trim();

        const salary = optNumber(b, 'salary');
        if (salary !== undefined) {
            if (salary < 0) throw new HttpError(400, 'salary must be non-negative');
            patch.salary = salary;
        }

        const cushion = optNumber(b, 'cushion');
        if (cushion !== undefined) {
            if (cushion < 0) throw new HttpError(400, 'cushion must be non-negative');
            patch.cushion = cushion;
        }

        for (const [key, field] of [
            ['salary_currency', 'salaryCurrency'],
            ['cushion_currency', 'cushionCurrency'],
            ['display_currency', 'displayCurrency'],
        ] as const) {
            const v = optString(b, key);
            if (v === undefined) continue;
            if (v.trim() === '') throw new HttpError(400, `${key} must not be empty`);
            patch[field] = normalizeCurrencyCode(v);
        }

        const fav = optString(b, 'favorite_expense_id');
        if (fav !== undefined) patch.favoriteExpenseId = fav;

        const wish = optString(b, 'active_wish_id');
        if (wish !== undefined) patch.activeWishId = wish;

        this.db.updateUser(patch);
        return noContent();
    }

    // ── preferences ─────────────────────────────────────────────────────────

    private preferencesOut(): Record<string, unknown> {
        const p = this.db.preferences;
        return {
            language: p.language,
            default_currency: p.defaultCurrency,
            currency_order: p.currencyOrder,
            updated_at: p.updatedAt,
        };
    }

    private getPreferences(): HttpResult {
        return ok(this.preferencesOut());
    }

    private updatePreferences(b: Body): HttpResult {
        const language = optString(b, 'language');
        const currency = optString(b, 'default_currency');

        if (language !== undefined) {
            const l = language.trim().toLowerCase();
            if (!(SUPPORTED_LANGUAGES as readonly string[]).includes(l)) {
                throw new HttpError(400, 'unsupported language');
            }
        }
        if (currency !== undefined && !isValidCurrencyCode(currency)) {
            throw new HttpError(400, 'invalid default currency code');
        }

        const patch: Parameters<LocalDatabase['updatePreferences']>[0] = {};
        if (language !== undefined) patch.language = language.trim().toLowerCase();
        if (currency !== undefined) {
            const code = normalizeCurrencyCode(currency);
            patch.defaultCurrency = code;
            // Choosing a default currency counts as "using" it — same as the server.
            patch.currencyOrder = touchOrder(this.db.preferences.currencyOrder, code);
        }

        this.db.updatePreferences(patch);
        return ok(this.preferencesOut());
    }

    private touchCurrency(b: Body): HttpResult {
        const currency = optString(b, 'currency') ?? '';
        if (!isValidCurrencyCode(currency)) throw new HttpError(400, 'invalid currency code');

        this.db.updatePreferences({
            currencyOrder: touchOrder(this.db.preferences.currencyOrder, currency),
        });
        return ok(this.preferencesOut());
    }

    // ── items ───────────────────────────────────────────────────────────────

    private list(type: ItemType, q: URLSearchParams): HttpResult {
        const query = parseListQuery(q);
        const rates = ratesForBase(this.db.ratesBook(), query.baseCurrency);
        const res = listItems(this.db.itemsOfType(type), query, rates);

        return ok({
            items: res.items.map((p) => itemOut(p.item, p.priceBase)),
            page: query.page,
            page_size: query.pageSize,
            total: res.total,
            has_next: query.page * query.pageSize < res.total,
        });
    }

    private add(type: ItemType, b: Body): HttpResult {
        const input: AddItemInput = validateAddItem({
            title: optString(b, 'title') ?? '',
            price: optNumber(b, 'price') ?? 0,
            currency: optString(b, 'currency') ?? '',
            expenseKind: optString(b, 'expense_kind') ?? '',
            category: optString(b, 'category') ?? '',
            period: optString(b, 'period') ?? '',
            periodDays: optNumber(b, 'period_days') ?? 0,
            source: optString(b, 'source') ?? '',
            suggestionId: optString(b, 'suggestion_id') ?? '',
        });

        const item: StoredItem = {
            id: this.db.newItemId(),
            type,
            title: input.title,
            price: input.price,
            currency: input.currency,
            createdAt: this.db.nowSeconds(),
            expenseKind: input.expenseKind,
            category: input.category,
            period: input.period,
            periodDays: input.periodDays,
            source: input.source,
            suggestionId: input.suggestionId,
        };
        this.db.addItem(item);

        return ok({ id: item.id }, 201);
    }

    private remove(itemId: string): HttpResult {
        if (!this.db.removeItem(itemId)) throw new HttpError(404, 'item not found');
        return noContent();
    }

    private calculate(q: URLSearchParams): HttpResult {
        const query = parseListQuery(q);
        const tabParam = q.get('tab') ?? 'all';
        if (tabParam !== 'all' && tabParam !== 'one_time' && tabParam !== 'recurring') {
            throw new HttpError(400, 'invalid tab: must be all, one_time or recurring');
        }
        const tab: ExpenseTab = tabParam;

        const book = this.db.ratesBook();
        const rates = ratesForBase(book, query.baseCurrency);

        return ok(
            calculate(
                this.db.itemsOfType('wish'),
                this.db.itemsOfType('expense'),
                query,
                tab,
                rates,
                book.updatedAt,
            ),
        );
    }
}
