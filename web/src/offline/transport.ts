// Browser wiring of the on-device backend: real localStorage, the device language,
// the bundled rates snapshot and a best-effort rates refresh. Imported lazily by ApiClient.
import { DEFAULT_LANGUAGE, SUPPORTED_LANGUAGES } from './constants';
import { LocalDatabase } from './db';
import { fetchFreshRates } from './fx';
import { BUNDLED_RATES } from './rates.snapshot';
import type { HttpResult } from './server';
import { LocalApi } from './server';

let api: LocalApi | null = null;

function deviceLanguage(): string {
    const primary = (typeof navigator !== 'undefined' ? navigator.language : '').split('-')[0]?.toLowerCase() ?? '';
    return (SUPPORTED_LANGUAGES as readonly string[]).includes(primary) ? primary : DEFAULT_LANGUAGE;
}

function newId(): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID();

    // RFC 4122 v4 fallback for very old WebViews.
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (ch) => {
        const r = Math.floor(Math.random() * 16);
        return (ch === 'x' ? r : (r & 0x3) | 0x8).toString(16);
    });
}

/** Keeps the rates current whenever the device is online; silent otherwise (offline is the normal case). */
function startRatesRefresh(db: LocalDatabase): void {
    const run = (): void => {
        const nowSec = Math.floor(Date.now() / 1000);
        void fetchFreshRates(db.ratesBook(), (url, init) => fetch(url, init), nowSec).then((book) => {
            if (book === null) return;
            try {
                db.setFetchedRates(book);
            } catch {
                // storage full — keep working with the rates we already have
            }
        });
    };

    run();
    window.addEventListener('online', run);
}

function instance(): LocalApi {
    if (api === null) {
        const db = new LocalDatabase(window.localStorage, {
            now: () => Date.now(),
            newId,
            defaultLanguage: deviceLanguage(),
            bundledRates: BUNDLED_RATES,
        });
        api = new LocalApi(db);
        startRatesRefresh(db);
    }
    return api;
}

export function handleLocalRequest(method: string, path: string, body?: unknown): Promise<HttpResult> {
    return Promise.resolve(instance().handle(method, path, body));
}
