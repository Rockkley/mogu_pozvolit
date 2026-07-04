export type ItemKind = 'wish' | 'expense';
export type ExpenseKind = 'one_time' | 'recurring' | '';
export type ExpenseCategory =
    | 'food' | 'transport' | 'clothing' | 'entertainment' | 'health' | 'gifts'
    | 'loan' | 'subscription' | 'utilities' | 'internet' | 'rent' | 'insurance'
    | 'gym' | 'education' |'animals' |'other' | '';
export type RecurringPeriod = 'weekly' | 'monthly' | 'every_n_days' | '';
export type ExpenseTab = 'all' | 'one_time' | 'recurring';
export type ItemSource = 'manual' | 'audit' | 'import' | '';

export interface AuthSession {
    token: string;
    userId: string;
    nickname: string;
    email?: string;
}

export interface UserProfile {
    id: string;
    nickname: string;
    email: string;
    salary: number;
    salary_currency: string;
    /** Safety cushion amount in cushion_currency. */
    cushion?: number;
    /** ISO 4217 currency code for cushion. Defaults to "RUB". */
    cushion_currency?: string;
    /** UUID of the pinned favourite expense; absent when not set. */
    favorite_expense_id?: string;
    /** UUID of the active (selected) wish; absent when not set. */
    active_wish_id?: string;
    /** ISO 4217 currency code for price conversion on the home screen. Defaults to "RUB". */
    display_currency?: string;
    /** Unix timestamp of registration. 0 for legacy users created before migration 0006. */
    created_at?: number;
    /** Unix timestamp of the most recent successful login. 0 if never recorded. */
    last_seen_at?: number;
    /** True when a Telegram account is linked to this user. */
    has_telegram: boolean;
    /** Telegram @handle (without "@") when linked, otherwise absent. */
    telegram_username?: string;
    /**
     * True when the account has a usable password (can log in via
     * email+password). False for pure-Telegram accounts that registered via
     * LoginWithTelegram and never set one — unlinking Telegram in that case
     * requires collecting an email + new password first.
     */
    has_password: boolean;
}

export interface Item {
    id: string;
    title: string;
    price: number;
    currency: string;
    created_at: number;
    price_base: number;
    expense_kind: ExpenseKind;
    category: ExpenseCategory;
    period: RecurringPeriod;
    period_days?: number;
    /** How the item was created. Empty string for legacy items. */
    source?: ItemSource;
}

export interface ListResponse<T> {
    items: T[];
    page: number;
    page_size: number;
    total: number;
    has_next: boolean;
}

export interface Equivalent {
    expense_title: string;
    expense_price: number;
    expense_currency: string;
    expense_price_base: number;
    expense_created_at: number;
    expense_kind: ExpenseKind;
    category: ExpenseCategory;
    period: RecurringPeriod;
    period_days?: number;
    count: number;
    is_best: boolean;
}

export interface WishEquivalent {
    wish_title: string;
    wish_price: number;
    wish_currency: string;
    wish_price_base: number;
    wish_created_at: number;
    equivalents: Equivalent[];
}

export interface ExpenseSummary {
    total_base: number;
    total_monthly: number;
    total_weekly: number;
    base_currency: string;
}

export interface CalculateResult {
    base_currency: string;
    rates_updated_at: number;
    tab: ExpenseTab;
    wishes: WishEquivalent[];
    page: number;
    page_size: number;
    total_wishes: number;
    has_next: boolean;
    summary: ExpenseSummary;
}

export interface CurrencyResponse {
    base: string;
    currencies: string[];
    rates: Record<string, number>;
}

export interface ApiErrorBody {
    error?: string;
}