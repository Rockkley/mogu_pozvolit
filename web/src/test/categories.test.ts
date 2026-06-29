import { describe, it, expect } from 'vitest';
import { categoryLabel, categoryEmoji, periodLabel, CATEGORY_META } from '../utils/categories';

describe('categoryLabel', () => {
    it('returns Russian label for known category', () => {
        expect(categoryLabel('food')).toBe('Еда и напитки');
        expect(categoryLabel('subscription')).toBe('Подписки');
        expect(categoryLabel('gym')).toBe('Спортзал / секции');
    });
    it('returns raw key for unknown category', () => {
        expect(categoryLabel('unknown_cat')).toBe('unknown_cat');
    });
});

describe('categoryEmoji', () => {
    it('returns emoji for known category', () => {
        expect(categoryEmoji('food')).toBe('🍔');
        expect(categoryEmoji('transport')).toBe('🚌');
    });
    it('returns empty for unknown', () => {
        expect(categoryEmoji('xxx')).toBe('');
    });
});

// LOC-003: year pluralization via getCountParts (CALC-007, CALC-008)
describe('periodLabel', () => {
    it('returns в месяц for monthly', () => {
        expect(periodLabel('monthly')).toBe('в месяц');
    });
    it('returns в неделю for weekly', () => {
        expect(periodLabel('weekly')).toBe('в неделю');
    });
    it('returns каждые N дн for every_n_days', () => {
        expect(periodLabel('every_n_days', 14)).toBe('каждые 14 дн.');
    });
    it('returns по расписанию when no days', () => {
        expect(periodLabel('every_n_days')).toBe('по расписанию');
    });
    it('returns empty string for empty period', () => {
        expect(periodLabel('')).toBe('');
    });
});

describe('CATEGORY_META kinds', () => {
    it('food is one_time', () => expect(CATEGORY_META['food'].kind).toBe('one_time'));
    it('subscription is recurring', () => expect(CATEGORY_META['subscription'].kind).toBe('recurring'));
    it('rent is recurring', () => expect(CATEGORY_META['rent'].kind).toBe('recurring'));
    it('other is one_time', () => expect(CATEGORY_META['other'].kind).toBe('one_time'));
});