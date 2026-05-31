export type ItemKind = 'wish' | 'expense';

export interface AuthSession {
    token: string;
    userId: string;
    firstName: string;
}

export interface UserProfile {
    id: string;
    first_name: string;
    second_name: string;
    email: string;
    /** Monthly salary amount in salary_currency units. 0 = not set. */
    salary: number;
    /** ISO 4217 currency code for salary. Default: 'RUB'. */
    salary_currency: string;
}

export interface Item {
    id: string;
    title: string;
    price: number;
    currency: string;
    created_at: number;
    price_base: number;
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

export interface CalculateResult {
    base_currency: string;
    wishes: WishEquivalent[];
    page: number;
    page_size: number;
    total_wishes: number;
    has_next: boolean;
}

export interface CurrencyResponse {
    base: string;
    currencies: string[];
}

export interface ApiErrorBody {
    error?: string;
}