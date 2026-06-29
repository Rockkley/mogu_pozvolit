import { http, HttpResponse } from 'msw';

const BASE = '/api';

export const defaultUser = {
    id: '00000000-0000-0000-0000-000000000001',
    nickname: 'Тестовый',
    email: 'test@example.com',
    salary: 0,
    salary_currency: 'RUB',
    favorite_expense_id: '',
    active_wish_id: '',
};

export const defaultSession = {
    token: 'a'.repeat(64),
    user_id: defaultUser.id,
    nickname: defaultUser.nickname,
};

export const defaultWish = {
    id: '11111111-1111-1111-1111-111111111111',
    title: 'iPhone 17',
    price: 99000,
    currency: 'RUB',
    created_at: 1700000000,
    price_base: 99000,
    expense_kind: '',
    category: '',
    period: '',
};

export const defaultExpense = {
    id: '22222222-2222-2222-2222-222222222222',
    title: 'Кофе',
    price: 200,
    currency: 'RUB',
    created_at: 1700000001,
    price_base: 200,
    expense_kind: 'one_time',
    category: 'food',
    period: '',
};

export const defaultCalculate = {
    base_currency: 'RUB',
    rates_updated_at: 1700000000,
    tab: 'all',
    wishes: [{
        wish_title: 'iPhone 17',
        wish_price: 99000,
        wish_currency: 'RUB',
        wish_price_base: 99000,
        wish_created_at: 1700000000,
        equivalents: [{
            expense_title: 'Кофе',
            expense_price: 200,
            expense_currency: 'RUB',
            expense_price_base: 200,
            expense_created_at: 1700000001,
            expense_kind: 'one_time',
            category: 'food',
            period: '',
            count: 495,
            is_best: true,
        }],
    }],
    page: 1, page_size: 200, total_wishes: 1, has_next: false,
    summary: { total_base: 200, total_monthly: 0, total_weekly: 0, base_currency: 'RUB' },
};

export const handlers = [
    http.post(`${BASE}/register`, () => HttpResponse.json({ id: defaultUser.id }, { status: 201 })),
    http.post(`${BASE}/login`, () => HttpResponse.json(defaultSession)),
    http.post(`${BASE}/logout`, () => new HttpResponse(null, { status: 204 })),
    http.get(`${BASE}/currencies`, () => HttpResponse.json({ base: 'RUB', currencies: ['RUB','USD','EUR'] })),
    http.get(`${BASE}/users/:id/`, () => HttpResponse.json(defaultUser)),
    http.patch(`${BASE}/users/:id/`, () => new HttpResponse(null, { status: 204 })),
    http.get(`${BASE}/users/:id/wishes`, () => HttpResponse.json({
        items: [defaultWish], page: 1, page_size: 200, total: 1, has_next: false,
    })),
    http.post(`${BASE}/users/:id/wishes`, () => HttpResponse.json({ id: defaultWish.id }, { status: 201 })),
    http.delete(`${BASE}/users/:id/wishes/:itemId`, () => new HttpResponse(null, { status: 204 })),
    http.get(`${BASE}/users/:id/expenses`, () => HttpResponse.json({
        items: [defaultExpense], page: 1, page_size: 200, total: 1, has_next: false,
    })),
    http.post(`${BASE}/users/:id/expenses`, () => HttpResponse.json({ id: defaultExpense.id }, { status: 201 })),
    http.delete(`${BASE}/users/:id/expenses/:itemId`, () => new HttpResponse(null, { status: 204 })),
    http.get(`${BASE}/users/:id/calculate`, () => HttpResponse.json(defaultCalculate)),
];