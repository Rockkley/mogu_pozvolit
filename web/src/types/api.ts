export type ItemKind = 'wish' | 'expense';
export type ExpenseKind = 'one_time' | 'recurring' | '';
export type ExpenseCategory =
    | 'food' | 'transport' | 'clothing' | 'entertainment' | 'health' | 'gifts'
    | 'loan' | 'subscription' | 'utilities' | 'internet' | 'rent' | 'insurance'
    | 'gym' | 'education' | 'other' | '';
export type RecurringPeriod = 'weekly' | 'monthly' | 'every_n_days' | '';
export type ExpenseTab = 'all' | 'one_time' | 'recurring';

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
    expense_kind: ExpenseKind;
    category: ExpenseCategory;
    period: RecurringPeriod;
    period_days?: number;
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
}

export interface ApiErrorBody {
    error?: string;
}