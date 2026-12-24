// Exchange rates for the on-device build. The server fetched them from
// open.er-api.com and cached them for 12h; here a bundled snapshot guarantees
// that conversions work with zero network, and a best-effort refresh (same
// provider, same TTL) keeps them current whenever the device happens to be online.
import { UnsupportedCurrencyError } from './errors';
import type { Rates } from './logic';
import { normalizeCurrencyCode } from './logic';
import type { RatesBook } from './types';

export const RATES_TTL_SECONDS = 12 * 60 * 60;
export const RATES_URL = 'https://open.er-api.com/v6/latest/USD';

const CODE_RE = /^[A-Z]{3,4}$/;

/** Rates in the API's map form for `base`: 1 base = rates[target] units of target. */
export function ratesForBase(book: RatesBook, base: string): Rates {
    const b = normalizeCurrencyCode(base);
    const baseRate = Object.prototype.hasOwnProperty.call(book.rates, b) ? book.rates[b] : undefined;
    if (baseRate === undefined || !(baseRate > 0)) throw new UnsupportedCurrencyError(b);

    const out: Record<string, number> = {};
    for (const [code, perUsd] of Object.entries(book.rates)) {
        out[code] = perUsd / baseRate;
    }
    out[b] = 1;
    return out;
}

export function supportedCurrencies(book: RatesBook): string[] {
    return Object.keys(book.rates).sort();
}

/** Picks the fresher of the bundled snapshot and the rates fetched at runtime. */
export function pickRates(bundled: RatesBook, fetched: RatesBook | null): RatesBook {
    return fetched !== null && fetched.updatedAt > bundled.updatedAt ? fetched : bundled;
}

/** Parses an open.er-api.com "latest/USD" response; returns null for anything unexpected. */
export function parseRatesResponse(payload: unknown, nowSec: number): RatesBook | null {
    if (typeof payload !== 'object' || payload === null) return null;
    const p = payload as Record<string, unknown>;

    if (p.result !== 'success') return null;
    if (p.base_code !== undefined && p.base_code !== 'USD') return null;
    if (typeof p.rates !== 'object' || p.rates === null) return null;

    const rates: Record<string, number> = {};
    for (const [code, value] of Object.entries(p.rates as Record<string, unknown>)) {
        if (CODE_RE.test(code) && typeof value === 'number' && Number.isFinite(value) && value > 0) {
            rates[code] = value;
        }
    }

    // A usable snapshot must at least contain its own pivot.
    if (rates.USD !== 1) return null;

    const stamp = p.time_last_update_unix;
    const updatedAt = typeof stamp === 'number' && Number.isFinite(stamp) && stamp > 0 ? stamp : nowSec;

    return { base: 'USD', rates, updatedAt };
}

export type FetchLike = (url: string, init?: { signal?: AbortSignal }) => Promise<{
    ok: boolean;
    json(): Promise<unknown>;
}>;

/**
 * Fetches fresh rates when the current ones are older than the TTL.
 * Never throws — being offline is the normal case, not an error.
 * Returns the new book when one was fetched, otherwise null.
 */
export async function fetchFreshRates(
    current: RatesBook,
    fetchFn: FetchLike,
    nowSec: number,
    timeoutMs = 10_000,
): Promise<RatesBook | null> {
    if (nowSec - current.updatedAt < RATES_TTL_SECONDS) return null;

    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
        const res = await fetchFn(RATES_URL, { signal: controller.signal });
        if (!res.ok) return null;
        const book = parseRatesResponse(await res.json(), nowSec);
        return book !== null && book.updatedAt > current.updatedAt ? book : null;
    } catch {
        return null;
    } finally {
        clearTimeout(timer);
    }
}
